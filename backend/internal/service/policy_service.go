package service

import (
	"context"
	"fmt"
	"time"

	"github.com/kubefence/kubefence/internal/config"
	"github.com/kubefence/kubefence/internal/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type PolicyService struct {
	db *gorm.DB
}

func NewPolicyService(cfg *config.Config) *PolicyService {
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%d sslmode=%s",
		cfg.Database.Host, cfg.Database.User, cfg.Database.Password,
		cfg.Database.DBName, cfg.Database.Port, cfg.Database.SSLMode)
	
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("failed to connect database")
	}
	
	db.AutoMigrate(&models.Policy{}, &models.AuditLog{}, &models.WebhookConfig{})
	
	return &PolicyService{db: db}
}

func (s *PolicyService) ListPolicies(ctx context.Context) ([]models.Policy, error) {
	var policies []models.Policy
	result := s.db.WithContext(ctx).Find(&policies)
	return policies, result.Error
}

func (s *PolicyService) CreatePolicy(ctx context.Context, policy *models.Policy) (*models.Policy, error) {
	policy.ID = fmt.Sprintf("policy-%d", time.Now().Unix())
	policy.CreatedAt = time.Now()
	policy.UpdatedAt = time.Now()
	
	result := s.db.WithContext(ctx).Create(policy)
	if result.Error != nil {
		return nil, result.Error
	}
	
	s.logAudit(ctx, "CREATE", policy.Subject.Name, "policy", "SUCCESS", fmt.Sprintf("Created policy %s", policy.Name))
	
	return policy, nil
}

func (s *PolicyService) GetPolicy(ctx context.Context, id string) (*models.Policy, error) {
	var policy models.Policy
	result := s.db.WithContext(ctx).First(&policy, "id = ?", id)
	if result.Error != nil {
		return nil, result.Error
	}
	return &policy, nil
}

func (s *PolicyService) UpdatePolicy(ctx context.Context, id string, policy *models.Policy) (*models.Policy, error) {
	var existingPolicy models.Policy
	if err := s.db.WithContext(ctx).First(&existingPolicy, "id = ?", id).Error; err != nil {
		return nil, err
	}
	
	policy.ID = existingPolicy.ID
	policy.UpdatedAt = time.Now()
	
	result := s.db.WithContext(ctx).Save(policy)
	if result.Error != nil {
		return nil, result.Error
	}
	
	s.logAudit(ctx, "UPDATE", policy.Subject.Name, "policy", "SUCCESS", fmt.Sprintf("Updated policy %s", policy.Name))
	
	return policy, nil
}

func (s *PolicyService) DeletePolicy(ctx context.Context, id string) error {
	var policy models.Policy
	if err := s.db.WithContext(ctx).First(&policy, "id = ?", id).Error; err != nil {
		return err
	}
	
	result := s.db.WithContext(ctx).Delete(&policy)
	if result.Error != nil {
		return result.Error
	}
	
	s.logAudit(ctx, "DELETE", policy.Subject.Name, "policy", "SUCCESS", fmt.Sprintf("Deleted policy %s", policy.Name))
	
	return nil
}

func (s *PolicyService) ListAuditLogs(ctx context.Context) ([]models.AuditLog, error) {
	var logs []models.AuditLog
	result := s.db.WithContext(ctx).Order("timestamp desc").Find(&logs)
	return logs, result.Error
}

func (s *PolicyService) ListWebhooks(ctx context.Context) ([]models.WebhookConfig, error) {
	var webhooks []models.WebhookConfig
	result := s.db.WithContext(ctx).Find(&webhooks)
	return webhooks, result.Error
}

func (s *PolicyService) CreateWebhook(ctx context.Context, webhook *models.WebhookConfig) (*models.WebhookConfig, error) {
	webhook.ID = fmt.Sprintf("webhook-%d", time.Now().Unix())
	webhook.CreatedAt = time.Now()
	webhook.UpdatedAt = time.Now()
	
	result := s.db.WithContext(ctx).Create(webhook)
	if result.Error != nil {
		return nil, result.Error
	}
	
	return webhook, nil
}

func (s *PolicyService) UpdateWebhook(ctx context.Context, id string, webhook *models.WebhookConfig) (*models.WebhookConfig, error) {
	var existingWebhook models.WebhookConfig
	if err := s.db.WithContext(ctx).First(&existingWebhook, "id = ?", id).Error; err != nil {
		return nil, err
	}
	
	webhook.ID = existingWebhook.ID
	webhook.UpdatedAt = time.Now()
	
	result := s.db.WithContext(ctx).Save(webhook)
	if result.Error != nil {
		return nil, result.Error
	}
	
	return webhook, nil
}

func (s *PolicyService) DeleteWebhook(ctx context.Context, id string) error {
	result := s.db.WithContext(ctx).Delete(&models.WebhookConfig{}, "id = ?", id)
	return result.Error
}

func (s *PolicyService) logAudit(ctx context.Context, action, subject, resource, result, details string) {
	log := models.AuditLog{
		ID:        fmt.Sprintf("audit-%d", time.Now().UnixNano()),
		Timestamp: time.Now(),
		Action:    action,
		Subject:   subject,
		Resource:  resource,
		Result:    result,
		Details:   details,
	}
	
	s.db.WithContext(ctx).Create(&log)
}