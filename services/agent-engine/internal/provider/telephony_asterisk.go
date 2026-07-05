package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"go.uber.org/zap"

	"github.com/unifiedvoice/pkg/observability"
)

// asteriskProvider implements TelephonyProvider using Asterisk Ari (Asterisk REST Interface).
// It communicates with Asterisk via HTTP REST API for call control and media handling.
type asteriskProvider struct {
	ariURL     string // Asterisk ARI base URL (e.g., http://localhost:8088)
	username   string // ARI authentication username
	password   string // ARI authentication password
	httpClient *http.Client
	logger     *zap.Logger
	mu         sync.Mutex
	channels   map[string]*asteriskChannel // Tracks active channels by ID
}

// asteriskChannel tracks state for an active Asterisk channel.
type asteriskChannel struct {
	channelID string       // Asterisk channel ID
	bridgeID  string       // Bridge ID if in a conference
	status    string       // Channel status (answered, ringing, etc.)
	dtmfCh    chan string  // Buffered channel for DTMF digits
	dtmfBuf   strings.Builder // Buffer for accumulated DTMF
}

// NewAsteriskProvider creates a new Asterisk ARI telephony provider.
// If ariURL is empty, defaults to "http://localhost:8088".
// username and password are used for ARI HTTP basic authentication.
//
// Example:
//
//	provider := NewAsteriskProvider("http://localhost:8088", "asterisk", "asterisk")
func NewAsteriskProvider(ariURL, username, password string) TelephonyProvider {
	if ariURL == "" {
		ariURL = "http://localhost:8088"
	}
	return &asteriskProvider{
		ariURL:     strings.TrimRight(ariURL, "/"),
		username:   username,
		password:   password,
		httpClient: &http.Client{Timeout: 30 * time.Second},
		logger:     observability.Logger().Named("asterisk-provider"),
		channels:   make(map[string]*asteriskChannel),
	}
}

// AnswerCall answers an incoming call via Asterisk ARI.
func (p *asteriskProvider) AnswerCall(ctx context.Context, callID string) error {
	_, err := p.ariRequest(ctx, http.MethodPost, fmt.Sprintf("/ari/channels/%s/answer", callID), nil)
	if err != nil {
		return fmt.Errorf("answering call: %w", err)
	}

	p.mu.Lock()
	p.channels[callID] = &asteriskChannel{
		channelID: callID,
		status:    "answered",
		dtmfCh:    make(chan string, 10),
	}
	p.mu.Unlock()
	return nil
}

// RejectCall rejects an incoming call with an optional decline reason.
func (p *asteriskProvider) RejectCall(ctx context.Context, callID string, reason string) error {
	reasonCode := "decline"
	if reason != "" {
		reasonCode = reason
	}
	_, err := p.ariRequest(ctx, http.MethodDelete, fmt.Sprintf("/ari/channels/%s?reason=%s", callID, reasonCode), nil)
	return err
}

// EndCall terminates an active call and cleans up channel state.
func (p *asteriskProvider) EndCall(ctx context.Context, callID string) error {
	_, err := p.ariRequest(ctx, http.MethodDelete, fmt.Sprintf("/ari/channels/%s", callID), nil)
	p.mu.Lock()
	delete(p.channels, callID)
	p.mu.Unlock()
	return err
}

// AudioStream is not directly supported for Asterisk.
// Asterisk uses AudioSocket protocol for external media control.
func (p *asteriskProvider) AudioStream(_ context.Context, _ string) (AudioSource, error) {
	return nil, fmt.Errorf("asterisk audio streams are established via AudioSocket/ExternalMedia, not this method")
}

// HoldCall places a call on hold, optionally playing music from a URL.
func (p *asteriskProvider) HoldCall(ctx context.Context, callID string, musicURL string) error {
	if musicURL != "" {
		_, err := p.ariRequest(ctx, http.MethodPost,
			fmt.Sprintf("/ari/channels/%s/play?media=%s", callID, musicURL), nil)
		return err
	}
	_, err := p.ariRequest(ctx, http.MethodPost,
		fmt.Sprintf("/ari/channels/%s/hold", callID), nil)
	return err
}

