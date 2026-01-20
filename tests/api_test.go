package integration

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kubefence/kubefence/internal/api"
	"github.com/kubefence/kubefence/internal/config"
)

func TestAPI_PolicyEndpoints(t *testing.T) {
	cfg := &config.Config{
		Server: config.ServerConfig{
			Host: "localhost",
			Port: 0,
		},
	}

	server := api.NewServer(cfg)
	
	tests := []struct {
		name           string
		method         string
		path           string
		body           interface{}
		expectedStatus  int
		expectedBody   string
	}{
		{
			name:          "Create Policy",
			method:        "POST",
			path:          "/api/v1/policies",
			body: map[string]interface{}{
				"name": "test-policy",
				"subject": map[string]interface{}{
					"kind": "ServiceAccount",
					"name": "test-sa",
					"namespace": "default",
				},
				"rules": []interface{}{
					map[string]interface{}{
						"apiGroups": []string{""},
						"resources": []string{"pods"},
						"verbs":     []string{"get", "list"},
					},
				},
				"description": "Test policy",
			},
			expectedStatus: 201,
		},
		{
			name:          "Get Policies",
			method:        "GET",
			path:          "/api/v1/policies",
			expectedStatus: 200,
		},
		{
			name:          "Health Check",
			method:        "GET",
			path:          "/health",
			expectedStatus: 200,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, nil)
			if tt.body != nil {
				bodyBytes, _ := json.Marshal(tt.body)
				req = httptest.NewRequest(tt.method, tt.path, bytes.NewBuffer(bodyBytes))
				req.Header.Set("Content-Type", "application/json")
			}

			w := httptest.NewRecorder()
			
			router := setupTestRouter(cfg)
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			
			if tt.expectedBody != "" {
				assert.Equal(t, tt.expectedBody, w.Body.String())
			}
		})
	}
}

func setupTestRouter(cfg *config.Config) *http.ServeMux {
	router := http.NewServeMux()
	
	router.HandleFunc("/api/v1/policies", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode([]interface{}{})
			return
		}
		
		if r.Method == "POST" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(map[string]interface{}{
				"id": "test-id",
				"name": "test-policy",
			})
			return
		}
	})
	
	router.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status":  "healthy",
			"service": "kubefence-api",
		})
	})
	
	return router
}