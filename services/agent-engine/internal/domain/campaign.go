package domain

import (
	"sync"
	"time"
)

// CampaignStatus represents the lifecycle state of a campaign execution.
// Valid values are: preparing, running, completed, stopped, failed, idle.
type CampaignStatus string

const (
	// CampaignPreparing indicates the campaign is being set up before execution.
	CampaignPreparing CampaignStatus = "preparing"
	// CampaignRunning indicates the campaign is actively processing tasks.
	CampaignRunning CampaignStatus = "running"
	// CampaignCompleted indicates the campaign finished successfully.
	CampaignCompleted CampaignStatus = "completed"
	// CampaignStopped indicates the campaign was manually stopped.
	CampaignStopped CampaignStatus = "stopped"
	// CampaignFailed indicates the campaign encountered a fatal error.
	CampaignFailed CampaignStatus = "failed"
	// CampaignIdle indicates the campaign is idle and ready to be run.
	CampaignIdle CampaignStatus = "idle"
)

// CampaignTask represents a single unit of work within a campaign.
// Each task corresponds to one execution of the agent with a set of variables.
//
// Example JSON:
//
//	{
//	  "index": 0,
//	  "status": "completed",
//	  "variables": {"recipient": "alice@example.com"},
//	  "output_text": "Hello Alice",
//	  "duration_ms": 5000,
//	  "started_at": "2026-07-05T10:30:00Z",
//	  "ended_at": "2026-07-05T10:30:05Z",
//	  "worker_id": 1,
//	  "call_status": "completed"
//	}
type CampaignTask struct {
	// Index is the zero-based position of this task in the campaign.
	Index int `json:"index"`
	// Status indicates the task state (e.g., "pending", "running", "completed", "failed").
	Status string `json:"status"`
	// Variables contains the input variables passed to the agent for this task.
	Variables map[string]string `json:"variables,omitempty"`
	// OutputText contains the final text output from the agent execution.
	OutputText string `json:"output_text,omitempty"`
	// DurationMs is the total execution time in milliseconds.
	DurationMs int64 `json:"duration_ms"`
	// Error contains error details if the task failed.
	Error string `json:"error,omitempty"`
	// StartedAt is the timestamp when task execution began.
	StartedAt time.Time `json:"started_at"`
	// EndedAt is the timestamp when task execution completed (nil if still running).
	EndedAt *time.Time `json:"ended_at,omitempty"`
	// WorkerID identifies which worker processed this task.
	WorkerID int `json:"worker_id"`
	// HasAudio indicates whether audio output was generated for this task.
	HasAudio bool `json:"has_audio,omitempty"`
	// CallStatus indicates the SIP/telephony call status (e.g., "completed", "failed").
	CallStatus string `json:"call_status,omitempty"`
	// PhoneNumber is the phone number associated with this task (for outbound calls).
	PhoneNumber string `json:"phone_number,omitempty"`
	// CallID is the unique identifier for the SIP call.
	CallID string `json:"call_id,omitempty"`
}

// CampaignEvent represents a real-time event during campaign execution.
// Events are streamed to clients via WebSocket to provide live progress updates.
//
// Example JSON for task completion event:
//
//	{
//	  "type": "task_completed",
//	  "index": 0,
//	  "output_text": "Hello Alice",
//	  "status": "completed",
//	  "call_status": "completed"
//	}
type CampaignEvent struct {
	// Type indicates the event kind (e.g., "task_started", "task_completed", "campaign_finished").
	Type string `json:"type"`
	// Index is the zero-based position of the task associated with this event.
	Index int `json:"index,omitempty"`
	// OutputText contains partial or final text output from the task.
	OutputText string `json:"output_text,omitempty"`
	// Status indicates the current status of the task.
	Status string `json:"status,omitempty"`
	// Error contains error details if the event represents a failure.
	Error string `json:"error,omitempty"`
	// Total is the total number of tasks in the campaign.
	Total int `json:"total,omitempty"`
	// CallStatus indicates the SIP/telephony call status.
	CallStatus string `json:"call_status,omitempty"`
	// PhoneNumber is the phone number associated with the task.
	PhoneNumber string `json:"phone_number,omitempty"`
}