// ResumeCall resumes a call that was placed on hold.
func (p *asteriskProvider) ResumeCall(ctx context.Context, callID string) error {
	_, err := p.ariRequest(ctx, http.MethodDelete,
		fmt.Sprintf("/ari/channels/%s/hold", callID), nil)
	return err
}

// MuteCall mutes the inbound audio stream (from the caller).
func (p *asteriskProvider) MuteCall(ctx context.Context, callID string) error {
	_, err := p.ariRequest(ctx, http.MethodPost,
		fmt.Sprintf("/ari/channels/%s/mute?direction=in", callID), nil)
	return err
}

// UnmuteCall unmutes the inbound audio stream.
func (p *asteriskProvider) UnmuteCall(ctx context.Context, callID string) error {
	_, err := p.ariRequest(ctx, http.MethodDelete,
		fmt.Sprintf("/ari/channels/%s/mute?direction=in", callID), nil)
	return err
}

// CollectDTMF waits for DTMF digits from a call with a timeout.
func (p *asteriskProvider) CollectDTMF(ctx context.Context, callID string, maxDigits int, timeout time.Duration, finishKey string) (string, error) {
	if finishKey == "" {
		finishKey = "#"
	}

	p.mu.Lock()
	ch, ok := p.channels[callID]
	p.mu.Unlock()
	if !ok {
		return "", fmt.Errorf("channel %s not found", callID)
	}

	var collected strings.Builder
	timer := time.NewTimer(timeout)
	defer timer.Stop()

	for collected.Len() < maxDigits {
		select {
		case digit := <-ch.dtmfCh:
			if digit == finishKey {
				return collected.String(), nil
			}
			collected.WriteString(digit)
		case <-timer.C:
			return collected.String(), nil
		case <-ctx.Done():
			return collected.String(), ctx.Err()
		}
	}
	return collected.String(), nil
}

// SendDTMF sends DTMF digits to a call.
func (p *asteriskProvider) SendDTMF(ctx context.Context, callID string, digits string) error {
	_, err := p.ariRequest(ctx, http.MethodPost,
		fmt.Sprintf("/ari/channels/%s/dtmf?dtmf=%s", callID, digits), nil)
	return err
}

// BlindTransfer transfers a call to a target without waiting for answer.
func (p *asteriskProvider) BlindTransfer(ctx context.Context, callID, target, _ string) error {
	body := fmt.Sprintf(`{"endpoint":"SIP/%s"}`, target)
	_, err := p.ariRequest(ctx, http.MethodPost,
		fmt.Sprintf("/ari/channels/%s/redirect", callID),
		strings.NewReader(body))
	return err
}

// AttendedTransfer initiates an attended transfer to a target.
// Caller waits for target to answer before completing the transfer.
func (p *asteriskProvider) AttendedTransfer(ctx context.Context, callID, target, callerID, _ string) error {
	origBody := fmt.Sprintf(`{"endpoint":"SIP/%s","callerId":"%s","app":"unifiedvoice"}`, target, callerID)
	resp, err := p.ariRequest(ctx, http.MethodPost, "/ari/channels", strings.NewReader(origBody))
	if err != nil {
		return fmt.Errorf("originating attended transfer leg: %w", err)
	}

	var newChan struct {
		ID string `json:"id"`
	}
	json.Unmarshal(resp, &newChan)

	bridgeBody := `{"type":"mixing"}`
	bridgeResp, err := p.ariRequest(ctx, http.MethodPost, "/ari/bridges", strings.NewReader(bridgeBody))
	if err != nil {
		return fmt.Errorf("creating bridge: %w", err)
	}

	var bridge struct {
		ID string `json:"id"`
	}
	json.Unmarshal(bridgeResp, &bridge)

	_, err = p.ariRequest(ctx, http.MethodPost,
		fmt.Sprintf("/ari/bridges/%s/addChannel?channel=%s,%s", bridge.ID, callID, newChan.ID), nil)
	return err
}

