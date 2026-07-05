package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"go.uber.org/zap"

	"github.com/unifiedvoice/pkg/observability"
)

// twilioProvider implements TelephonyProvider using Twilio SIP and Media Streams API.
// It communicates with Twilio via REST API for call control and WebSocket for media.
type twilioProvider struct {
	accountSID string
	authToken  string
	baseURL    string
	httpClient *http.Client
	logger     *zap.Logger
	mu         sync.Mutex
	calls      map[string]*twilioCallState // Tracks active calls by SID
}

// twilioCallState tracks state for an active Twilio call.
type twilioCallState struct {
	callSID string       // Twilio call SID
	status  string       // Call status
	dtmfCh  chan string  // Buffered channel for DTMF collection
	eventCh chan CallEvent // Buffered channel for call events
}

// NewTwilioProvider creates a new Twilio telephony provider.
// If baseURL is empty, defaults to "https://api.twilio.com".
// accountSID and authToken are used for Twilio REST API authentication.
//
// Example:
//
//	provider := NewTwilioProvider("AC...", "auth_token", "https://api.twilio.com")
func NewTwilioProvider(accountSID, authToken, baseURL string) TelephonyProvider {
	if baseURL == "" {
		baseURL = "https://api.twilio.com"
	}
	return &twilioProvider{
		accountSID: accountSID,
		authToken:  authToken,
		baseURL:    baseURL,
		httpClient: &http.Client{Timeout: 30 * time.Second},
		logger:     observability.Logger().Named("twilio-provider"),
		calls:      make(map[string]*twilioCallState),
	}
}

// AnswerCall answers an incoming call by initializing its state.
func (p *twilioProvider) AnswerCall(_ context.Context, callID string) error {
	p.mu.Lock()
	p.calls[callID] = &twilioCallState{
		callSID: callID,
		status:  "in-progress",
		dtmfCh:  make(chan string, 10),
		eventCh: make(chan CallEvent, 20),
	}
	p.mu.Unlock()
	return nil
}

// RejectCall rejects an incoming call by setting its status to completed.
func (p *twilioProvider) RejectCall(ctx context.Context, callID string, _ string) error {
	return p.updateCall(ctx, callID, url.Values{"Status": {"completed"}})
}

// EndCall terminates an active call and cleans up call state.
func (p *twilioProvider) EndCall(ctx context.Context, callID string) error {
	err := p.updateCall(ctx, callID, url.Values{"Status": {"completed"}})
	p.mu.Lock()
	delete(p.calls, callID)
	p.mu.Unlock()
	return err
}

// AudioStream is not directly supported for Twilio.
// Twilio uses Media Streams WebSocket for external media control.
func (p *twilioProvider) AudioStream(_ context.Context, _ string) (AudioSource, error) {
	return nil, fmt.Errorf("twilio audio streams are established via Media Streams WebSocket, not this method")
}

// HoldCall places a call on hold by updating TwiML with a Play command.
func (p *twilioProvider) HoldCall(ctx context.Context, callID string, musicURL string) error {
	twiml := fmt.Sprintf(`<Response><Play loop="0">%s</Play></Response>`, musicURL)
	return p.updateCall(ctx, callID, url.Values{"Twiml": {twiml}})
}

// ResumeCall resumes a call by reconnecting the media stream.
func (p *twilioProvider) ResumeCall(ctx context.Context, callID string) error {
	twiml := `<Response><Connect><Stream url="" /></Connect></Response>`
	return p.updateCall(ctx, callID, url.Values{"Twiml": {twiml}})
}

// MuteCall is not supported by Twilio (no-op).
func (p *twilioProvider) MuteCall(_ context.Context, _ string) error {
	return nil
}

// UnmuteCall is not supported by Twilio (no-op).
func (p *twilioProvider) UnmuteCall(_ context.Context, _ string) error {
	return nil
}

