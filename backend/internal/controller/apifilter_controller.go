package controller

import (
	"context"

	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log"

	kubefencev1alpha1 "github.com/kubefence/kubefence/internal/models/v1alpha1"
)

// APIFilterReconciler reconciles a APIFilter object
type APIFilterReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=kubefence.io,resources=apifilters,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=kubefence.io,resources=apifilters/status,verbs=get;update;patch

func (r *APIFilterReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := log.FromContext(ctx)

	var apiFilter kubefencev1alpha1.APIFilter
	if err := r.Get(ctx, req.NamespacedName, &apiFilter); err != nil {
		log.Error(err, "unable to fetch APIFilter")
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	log.Info("Reconciling APIFilter", "name", apiFilter.Name, "namespace", apiFilter.Namespace)

	return ctrl.Result{}, nil
}

func (r *APIFilterReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&kubefencev1alpha1.APIFilter{}).
		Complete(r)
}