package provider

import (
	"context"
	"time"
)

type TelephonyProvider interface {
	AnswerCall(ctx context.Context, callID string) error
	RejectCall(ctx context.Context, callID string, reason string) error
	EndCall(ctx context.Context, callID string) error

	AudioStream(ctx context.Context, callID string) (AudioSource, error)

	HoldCall(ctx context.Context, callID string, musicURL string) error
	ResumeCall(ctx context.Context, callID string) error
	MuteCall(ctx context.Context, callID string) error
	UnmuteCall(ctx context.Context, callID string) error

	CollectDTMF(ctx context.Context, callID string, maxDigits int, timeout time.Duration, finishKey string) (string, error)
	SendDTMF(ctx context.Context, callID string, digits string) error

	BlindTransfer(ctx context.Context, callID, target, callerID string) error
	AttendedTransfer(ctx context.Context, callID, target, callerID, announcement string) error

	MakeCall(ctx context.Context, from, to string, opts OutboundOpts) (callID string, err error)

	CreateConference(ctx context.Context, opts ConferenceOpts) (confID string, err error)
	AddToConference(ctx context.Context, confID, callID string) error
	RemoveFromConference(ctx context.Context, confID, callID string) error

	StartRecording(ctx context.Context, callID string) (recordingID string, err error)
	StopRecording(ctx context.Context, callID, recordingID string) error
}

type AudioSource interface {
	ReadAudio() <-chan []byte
	WriteAudio(data []byte) error
	SampleRate() int
	Close() error
}

type OutboundOpts struct {
	DialTimeout    time.Duration
	MachineDetect  bool
	Retries        int
	StatusCallback string
}

type ConferenceOpts struct {
	MaxParticipants int
	MuteOnJoin      bool
	Record          bool
}

type SIPRecServer interface {
	HandleInvite(ctx context.Context, invite *SIPRecInvite) (*SIPRecSession, error)
	GetSession(ctx context.Context, sessionID string) (*SIPRecSession, error)
	ListSessions(ctx context.Context, tenantID string) ([]SIPRecSession, error)
	StopSession(ctx context.Context, sessionID string) error
}

type SIPRecInvite struct {
	CallID      string
	FromURI     string
	ToURI       string
	SDPOffer    string
	RSMetadata  string
	CallerLabel string
	CalleeLabel string
}

type SIPRecSession struct {
	SessionID    string
	TenantID     string
	CallID       string
	CallerURI    string
	CalleeURI    string
	CallerStream <-chan []byte
	CalleeStream <-chan []byte
	RecordingID  string
	StoragePath  string
	StartedAt    time.Time
	Status       string
}

type CallEvent struct {
	CallID    string
	EventType CallEventType
	Data      map[string]string
}

type CallEventType string

const (
	CallEventRinging      CallEventType = "ringing"
	CallEventAnswered     CallEventType = "answered"
	CallEventCompleted    CallEventType = "completed"
	CallEventFailed       CallEventType = "failed"
	CallEventDTMF         CallEventType = "dtmf"
	CallEventTransferred  CallEventType = "transferred"
	CallEventHeld         CallEventType = "held"
	CallEventResumed      CallEventType = "resumed"
)
