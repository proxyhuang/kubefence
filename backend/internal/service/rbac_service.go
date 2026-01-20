package service

import (
	"context"
	"fmt"
	"time"

	"github.com/kubefence/kubefence/internal/config"
	"github.com/kubefence/kubefence/internal/models"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
)

type RBACService struct {
	clientset *kubernetes.Clientset
}

func NewRBACService(cfg *config.Config) *RBACService {
	kubeConfig, err := rest.InClusterConfig()
	if err != nil {
		panic(err.Error())
	}
	
	clientset, err := kubernetes.NewForConfig(kubeConfig)
	if err != nil {
		panic(err.Error())
	}
	
	return &RBACService{clientset: clientset}
}

func (s *RBACService) AnalyzeRBAC(ctx context.Context, subject models.Subject) (*models.RBACAnalysis, error) {
	currentRules, err := s.getCurrentRules(ctx, subject)
	if err != nil {
		return nil, err
	}
	
	recommended := s.generateMinimalRules(currentRules)
	riskScore := s.calculateRiskScore(currentRules, recommended)
	
	analysis := &models.RBACAnalysis{
		ID:           fmt.Sprintf("analysis-%d", time.Now().Unix()),
		Subject:      subject,
		CurrentRules: currentRules,
		Recommended:  recommended,
		RiskScore:    riskScore,
		AnalysisDate: time.Now(),
	}
	
	return analysis, nil
}

func (s *RBACService) GetAnalysis(ctx context.Context, subject string) (*models.RBACAnalysis, error) {
	return nil, fmt.Errorf("not implemented")
}

func (s *RBACService) getCurrentRules(ctx context.Context, subject models.Subject) ([]models.Rule, error) {
	var rules []models.Rule
	
	switch subject.Kind {
	case "ServiceAccount":
		roles, err := s.clientset.RbacV1().Roles(subject.Namespace).List(ctx, metav1.ListOptions{})
		if err != nil {
			return nil, err
		}
		
		for _, role := range roles.Items {
			for _, rule := range role.Rules {
				rules = append(rules, models.Rule{
					APIGroups: rule.APIGroups,
					Resources: rule.Resources,
					Verbs:     rule.Verbs,
				})
			}
		}
		
		clusterRoles, err := s.clientset.RbacV1().ClusterRoles().List(ctx, metav1.ListOptions{})
		if err != nil {
			return nil, err
		}
		
		for _, clusterRole := range clusterRoles.Items {
			for _, rule := range clusterRole.Rules {
				rules = append(rules, models.Rule{
					APIGroups: rule.APIGroups,
					Resources: rule.Resources,
					Verbs:     rule.Verbs,
				})
			}
		}
	}
	
	return rules, nil
}

func (s *RBACService) generateMinimalRules(currentRules []models.Rule) []models.Rule {
	var minimal []models.Rule
	
	resourceUsage := make(map[string]map[string]bool)
	
	for _, rule := range currentRules {
		for _, apiGroup := range rule.APIGroups {
			if resourceUsage[apiGroup] == nil {
				resourceUsage[apiGroup] = make(map[string]bool)
			}
			for _, resource := range rule.Resources {
				resourceUsage[apiGroup][resource] = true
			}
		}
	}
	
	for apiGroup, resources := range resourceUsage {
		var resourceList []string
		for resource := range resources {
			resourceList = append(resourceList, resource)
		}
		
		minimal = append(minimal, models.Rule{
			APIGroups: []string{apiGroup},
			Resources: resourceList,
			Verbs:     []string{"get", "list", "watch"},
		})
	}
	
	return minimal
}

func (s *RBACService) calculateRiskScore(currentRules, recommended []models.Rule) int {
	score := 0
	
	for _, rule := range currentRules {
		for _, verb := range rule.Verbs {
			switch verb {
			case "create", "update", "patch", "delete":
				score += 10
			case "deletecollection":
				score += 20
			case "*":
				score += 50
			default:
				score += 1
			}
		}
		
		for _, resource := range rule.Resources {
			if resource == "*" {
				score += 30
			}
		}
	}
	
	return score
}