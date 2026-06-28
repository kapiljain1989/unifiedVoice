package domain

import (
	"time"
)

type StepCfg struct {
	Timeout  time.Duration
	Required bool
}

var StepConfig = map[StepName]StepCfg{
	StepPreprocessing: {Timeout: 5 * time.Minute, Required: true},
	StepLangDetect:    {Timeout: 2 * time.Minute, Required: true},
	StepSTT:           {Timeout: 10 * time.Minute, Required: true},
	StepDiarization:   {Timeout: 5 * time.Minute, Required: false},
	StepTranslation:   {Timeout: 5 * time.Minute, Required: false},
	StepLLMEnrichment: {Timeout: 2 * time.Minute, Required: false},
	StepTTS:           {Timeout: 5 * time.Minute, Required: false},
}

type StepName string

const (
	StepIngestion     StepName = "ingestion"
	StepPreprocessing StepName = "preprocessing"
	StepLangDetect    StepName = "language_detection"
	StepSTT           StepName = "stt_inference"
	StepDiarization   StepName = "diarization"
	StepLLMEnrichment StepName = "llm_enrichment"
	StepTranslation   StepName = "translation"
	StepTTS           StepName = "tts_synthesis"
	StepNotification  StepName = "notification"
)

type StepStatus string

const (
	StepPending    StepStatus = "pending"
	StepDispatched StepStatus = "dispatched"
	StepInProgress StepStatus = "in_progress"
	StepCompleted  StepStatus = "completed"
	StepFailed     StepStatus = "failed"
	StepSkipped    StepStatus = "skipped"
)

type PipelineStatus string

const (
	PipelinePending    PipelineStatus = "pending"
	PipelineProcessing PipelineStatus = "processing"
	PipelineCompleted  PipelineStatus = "completed"
	PipelineFailed     PipelineStatus = "failed"
	PipelineCancelled  PipelineStatus = "cancelled"
)

type JobPipeline struct {
	JobID          string            `json:"job_id" db:"job_id"`
	TenantID       string            `json:"tenant_id" db:"tenant_id"`
	Status         PipelineStatus    `json:"status" db:"status"`
	Steps          []PipelineStep    `json:"steps" db:"steps"`
	CurrentStep    StepName          `json:"current_step" db:"current_step"`
	Priority       string            `json:"priority" db:"priority"`
	RetryCount     int               `json:"retry_count" db:"retry_count"`
	MaxRetries     int               `json:"max_retries" db:"max_retries"`
	DispatchParams map[string]string `json:"dispatch_params" db:"dispatch_params"`
	CreatedAt      time.Time         `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time         `json:"updated_at" db:"updated_at"`
	CompletedAt    *time.Time        `json:"completed_at,omitempty" db:"completed_at"`
}

type PipelineStep struct {
	Step            StepName   `json:"step"`
	Status          StepStatus `json:"status"`
	ProgressPercent int        `json:"progress_percent,omitempty"`
	Provider        string     `json:"provider,omitempty"`
	Model           string     `json:"model,omitempty"`
	DurationMs      int64      `json:"duration_ms,omitempty"`
	ErrorMessage    string     `json:"error_message,omitempty"`
	StartedAt       *time.Time `json:"started_at,omitempty"`
	CompletedAt     *time.Time `json:"completed_at,omitempty"`
}

func StepsForPipeline(pipelineSteps []string) []PipelineStep {
	steps := make([]PipelineStep, 0, len(pipelineSteps)+1)

	steps = append(steps, PipelineStep{
		Step:   StepIngestion,
		Status: StepCompleted,
	})

	stepMap := map[string]StepName{
		"preprocess": StepPreprocessing,
		"langdetect": StepLangDetect,
		"stt":        StepSTT,
		"diarize":    StepDiarization,
		"llm":        StepLLMEnrichment,
		"translate":  StepTranslation,
		"tts":        StepTTS,
	}

	for _, s := range pipelineSteps {
		if name, ok := stepMap[s]; ok {
			steps = append(steps, PipelineStep{
				Step:   name,
				Status: StepPending,
			})
		}
	}

	return steps
}

func (p *JobPipeline) ProgressPercent() int {
	if len(p.Steps) == 0 {
		return 0
	}
	completed := 0
	for _, s := range p.Steps {
		if s.Status == StepCompleted || s.Status == StepSkipped {
			completed++
		}
	}
	return (completed * 100) / len(p.Steps)
}

func (p *JobPipeline) NextPendingStep() *StepName {
	for _, s := range p.Steps {
		if s.Status == StepPending {
			return &s.Step
		}
	}
	return nil
}