// MakeCall originates a new outbound call from 'from' to 'to'.
// Returns the Asterisk channel ID for the call.
func (p *asteriskProvider) MakeCall(ctx context.Context, from, to string, opts OutboundOpts) (string, error) {
	body := fmt.Sprintf(`{"endpoint":"SIP/%s","callerId":"%s","app":"unifiedvoice"}`, to, from)
	resp, err := p.ariRequest(ctx, http.MethodPost, "/ari/channels", strings.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("making call: %w", err)
	}

	var result struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return "", fmt.Errorf("parsing response: %w", err)
	}

	p.mu.Lock()
	p.channels[result.ID] = &asteriskChannel{
		channelID: result.ID,
		status:    "ringing",
		dtmfCh:    make(chan string, 10),
	}
	p.mu.Unlock()

	return result.ID, nil
}

// CreateConference creates a new mixing bridge (conference) in Asterisk.
// Returns the bridge ID.
func (p *asteriskProvider) CreateConference(ctx context.Context, opts ConferenceOpts) (string, error) {
	body := `{"type":"mixing","name":"conference"}`
	resp, err := p.ariRequest(ctx, http.MethodPost, "/ari/bridges", strings.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("creating conference bridge: %w", err)
	}

	var bridge struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(resp, &bridge); err != nil {
		return "", fmt.Errorf("parsing response: %w", err)
	}
	return bridge.ID, nil
}

// AddToConference adds a call to an existing conference bridge.
func (p *asteriskProvider) AddToConference(ctx context.Context, confID, callID string) error {
	_, err := p.ariRequest(ctx, http.MethodPost,
		fmt.Sprintf("/ari/bridges/%s/addChannel?channel=%s", confID, callID), nil)
	return err
}

// RemoveFromConference removes a call from a conference bridge.
func (p *asteriskProvider) RemoveFromConference(ctx context.Context, confID, callID string) error {
	_, err := p.ariRequest(ctx, http.MethodPost,
		fmt.Sprintf("/ari/bridges/%s/removeChannel?channel=%s", confID, callID), nil)
	return err
}

// StartRecording begins recording a call.
// Returns the recording name/ID.
func (p *asteriskProvider) StartRecording(ctx context.Context, callID string) (string, error) {
	body := fmt.Sprintf(`{"name":"%s","format":"wav","maxDurationSeconds":3600}`, callID)
	resp, err := p.ariRequest(ctx, http.MethodPost,
		fmt.Sprintf("/ari/channels/%s/record", callID),
		strings.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("starting recording: %w", err)
	}

	var result struct {
		Name string `json:"name"`
	}
	json.Unmarshal(resp, &result)
	return result.Name, nil
}

// StopRecording stops an active recording.
func (p *asteriskProvider) StopRecording(ctx context.Context, _, recordingID string) error {
	_, err := p.ariRequest(ctx, http.MethodPost,
		fmt.Sprintf("/ari/recordings/live/%s/stop", recordingID), nil)
	return err
}

// HandleDTMFEvent processes an incoming DTMF event from Asterisk.
func (p *asteriskProvider) HandleDTMFEvent(channelID, digit string) {
	p.mu.Lock()
	ch, ok := p.channels[channelID]
	p.mu.Unlock()
	if ok {
		select {
		case ch.dtmfCh <- digit:
		default:
		}
	}
}

// ariRequest performs an HTTP request to Asterisk ARI with authentication.
func (p *asteriskProvider) ariRequest(ctx context.Context, method, path string, body io.Reader) ([]byte, error) {
	reqURL := p.ariURL + path
	if !strings.Contains(reqURL, "?") {
		reqURL += "?api_key=" + p.username + ":" + p.password
	} else {
		reqURL += "&api_key=" + p.username + ":" + p.password
	}

	req, err := http.NewRequestWithContext(ctx, method, reqURL, body)
	if err != nil {
		return nil, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("ARI error (HTTP %d): %s", resp.StatusCode, string(respBody))
	}
	return respBody, nil
}
