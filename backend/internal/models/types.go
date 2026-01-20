package models

import (
	"time"
)

// Subject represents a subject to apply a filter to
type Subject struct {
	Kind      string `json:"kind"`
	Name      string `json:"name"`
	Namespace string `json:"namespace,omitempty"`
}

// Rule represents an API filtering rule
type Rule struct {
	APIGroups []string `json:"apiGroups"`
	Resources []string `json:"resources"`
	Verbs     []string `json:"verbs"`
}

// Policy represents a stored policy in the database
type Policy struct {
	ID          string    `json:"id" gorm:"primaryKey"`
	Name        string    `json:"name"`
	Subject     Subject   `json:"subject"`
	Rules       []Rule    `json:"rules"`
	Status      string    `json:"status"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt   time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

// AuditLog represents an audit log entry
type AuditLog struct {
	ID        string    `json:"id" gorm:"primaryKey"`
	Timestamp time.Time `json:"timestamp" gorm:"autoCreateTime"`
	Action    string    `json:"action"`
	Subject   string    `json:"subject"`
	Resource  string    `json:"resource"`
	Result    string    `json:"result"`
	Details   string    `json:"details"`
}

// RBACAnalysis represents the result of RBAC analysis
type RBACAnalysis struct {
	ID           string    `json:"id" gorm:"primaryKey"`
	Subject      Subject   `json:"subject"`
	CurrentRules []Rule    `json:"current_rules"`
	Recommended  []Rule    `json:"recommended"`
	RiskScore    int       `json:"risk_score"`
	AnalysisDate time.Time `json:"analysis_date" gorm:"autoCreateTime"`
}

// WebhookConfig represents an admission webhook configuration
type WebhookConfig struct {
	ID        string    `json:"id" gorm:"primaryKey"`
	Name      string    `json:"name"`
	URL       string    `json:"url"`
	Rules     []Rule    `json:"rules"`
	Timeout   int       `json:"timeout"`
	Enabled   bool      `json:"enabled"`
	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}