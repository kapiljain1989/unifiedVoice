package domain

import (
	"sync"
	"time"
)

type CampaignStatus string

const (
	CampaignPreparing CampaignStatus = "preparing"
	CampaignRunning   CampaignStatus = "running"
	CampaignCompleted CampaignStatus = "completed"
	CampaignStopped   CampaignStatus = "stopped"
	CampaignFailed    CampaignStatus = "failed"
	CampaignIdle      CampaignStatus = "idle"
)

type CampaignTask struct {
	Index       int               `json:"index"`
	Status      string            `json:"status"`
	Variables   map[string]string `json:"variables,omitempty"`
	OutputText  string            `json:"output_text,omitempty"`
	DurationMs  int64             `json:"duration_ms"`
	Error       string            `json:"error,omitempty"`
	StartedAt   time.Time         `json:"started_at"`
	EndedAt     *time.Time        `json:"ended_at,omitempty"`
	WorkerID    int               `json:"worker_id"`
	HasAudio    bool              `json:"has_audio,omitempty"`
	CallStatus  string            `json:"call_status,omitempty"`
	PhoneNumber string            `json:"phone_number,omitempty"`
	CallID      string            `json:"call_id,omitempty"`
}

type CampaignEvent struct {
	Type        string `json:"type"`
	Index       int    `json:"index,omitempty"`
	OutputText  string `json:"output_text,omitempty"`
	Status      string `json:"status,omitempty"`
	Error       string `json:"error,omitempty"`
	Total       int    `json:"total,omitempty"`
	CallStatus  string `json:"call_status,omitempty"`
	PhoneNumber string `json:"phone_number,omitempty"`
}

type CampaignRun struct {
	AgentID        string         `json:"agent_id"`
	TenantID       string         `json:"tenant_id"`
	Status         CampaignStatus `json:"status"`
	Concurrency    int            `json:"concurrency"`
	StartedAt      time.Time      `json:"started_at"`
	TotalTasks     int            `json:"total_tasks"`
	CompletedTasks int            `json:"completed_tasks"`
	FailedTasks    int            `json:"failed_tasks"`
	TaskLog        []CampaignTask `json:"task_log"`
	ErrorMsg       string         `json:"error_msg,omitempty"`

	Mu       sync.Mutex            `json:"-"`
	Cancel   func()                `json:"-"`
	Queue    chan map[string]string `json:"-"`
	AudioOut chan []byte            `json:"-"`
	EventOut chan CampaignEvent     `json:"-"`
}

const MaxCampaignTaskLog = 500

func (r *CampaignRun) AppendTask(t CampaignTask) int {
	idx := len(r.TaskLog)
	r.TaskLog = append(r.TaskLog, t)
	if len(r.TaskLog) > MaxCampaignTaskLog {
		r.TaskLog = r.TaskLog[len(r.TaskLog)-MaxCampaignTaskLog:]
		idx = len(r.TaskLog) - 1
	}
	return idx
}

func (r *CampaignRun) SendEvent(evt CampaignEvent) {
	if r.EventOut == nil {
		return
	}
	select {
	case r.EventOut <- evt:
	default:
	}
}

func (r *CampaignRun) SendAudio(chunk []byte) {
	if r.AudioOut == nil {
		return
	}
	select {
	case r.AudioOut <- chunk:
	default:
	}
}
