package service

import (
	"context"
	"fmt"

	"go.uber.org/zap"

	"github.com/unifiedvoice/pkg/observability"
	"github.com/unifiedvoice/services/agent-engine/internal/domain"
	"github.com/unifiedvoice/services/agent-engine/internal/repository"
)

type RAGFlowProvisioningService interface {
	ProvisionUser(ctx context.Context, tenantID, userID, email, fullName string) error
}

type ragflowProvisioningService struct {
	ragflowUserRepo repository.RAGFlowUserRepo
	credSvc         CredentialService
	ragflowBaseURL  string
	logger          *zap.Logger
}

func NewRAGFlowProvisioningService(
	ragflowUserRepo repository.RAGFlowUserRepo,
	credSvc CredentialService,
	ragflowBaseURL string,
) RAGFlowProvisioningService {
	return &ragflowProvisioningService{
		ragflowUserRepo: ragflowUserRepo,
		credSvc:         credSvc,
		ragflowBaseURL:  ragflowBaseURL,
		logger:          observability.Logger().Named("ragflow-provisioning"),
	}
}

func (s *ragflowProvisioningService) ProvisionUser(ctx context.Context, tenantID, userID, email, fullName string) error {
	exists, err := s.ragflowUserRepo.UserExistsByEmail(ctx, email)
	if err != nil {
		return fmt.Errorf("checking existing ragflow user: %w", err)
	}
	if exists {
		s.logger.Info("ragflow user already exists, skipping", zap.String("email", email))
		return nil
	}

	nickname := fullName
	if nickname == "" {
		nickname = email
	}

	_, apiToken, err := s.ragflowUserRepo.ProvisionUser(ctx, email, nickname)
	if err != nil {
		return fmt.Errorf("provisioning ragflow user: %w", err)
	}

	_, err = s.credSvc.Create(ctx, tenantID, userID, CreateCredentialRequest{
		Name:           "RAGFlow (auto-provisioned)",
		CredentialType: domain.CredTypeRAGFlow,
		Provider:       "ragflow",
		SecretData: domain.DecryptedCredential{
			APIKey:  apiToken,
			BaseURL: s.ragflowBaseURL,
		},
	})
	if err != nil {
		return fmt.Errorf("creating ragflow credential: %w", err)
	}

	s.logger.Info("ragflow user provisioned",
		zap.String("email", email),
		zap.String("tenant_id", tenantID),
	)

	return nil
}
