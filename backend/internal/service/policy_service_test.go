package service

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kubefence/kubefence/internal/config"
	"github.com/kubefence/kubefence/internal/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestPolicyService_CreatePolicy(t *testing.T) {
	db, mock := setupTestDB(t)
	defer func() {
		sqlDB, _ := db.DB()
		sqlDB.Close()
	}()

	service := &PolicyService{db: db}

	policy := &models.Policy{
		Name: "test-policy",
		Subject: models.Subject{
			Kind: "ServiceAccount",
			Name: "test-sa",
			Namespace: "default",
		},
		Rules: []models.Rule{
			{
				APIGroups: []string{""},
				Resources: []string{"pods"},
				Verbs:     []string{"get", "list"},
			},
		},
		Description: "Test policy",
	}

	created, err := service.CreatePolicy(context.Background(), policy)
	require.NoError(t, err)
	assert.NotEmpty(t, created.ID)
	assert.Equal(t, policy.Name, created.Name)
	assert.WithinDuration(t, time.Now().Add(-time.Minute), created.CreatedAt, time.Minute)
}

func TestPolicyService_GetPolicy(t *testing.T) {
	db, mock := setupTestDB(t)
	defer func() {
		sqlDB, _ := db.DB()
		sqlDB.Close()
	}()

	service := &PolicyService{db: db}

	policy := &models.Policy{
		Name: "test-policy",
		Subject: models.Subject{
			Kind: "ServiceAccount",
			Name: "test-sa",
		},
		Rules: []models.Rule{
			{
				APIGroups: []string{""},
				Resources: []string{"pods"},
				Verbs:     []string{"get"},
			},
		},
	}

	created, err := service.CreatePolicy(context.Background(), policy)
	require.NoError(t, err)

	retrieved, err := service.GetPolicy(context.Background(), created.ID)
	require.NoError(t, err)
	assert.Equal(t, created.ID, retrieved.ID)
	assert.Equal(t, created.Name, retrieved.Name)
}

func TestPolicyService_ListPolicies(t *testing.T) {
	db, mock := setupTestDB(t)
	defer func() {
		sqlDB, _ := db.DB()
		sqlDB.Close()
	}()

	service := &PolicyService{db: db}

	for i := 0; i < 3; i++ {
		policy := &models.Policy{
			Name: fmt.Sprintf("test-policy-%d", i),
			Subject: models.Subject{
				Kind: "ServiceAccount",
				Name: fmt.Sprintf("test-sa-%d", i),
			},
			Rules: []models.Rule{
				{
					APIGroups: []string{""},
					Resources: []string{"pods"},
					Verbs:     []string{"get"},
				},
			},
		}
		_, err := service.CreatePolicy(context.Background(), policy)
		require.NoError(t, err)
	}

	policies, err := service.ListPolicies(context.Background())
	require.NoError(t, err)
	assert.Len(t, policies, 3)
}

func setupTestDB(t *testing.T) (*gorm.DB, sqlmock.Sqlmock) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)

	gormDB, err := gorm.Open(postgres.New(postgres.Config{
		Conn: db,
	}), &gorm.Config{})
	require.NoError(t, err)

	return gormDB, mock
}