// CampaignRun represents a single execution of a campaign with multiple concurrent tasks.
// It maintains runtime state, coordination channels, and execution history.
//
// Example JSON:
//
//	{
//	  "agent_id": "agent_123",
//	  "tenant_id": "tenant_456",
//	  "status": "running",
//	  "concurrency": 5,
//	  "started_at": "2026-07-05T10:30:00Z",
//	  "total_tasks": 100,
//	  "completed_tasks": 25,
//	  "failed_tasks": 2,
//	  "task_log": [...]
//	}
type CampaignRun struct {
	// AgentID is the ID of the agent being executed in the campaign.
	AgentID string `json:"agent_id"`
	// TenantID identifies the tenant that owns this campaign run.
	TenantID string `json:"tenant_id"`
	// Status is the current campaign execution state.
	Status CampaignStatus `json:"status"`
	// Concurrency is the number of worker tasks that run in parallel.
	Concurrency int `json:"concurrency"`
	// StartedAt is the timestamp when the campaign execution began.
	StartedAt time.Time `json:"started_at"`
	// TotalTasks is the total number of tasks in the campaign.
	TotalTasks int `json:"total_tasks"`
	// CompletedTasks is the number of tasks that completed successfully.
	CompletedTasks int `json:"completed_tasks"`
	// FailedTasks is the number of tasks that failed.
	FailedTasks int `json:"failed_tasks"`
	// TaskLog maintains a history of task executions (kept to MaxCampaignTaskLog size).
	TaskLog []CampaignTask `json:"task_log"`
	// ErrorMsg contains an error message if the campaign failed.
	ErrorMsg string `json:"error_msg,omitempty"`

	// Mu protects concurrent access to the CampaignRun struct.
	Mu sync.Mutex `json:"-"`
	// Cancel is a function that stops the campaign execution when called.
	Cancel func() `json:"-"`
	// Queue is a channel through which task variables are sent to workers.
	Queue chan map[string]string `json:"-"`
	// AudioOut is a channel through which audio output is streamed.
	AudioOut chan []byte `json:"-"`
	// EventOut is a channel through which real-time events are broadcast to clients.
	EventOut chan CampaignEvent `json:"-"`
}

// MaxCampaignTaskLog is the maximum number of tasks to retain in the task log.
// When this limit is exceeded, the oldest tasks are discarded.
const MaxCampaignTaskLog = 500

// AppendTask adds a task to the campaign's task log, maintaining the maximum log size.
// It returns the final index of the appended task. If the log exceeds MaxCampaignTaskLog,
// the oldest tasks are removed to maintain the size limit.
//
// Example:
//
//	task := CampaignTask{Index: 0, Status: "completed"}
//	idx := campaign.AppendTask(task)
func (r *CampaignRun) AppendTask(t CampaignTask) int {
	idx := len(r.TaskLog)
	r.TaskLog = append(r.TaskLog, t)
	if len(r.TaskLog) > MaxCampaignTaskLog {
		r.TaskLog = r.TaskLog[len(r.TaskLog)-MaxCampaignTaskLog:]
		idx = len(r.TaskLog) - 1
	}
	return idx
}

// SendEvent sends a campaign event on the EventOut channel if available.
// It is non-blocking: if the channel is full, the event is dropped silently
// to prevent goroutine blocking during high-frequency event generation.
//
// Example:
//
//	campaign.SendEvent(CampaignEvent{
//	  Type: "task_completed",
//	  Index: 0,
//	})
func (r *CampaignRun) SendEvent(evt CampaignEvent) {
	if r.EventOut == nil {
		return
	}
	select {
	case r.EventOut <- evt:
	default:
	}
}

// SendAudio sends an audio chunk on the AudioOut channel if available.
// It is non-blocking: if the channel is full, the chunk is dropped silently
// to prevent goroutine blocking during high-frequency audio streaming.
//
// Example:
//
//	audioChunk := []byte{0x00, 0x01, 0x02, ...}
//	campaign.SendAudio(audioChunk)
func (r *CampaignRun) SendAudio(chunk []byte) {
	if r.AudioOut == nil {
		return
	}
	select {
	case r.AudioOut <- chunk:
	default:
	}
}
