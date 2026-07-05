package provider

import (
	"context"
	"time"
)

// TelephonyProvider defines the interface for voice call management.
// Implementations support Asterisk (ARI) and Twilio SIP telephony platforms.
// Provides call lifecycle management, audio handling, DTMF collection, and call transfers.
//
// Implementations: AsteriskProvider, TwilioProvider
type TelephonyProvider interface {
	// AnswerCall answers an incoming call.
	AnswerCall(ctx context.Context, callID string) error

	// RejectCall rejects an incoming call with an optional reason.
	RejectCall(ctx context.Context, callID string, reason string) error

	// EndCall terminates an active call.
	EndCall(ctx context.Context, callID string) error

	// AudioStream returns a bidirectional audio source for the call.
	// Implementation varies: Asterisk uses AudioSocket, Twilio uses Media Streams WebSocket.
	AudioStream(ctx context.Context, callID string) (AudioSource, error)

	// HoldCall places a call on hold, optionally playing music from musicURL.
	HoldCall(ctx context.Context, callID string, musicURL string) error

	// ResumeCall resumes a held call.
	ResumeCall(ctx context.Context, callID string) error

	// MuteCall mutes the inbound audio stream of a call.
	MuteCall(ctx context.Context, callID string) error

	// UnmuteCall unmutes the inbound audio stream of a call.
	UnmuteCall(ctx context.Context, callID string) error

	// CollectDTMF waits for DTMF digits with a timeout and finish key.
	// maxDigits: maximum number of digits to collect (0 = no limit)
	// timeout: maximum wait time for input
	// finishKey: digit that completes collection (typically "#")
	CollectDTMF(ctx context.Context, callID string, maxDigits int, timeout time.Duration, finishKey string) (string, error)

	// SendDTMF sends DTMF digits to a call.
	SendDTMF(ctx context.Context, callID string, digits string) error

	// BlindTransfer transfers a call to target without waiting for answer.
	BlindTransfer(ctx context.Context, callID, target, callerID string) error

	// AttendedTransfer initiates an attended transfer with optional announcement.
	// Caller waits for target to answer before completing the transfer.
	AttendedTransfer(ctx context.Context, callID, target, callerID, announcement string) error

	// MakeCall originates a new outbound call from 'from' to 'to'.
	// Returns the call ID or error.
	MakeCall(ctx context.Context, from, to string, opts OutboundOpts) (callID string, err error)

	// CreateConference creates a new conference bridge with the given options.
	// Returns the conference ID or error.
	CreateConference(ctx context.Context, opts ConferenceOpts) (confID string, err error)

	// AddToConference adds a call to an existing conference.
	AddToConference(ctx context.Context, confID, callID string) error

	// RemoveFromConference removes a call from a conference.
	RemoveFromConference(ctx context.Context, confID, callID string) error

	// StartRecording begins recording a call.
	// Returns the recording ID or error.
	StartRecording(ctx context.Context, callID string) (recordingID string, err error)

	// StopRecording stops an active recording.
	StopRecording(ctx context.Context, callID, recordingID string) error
}

// AudioSource represents a bidirectional audio stream for a phone call.
// It allows reading received audio and writing audio to be sent.
type AudioSource interface {
	// ReadAudio returns a channel that yields audio chunks from the call.
	// The channel closes when the call ends.
	ReadAudio() <-chan []byte

	// WriteAudio sends audio data to the call.
	WriteAudio(data []byte) error

	// SampleRate returns the audio sample rate in Hz (e.g., 8000, 16000).
	SampleRate() int

	// Close releases the audio stream resources.
	Close() error
}

// OutboundOpts specifies parameters for making an outbound call.
type OutboundOpts struct {
	DialTimeout    time.Duration // Timeout for call setup (0 = use provider default)
	MachineDetect  bool          // Enable answering machine detection
	Retries        int           // Number of retries on failure (Twilio only)
	StatusCallback string        // Webhook URL for call status updates
}

// ConferenceOpts specifies parameters for creating a conference bridge.
type ConferenceOpts struct {
	MaxParticipants int // Maximum participants (0 = unlimited)
	MuteOnJoin      bool // Mute participants when they join
	Record          bool // Record the conference
}

// SIPRecServer handles SIP recording requests (RFC 7865).
// Used for recording calls to meet compliance and monitoring requirements.
type SIPRecServer interface {
	// HandleInvite processes an incoming SIP INVITE for call recording.
	// Returns a session handle for the recording.
	HandleInvite(ctx context.Context, invite *SIPRecInvite) (*SIPRecSession, error)

	// GetSession retrieves an active recording session by ID.
	GetSession(ctx context.Context, sessionID string) (*SIPRecSession, error)

	// ListSessions returns all active recording sessions for a tenant.
	ListSessions(ctx context.Context, tenantID string) ([]SIPRecSession, error)

	// StopSession terminates a recording session.
	StopSession(ctx context.Context, sessionID string) error
}

// SIPRecInvite contains parameters from a SIP INVITE for call recording.
type SIPRecInvite struct {
	CallID      string // Unique call identifier
	FromURI     string // Caller SIP URI
	ToURI       string // Callee SIP URI
	SDPOffer    string // SDP offer from caller
	RSMetadata  string // Recording metadata
	CallerLabel string // Label for caller in recording
	CalleeLabel string // Label for callee in recording
}

// SIPRecSession represents an active call recording session.
type SIPRecSession struct {
	SessionID    string       // Unique session ID
	TenantID     string       // Tenant owning the recording
	CallID       string       // Associated call ID
	CallerURI    string       // Caller SIP URI
	CalleeURI    string       // Callee SIP URI
	CallerStream <-chan []byte // Audio stream from caller
	CalleeStream <-chan []byte // Audio stream from callee
	RecordingID  string       // ID of the recording file
	StoragePath  string       // Path where recording is stored
	StartedAt    time.Time    // When the recording started
	Status       string       // Recording status (active, stopped, etc.)
}

// CallEvent represents a state change or event during a call.
type CallEvent struct {
	CallID    string            // Call ID associated with the event
	EventType CallEventType     // Type of event
	Data      map[string]string // Additional event data
}

// CallEventType enumerates the types of call events.
type CallEventType string

const (
	CallEventRinging     CallEventType = "ringing"     // Call is ringing
	CallEventAnswered    CallEventType = "answered"    // Call was answered
	CallEventCompleted   CallEventType = "completed"   // Call completed normally
	CallEventFailed      CallEventType = "failed"      // Call failed
	CallEventDTMF        CallEventType = "dtmf"        // DTMF received
	CallEventTransferred CallEventType = "transferred" // Call transferred
	CallEventHeld        CallEventType = "held"        // Call placed on hold
	CallEventResumed     CallEventType = "resumed"     // Call resumed from hold
)
