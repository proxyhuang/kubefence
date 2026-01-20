package api

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/kubefence/kubefence/internal/config"
	"github.com/kubefence/kubefence/internal/models"
	"github.com/kubefence/kubefence/internal/service"
)

type Server struct {
	config  *config.Config
	policyService *service.PolicyService
	rbacService   *service.RBACService
}

func NewServer(cfg *config.Config) *Server {
	return &Server{
		config:       cfg,
		policyService: service.NewPolicyService(cfg),
		rbacService:   service.NewRBACService(cfg),
	}
}

func (s *Server) Start(host string, port int) {
	router := gin.Default()
	
	s.setupRoutes(router)
	
	addr := host + ":" + strconv.Itoa(port)
	router.Run(addr)
}

func (s *Server) setupRoutes(router *gin.Engine) {
	v1 := router.Group("/api/v1")
	{
		policies := v1.Group("/policies")
		{
			policies.GET("", s.listPolicies)
			policies.POST("", s.createPolicy)
			policies.GET("/:id", s.getPolicy)
			policies.PUT("/:id", s.updatePolicy)
			policies.DELETE("/:id", s.deletePolicy)
		}
		
		analysis := v1.Group("/analysis")
		{
			analysis.POST("/rbac", s.analyzeRBAC)
			analysis.GET("/rbac/:subject", s.getRBACAnalysis)
		}
		
		audit := v1.Group("/audit")
		{
			audit.GET("", s.listAuditLogs)
		}
		
		webhooks := v1.Group("/webhooks")
		{
			webhooks.GET("", s.listWebhooks)
			webhooks.POST("", s.createWebhook)
			webhooks.PUT("/:id", s.updateWebhook)
			webhooks.DELETE("/:id", s.deleteWebhook)
		}
	}
	
	router.GET("/health", s.healthCheck)
}

func (s *Server) listPolicies(c *gin.Context) {
	policies, err := s.policyService.ListPolicies(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, policies)
}

func (s *Server) createPolicy(c *gin.Context) {
	var policy models.Policy
	if err := c.ShouldBindJSON(&policy); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	createdPolicy, err := s.policyService.CreatePolicy(c.Request.Context(), &policy)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusCreated, createdPolicy)
}

func (s *Server) getPolicy(c *gin.Context) {
	id := c.Param("id")
	policy, err := s.policyService.GetPolicy(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, policy)
}

func (s *Server) updatePolicy(c *gin.Context) {
	id := c.Param("id")
	var policy models.Policy
	if err := c.ShouldBindJSON(&policy); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	updatedPolicy, err := s.policyService.UpdatePolicy(c.Request.Context(), id, &policy)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, updatedPolicy)
}

func (s *Server) deletePolicy(c *gin.Context) {
	id := c.Param("id")
	err := s.policyService.DeletePolicy(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusNoContent, nil)
}

func (s *Server) analyzeRBAC(c *gin.Context) {
	var request struct {
		Subject models.Subject `json:"subject"`
	}
	
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	analysis, err := s.rbacService.AnalyzeRBAC(c.Request.Context(), request.Subject)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, analysis)
}

func (s *Server) getRBACAnalysis(c *gin.Context) {
	subject := c.Param("subject")
	analysis, err := s.rbacService.GetAnalysis(c.Request.Context(), subject)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, analysis)
}

func (s *Server) listAuditLogs(c *gin.Context) {
	logs, err := s.policyService.ListAuditLogs(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, logs)
}

func (s *Server) listWebhooks(c *gin.Context) {
	webhooks, err := s.policyService.ListWebhooks(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, webhooks)
}

func (s *Server) createWebhook(c *gin.Context) {
	var webhook models.WebhookConfig
	if err := c.ShouldBindJSON(&webhook); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	createdWebhook, err := s.policyService.CreateWebhook(c.Request.Context(), &webhook)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusCreated, createdWebhook)
}

func (s *Server) updateWebhook(c *gin.Context) {
	id := c.Param("id")
	var webhook models.WebhookConfig
	if err := c.ShouldBindJSON(&webhook); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	updatedWebhook, err := s.policyService.UpdateWebhook(c.Request.Context(), id, &webhook)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, updatedWebhook)
}

func (s *Server) deleteWebhook(c *gin.Context) {
	id := c.Param("id")
	err := s.policyService.DeleteWebhook(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusNoContent, nil)
}

func (s *Server) healthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "healthy",
		"service": "kubefence-api",
	})
}