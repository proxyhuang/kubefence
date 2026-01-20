package admission

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	admissionv1 "k8s.io/api/admission/v1"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/serializer"

	"github.com/kubefence/kubefence/internal/models"
	"github.com/kubefence/kubefence/internal/service"
)

type AdmissionServer struct {
	policyService *service.PolicyService
}

func NewAdmissionServer(policyService *service.PolicyService) *AdmissionServer {
	return &AdmissionServer{
		policyService: policyService,
	}
}

func (s *AdmissionServer) HandleAdmission(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, fmt.Sprintf("method %s not allowed", r.Method), http.StatusMethodNotAllowed)
		return
	}

	var body []byte
	if r.Body != nil {
		if data, err := io.ReadAll(r.Body); err == nil {
			body = data
		}
	}
	if len(body) == 0 {
		http.Error(w, "empty body", http.StatusBadRequest)
		return
	}

	contentType := r.Header.Get("Content-Type")
	if contentType != "application/json" {
		http.Error(w, "invalid Content-Type, expect `application/json`", http.StatusUnsupportedMediaType)
		return
	}

	var admissionResponse *admissionv1.AdmissionResponse
	ar := admissionv1.AdmissionReview{}
	deserializer := serializer.NewCodecFactory(runtime.NewScheme()).UniversalDeserializer()
	if _, _, err := deserializer.Decode(body, nil, &ar); err != nil {
		http.Error(w, fmt.Sprintf("Can't decode body: %v", err), http.StatusBadRequest)
		return
	}

	req := ar.Request
	if req == nil {
		http.Error(w, "empty request", http.StatusBadRequest)
		return
	}

	switch req.Kind.Kind {
	case "Pod":
		admissionResponse = s.handlePodAdmission(req)
	case "Deployment":
		admissionResponse = s.handleDeploymentAdmission(req)
	case "ServiceAccount":
		admissionResponse = s.handleServiceAccountAdmission(req)
	default:
		admissionResponse = &admissionv1.AdmissionResponse{
			Allowed: true,
		}
	}

	admissionReview := admissionv1.AdmissionReview{
		TypeMeta: metav1.TypeMeta{
			Kind:       "AdmissionReview",
			APIVersion: "admission.k8s.io/v1",
		},
		Response: admissionResponse,
	}

	resp, err := json.Marshal(admissionReview)
	if err != nil {
		http.Error(w, fmt.Sprintf("can't encode response: %v", err), http.StatusInternalServerError)
		return
	}

	if _, err := w.Write(resp); err != nil {
		http.Error(w, fmt.Sprintf("can't write response: %v", err), http.StatusInternalServerError)
	}
}

func (s *AdmissionServer) handlePodAdmission(req *admissionv1.AdmissionRequest) *admissionv1.AdmissionResponse {
	pod := &corev1.Pod{}
	if err := json.Unmarshal(req.Object.Raw, pod); err != nil {
		return &admissionv1.AdmissionResponse{
			Allowed: false,
			Result: &metav1.Status{
				Message: err.Error(),
			},
		}
	}

	subject := models.Subject{
		Kind:      "ServiceAccount",
		Name:      pod.Spec.ServiceAccountName,
		Namespace:  req.Namespace,
	}

	if subject.Name == "" {
		subject.Name = "default"
	}

	allowed, message := s.validatePermissions(subject, "pod", req.UserInfo.Username)
	
	return &admissionv1.AdmissionResponse{
		Allowed: allowed,
		UID:     req.UID,
		Result: &metav1.Status{
			Message: message,
		},
	}
}

func (s *AdmissionServer) handleDeploymentAdmission(req *admissionv1.AdmissionRequest) *admissionv1.AdmissionResponse {
	deployment := &appsv1.Deployment{}
	if err := json.Unmarshal(req.Object.Raw, deployment); err != nil {
		return &admissionv1.AdmissionResponse{
			Allowed: false,
			Result: &metav1.Status{
				Message: err.Error(),
			},
		}
	}

	subject := models.Subject{
		Kind:      "ServiceAccount",
		Name:      deployment.Spec.Template.Spec.ServiceAccountName,
		Namespace:  req.Namespace,
	}

	if subject.Name == "" {
		subject.Name = "default"
	}

	allowed, message := s.validatePermissions(subject, "deployment", req.UserInfo.Username)
	
	return &admissionv1.AdmissionResponse{
		Allowed: allowed,
		UID:     req.UID,
		Result: &metav1.Status{
			Message: message,
		},
	}
}

func (s *AdmissionServer) handleServiceAccountAdmission(req *admissionv1.AdmissionRequest) *admissionv1.AdmissionResponse {
	sa := &corev1.ServiceAccount{}
	if err := json.Unmarshal(req.Object.Raw, sa); err != nil {
		return &admissionv1.AdmissionResponse{
			Allowed: false,
			Result: &metav1.Status{
				Message: err.Error(),
			},
		}
	}

	subject := models.Subject{
		Kind:      "ServiceAccount",
		Name:      sa.Name,
		Namespace:  req.Namespace,
	}

	allowed, message := s.validatePermissions(subject, "serviceaccount", req.UserInfo.Username)
	
	return &admissionv1.AdmissionResponse{
		Allowed: allowed,
		UID:     req.UID,
		Result: &metav1.Status{
			Message: message,
		},
	}
}

func (s *AdmissionServer) validatePermissions(subject models.Subject, resource, username string) (bool, string) {
	policies, err := s.policyService.ListPolicies(context.Background())
	if err != nil {
		return false, fmt.Sprintf("Failed to retrieve policies: %v", err)
	}

	for _, policy := range policies {
		if s.matchesSubject(policy.Subject, subject) {
			if !s.resourceAllowed(policy.Rules, resource) {
				return false, fmt.Sprintf("Access to %s denied by policy %s", resource, policy.Name)
			}
		}
	}

	return true, "Access allowed"
}

func (s *AdmissionServer) matchesSubject(policySubject, requestSubject models.Subject) bool {
	if policySubject.Kind != requestSubject.Kind {
		return false
	}
	if policySubject.Name != requestSubject.Name {
		return false
	}
	if policySubject.Namespace != "" && policySubject.Namespace != requestSubject.Namespace {
		return false
	}
	return true
}

func (s *AdmissionServer) resourceAllowed(rules []models.Rule, resource string) bool {
	for _, rule := range rules {
		for _, res := range rule.Resources {
			if res == resource || res == "*" {
				for _, verb := range rule.Verbs {
					if verb == "create" || verb == "*" {
						return true
					}
				}
			}
		}
	}
	return false
}