// CollectDTMF waits for DTMF digits from a call with a timeout.
func (p *twilioProvider) CollectDTMF(ctx context.Context, callID string, maxDigits int, timeout time.Duration, finishKey string) (string, error) {
	if finishKey == "" {
		finishKey = "#"
	}

	p.mu.Lock()
	cs, ok := p.calls[callID]
	p.mu.Unlock()
	if !ok {
		return "", fmt.Errorf("call %s not found", callID)
	}

	select {
	case digits := <-cs.dtmfCh:
		return digits, nil
	case <-time.After(timeout):
		return "", fmt.Errorf("DTMF collection timed out after %v", timeout)
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

// SendDTMF sends DTMF digits to a call using TwiML Play command.
func (p *twilioProvider) SendDTMF(ctx context.Context, callID string, digits string) error {
	return p.updateCall(ctx, callID, url.Values{
		"Twiml": {fmt.Sprintf(`<Response><Play digits="%s" /></Response>`, digits)},
	})
}

// BlindTransfer transfers a call to a target without waiting for answer.
func (p *twilioProvider) BlindTransfer(ctx context.Context, callID, target, callerID string) error {
	twiml := fmt.Sprintf(`<Response><Dial callerId="%s">%s</Dial></Response>`, callerID, target)
	return p.updateCall(ctx, callID, url.Values{"Twiml": {twiml}})
}

// AttendedTransfer initiates an attended transfer to a target with optional announcement.
func (p *twilioProvider) AttendedTransfer(ctx context.Context, callID, target, callerID, announcement string) error {
	var twiml string
	if announcement != "" {
		twiml = fmt.Sprintf(`<Response><Say>%s</Say><Dial callerId="%s">%s</Dial></Response>`,
			announcement, callerID, target)
	} else {
		twiml = fmt.Sprintf(`<Response><Dial callerId="%s">%s</Dial></Response>`, callerID, target)
	}
	return p.updateCall(ctx, callID, url.Values{"Twiml": {twiml}})
}

// MakeCall originates a new outbound call from 'from' to 'to'.
// Supports machine detection and status callbacks if specified in OutboundOpts.
// Returns the Twilio call SID.
func (p *twilioProvider) MakeCall(ctx context.Context, from, to string, opts OutboundOpts) (string, error) {
	apiURL := fmt.Sprintf("%s/2010-04-01/Accounts/%s/Calls.json", p.baseURL, p.accountSID)

	params := url.Values{
		"From": {from},
		"To":   {to},
		"Twiml": {`<Response><Connect><Stream url="" /></Connect></Response>`},
	}
	if opts.MachineDetect {
		params.Set("MachineDetection", "Enable")
	}
	if opts.StatusCallback != "" {
		params.Set("StatusCallback", opts.StatusCallback)
	}
	if opts.DialTimeout > 0 {
		params.Set("Timeout", fmt.Sprintf("%d", int(opts.DialTimeout.Seconds())))
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, apiURL, strings.NewReader(params.Encode()))
	if err != nil {
		return "", fmt.Errorf("creating request: %w", err)
	}
	req.SetBasicAuth(p.accountSID, p.authToken)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("making call: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return "", fmt.Errorf("twilio API error (HTTP %d): %s", resp.StatusCode, string(body))
	}

	var result struct {
		SID string `json:"sid"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return "", fmt.Errorf("parsing response: %w", err)
	}

	p.mu.Lock()
	p.calls[result.SID] = &twilioCallState{
		callSID: result.SID,
		status:  "queued",
		dtmfCh:  make(chan string, 10),
		eventCh: make(chan CallEvent, 20),
	}
	p.mu.Unlock()

	return result.SID, nil
}

// CreateConference creates a new conference with a generated ID.
func (p *twilioProvider) CreateConference(_ context.Context, _ ConferenceOpts) (string, error) {
	confID := fmt.Sprintf("conf_%d", time.Now().UnixNano())
	return confID, nil
}

// AddToConference adds a call to a conference bridge using TwiML.
func (p *twilioProvider) AddToConference(ctx context.Context, confID, callID string) error {
	twiml := fmt.Sprintf(`<Response><Dial><Conference>%s</Conference></Dial></Response>`, confID)
	return p.updateCall(ctx, callID, url.Values{"Twiml": {twiml}})
}

// RemoveFromConference removes a call from a conference by ending the call.
func (p *twilioProvider) RemoveFromConference(ctx context.Context, _, callID string) error {
	return p.EndCall(ctx, callID)
}

// StartRecording begins recording a call.
// Returns the Twilio recording SID.
func (p *twilioProvider) StartRecording(ctx context.Context, callID string) (string, error) {
	apiURL := fmt.Sprintf("%s/2010-04-01/Accounts/%s/Calls/%s/Recordings.json",
		p.baseURL, p.accountSID, callID)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, apiURL, nil)
	if err != nil {
		return "", fmt.Errorf("creating request: %w", err)
	}
	req.SetBasicAuth(p.accountSID, p.authToken)

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("starting recording: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return "", fmt.Errorf("twilio recording error (HTTP %d): %s", resp.StatusCode, string(body))
	}

	var result struct {
		SID string `json:"sid"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return "", fmt.Errorf("parsing response: %w", err)
	}
	return result.SID, nil
}

// StopRecording stops an active recording.
func (p *twilioProvider) StopRecording(ctx context.Context, callID, recordingID string) error {
	apiURL := fmt.Sprintf("%s/2010-04-01/Accounts/%s/Calls/%s/Recordings/%s.json",
		p.baseURL, p.accountSID, callID, recordingID)

	params := url.Values{"Status": {"stopped"}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, apiURL, strings.NewReader(params.Encode()))
	if err != nil {
		return fmt.Errorf("creating request: %w", err)
	}
	req.SetBasicAuth(p.accountSID, p.authToken)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("stopping recording: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("twilio stop recording error (HTTP %d): %s", resp.StatusCode, string(body))
	}
	return nil
}

// HandleDTMFResult processes collected DTMF results from a webhook.
func (p *twilioProvider) HandleDTMFResult(callID, digits string) {
	p.mu.Lock()
	cs, ok := p.calls[callID]
	p.mu.Unlock()
	if ok {
		select {
		case cs.dtmfCh <- digits:
		default:
		}
	}
}

// updateCall updates a call via the Twilio REST API.
func (p *twilioProvider) updateCall(ctx context.Context, callSID string, params url.Values) error {
	apiURL := fmt.Sprintf("%s/2010-04-01/Accounts/%s/Calls/%s.json",
		p.baseURL, p.accountSID, callSID)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, apiURL, strings.NewReader(params.Encode()))
	if err != nil {
		return fmt.Errorf("creating request: %w", err)
	}
	req.SetBasicAuth(p.accountSID, p.authToken)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("updating call: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("twilio API error (HTTP %d): %s", resp.StatusCode, string(body))
	}
	return nil
}

// GenerateTwiML creates a TwiML response document from the given elements.
func GenerateTwiML(elements ...string) string {
	var buf bytes.Buffer
	buf.WriteString("<?xml version=\"1.0\" encoding=\"UTF-8\"?>")
	buf.WriteString("<Response>")
	for _, el := range elements {
		buf.WriteString(el)
	}
	buf.WriteString("</Response>")
	return buf.String()
}

// TwiMLConnect creates a TwiML Connect element for media streaming.
func TwiMLConnect(streamURL string) string {
	return fmt.Sprintf(`<Connect><Stream url="%s" /></Connect>`, streamURL)
}

// TwiMLSay creates a TwiML Say element for text-to-speech.
func TwiMLSay(text string) string {
	return fmt.Sprintf(`<Say>%s</Say>`, text)
}

// TwiMLGather creates a TwiML Gather element for DTMF collection.
func TwiMLGather(action string, maxDigits int, timeout int, finishOnKey string) string {
	return fmt.Sprintf(`<Gather action="%s" numDigits="%d" timeout="%d" finishOnKey="%s" />`,
		action, maxDigits, timeout, finishOnKey)
}

// MulawToPCM converts G.711 mu-law audio (8-bit) to 16-bit PCM.
// Used to convert Twilio's audio encoding to standard PCM for processing.
func MulawToPCM(mulaw []byte) []byte {
	pcm := make([]byte, len(mulaw)*2)
	for i, b := range mulaw {
		sample := mulawDecode(b)
		pcm[i*2] = byte(sample & 0xff)
		pcm[i*2+1] = byte(sample >> 8)
	}
	return pcm
}

// PCMToMulaw converts 16-bit PCM audio to G.711 mu-law (8-bit).
// Used to convert standard PCM to Twilio's expected audio encoding.
func PCMToMulaw(pcm []byte) []byte {
	mulaw := make([]byte, len(pcm)/2)
	for i := 0; i < len(pcm)-1; i += 2 {
		sample := int16(pcm[i]) | int16(pcm[i+1])<<8
		mulaw[i/2] = mulawEncode(sample)
	}
	return mulaw
}

// mulawDecode converts a single mu-law sample to 16-bit PCM.
func mulawDecode(u byte) int16 {
	u = ^u
	sign := int16(1)
	if u&0x80 != 0 {
		sign = -1
		u &= 0x7f
	}
	exponent := (u >> 4) & 0x07
	mantissa := u & 0x0f
	sample := int16((int(mantissa)<<1 | 1) << (exponent + 2))
	sample -= 0x21
	return sign * sample
}

// mulawEncode converts a single 16-bit PCM sample to mu-law.
func mulawEncode(sample int16) byte {
	const bias = 0x84
	const clip = 32635

	sign := byte(0)
	if sample < 0 {
		sign = 0x80
		sample = -sample
	}
	if sample > clip {
		sample = clip
	}
	sample += bias

	exponent := byte(7)
	for expMask := int16(0x4000); exponent > 0 && (sample&expMask) == 0; exponent-- {
		expMask >>= 1
	}
	mantissa := byte((sample >> (exponent + 3)) & 0x0f)
	return ^(sign | (exponent << 4) | mantissa)
}
