package service

import (
	"context"
	"fmt"

	"go.uber.org/zap"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/unifiedvoice/pkg/kafka"
	"github.com/unifiedvoice/pkg/observability"
	"github.com/unifiedvoice/services/orchestrator/internal/domain"
	orchestratorv1 "github.com/unifiedvoice/proto/gen/orchestrator/v1"
)

var stepTopicMap = map[domain.StepName]string{
	domain.StepPreprocessing: "dispatch.preprocessing",
	domain.StepLangDetect:    "dispatch.langdetect",
	domain.StepSTT:           "dispatch.stt",
	domain.StepDiarization:   "dispatch.diarization",
	domain.StepLLMEnrichment: "dispatch.llm",
	domain.StepTranslation:   "dispatch.translation",
	domain.StepTTS:           "dispatch.tts",
	domain.StepNotification:  "dispatch.notification",
}

const lifecycleTopic = "jobs.lifecycle"

type kafkaDispatcher struct {
	producers         map[string]*kafka.Producer
	lifecycleProducer *kafka.Producer
	logger            *zap.Logger
}

func NewKafkaDispatcher(brokers []string) (*kafkaDispatcher, error) {
	producers := make(map[string]*kafka.Producer)

	for _, topic := range stepTopicMap {
		producers[topic] = kafka.NewProducer(kafka.ProducerConfig{
			Brokers: brokers,
			Topic:   topic,
		})
	}

	lifecycleProducer := kafka.NewProducer(kafka.ProducerConfig{
		Brokers: brokers,
		Topic:   lifecycleTopic,
	})

	return &kafkaDispatcher{
		producers:         producers,
		lifecycleProducer: lifecycleProducer,
		logger:            observability.Logger().Named("dispatcher"),
	}, nil
}

func (d *kafkaDispatcher) Dispatch(ctx context.Context, jobID, tenantID string, step domain.StepName, params map[string]string) error {
	topic, ok := stepTopicMap[step]
	if !ok {
		return fmt.Errorf("no topic mapped for step %s", step)
	}

	producer, ok := d.producers[topic]
	if !ok {
		return fmt.Errorf("no producer for topic %s", topic)
	}

	event := &orchestratorv1.DispatchEvent{
		JobId:        jobID,
		TenantId:     tenantID,
		Step:         string(step),
		Params:       params,
		DispatchedAt: timestamppb.Now(),
	}

	d.logger.Info("dispatching step",
		zap.String("job_id", jobID),
		zap.String("step", string(step)),
		zap.String("topic", topic),
	)

	return producer.PublishProto(ctx, jobID, event)
}

func (d *kafkaDispatcher) PublishLifecycleEvent(ctx context.Context, event *orchestratorv1.JobLifecycleEvent) error {
	d.logger.Info("publishing lifecycle event",
		zap.String("job_id", event.JobId),
		zap.String("status", event.Status),
	)
	return d.lifecycleProducer.PublishProto(ctx, event.JobId, event)
}

func (d *kafkaDispatcher) Close() {
	for _, p := range d.producers {
		p.Close()
	}
	d.lifecycleProducer.Close()
}
