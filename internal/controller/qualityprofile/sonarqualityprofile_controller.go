package qualityprofile

import (
	"context"
	"fmt"
	"time"

	"github.com/epam/edp-sonar-operator/internal/controller/qualityprofile/chain"

	k8sErrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/builder"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	"sigs.k8s.io/controller-runtime/pkg/predicate"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	"github.com/epam/edp-sonar-operator/api/common"
	sonarApi "github.com/epam/edp-sonar-operator/api/v1alpha1"
	sonarclient "github.com/epam/edp-sonar-operator/pkg/client/sonar"
)

const (
	sonarOperatorFinalizer = "edp.epam.com/finalizer"
	errorRequeueTime       = time.Second * 30
)

type apiClientProvider interface {
	GetSonarApiClientFromSonarRef(ctx context.Context, namespace string, sonarRef common.HasSonarRef) (*sonarclient.Client, error)
}

// SonarQualityProfileReconciler reconciles a SonarQualityProfile object
type SonarQualityProfileReconciler struct {
	client            client.Client
	scheme            *runtime.Scheme
	apiClientProvider apiClientProvider
}

func NewSonarQualityProfileReconciler(
	k8sClient client.Client,
	scheme *runtime.Scheme,
	apiClientProvider apiClientProvider,
) *SonarQualityProfileReconciler {
	return &SonarQualityProfileReconciler{client: k8sClient, scheme: scheme, apiClientProvider: apiClientProvider}
}

// +kubebuilder:rbac:groups=edp.epam.com,namespace=placeholder,resources=sonarqualityprofiles,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=edp.epam.com,namespace=placeholder,resources=sonarqualityprofiles/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=edp.epam.com,namespace=placeholder,resources=sonarqualityprofiles/finalizers,verbs=update
// +kubebuilder:rbac:groups="",namespace=placeholder,resources=secrets,verbs=get;list;watch

// Reconcile is part of the main kubernetes reconciliation loop which aims to
// move the current state of the cluster closer to the desired state.
func (r *SonarQualityProfileReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := ctrl.LoggerFrom(ctx)
	log.Info("Reconciling SonarQualityProfile")

	profile := &sonarApi.SonarQualityProfile{}

	err := r.client.Get(ctx, req.NamespacedName, profile)
	if err != nil {
		if k8sErrors.IsNotFound(err) {
			return ctrl.Result{}, nil
		}

		return ctrl.Result{}, err
	}

	sonarApiClient, err := r.apiClientProvider.GetSonarApiClientFromSonarRef(ctx, req.Namespace, profile)
	if err != nil {
		log.Error(err, "An error has occurred while getting sonar api client")

		return ctrl.Result{
			RequeueAfter: errorRequeueTime,
		}, nil
	}

	if profile.GetDeletionTimestamp() != nil {
		if controllerutil.ContainsFinalizer(profile, sonarOperatorFinalizer) {
			if err = chain.NewRemoveQualityProfile(sonarApiClient).ServeRequest(ctx, profile); err != nil {
				log.Error(err, "An error has occurred while deleting QualityProfile")

				return ctrl.Result{
					RequeueAfter: errorRequeueTime,
				}, nil
			}

			controllerutil.RemoveFinalizer(profile, sonarOperatorFinalizer)

			if err = r.client.Update(ctx, profile); err != nil {
				return ctrl.Result{}, err
			}
		}

		return ctrl.Result{}, nil
	}

	if controllerutil.AddFinalizer(profile, sonarOperatorFinalizer) {
		err = r.client.Update(ctx, profile)
		if err != nil {
			return ctrl.Result{}, err
		}
	}

	oldStatus := profile.Status

	if err = chain.MakeChain(sonarApiClient).ServeRequest(ctx, profile); err != nil {
		log.Error(err, "An error has occurred while handling SonarQualityProfile")

		profile.Status.Value = "error"
		profile.Status.Error = err.Error()

		if err = r.updateSonarQualityProfileStatus(ctx, profile, oldStatus); err != nil {
			return ctrl.Result{}, err
		}

		return ctrl.Result{
			RequeueAfter: errorRequeueTime,
		}, nil
	}

	profile.Status.Value = common.StatusCreated
	profile.Status.Error = ""

	if err = r.updateSonarQualityProfileStatus(ctx, profile, oldStatus); err != nil {
		return ctrl.Result{}, err
	}

	return ctrl.Result{}, nil
}

// SetupWithManager sets up the controller with the Manager.
func (r *SonarQualityProfileReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&sonarApi.SonarQualityProfile{}).
		// SonarQube deletes all child profiles together with their parent. Re-reconcile the children
		// of a deleted profile so they are recreated or report the missing parent in their status.
		Watches(
			&sonarApi.SonarQualityProfile{},
			handler.EnqueueRequestsFromMapFunc(r.mapToChildProfiles),
			builder.WithPredicates(predicate.Funcs{
				CreateFunc:  func(event.CreateEvent) bool { return false },
				UpdateFunc:  func(event.UpdateEvent) bool { return false },
				GenericFunc: func(event.GenericEvent) bool { return false },
			}),
		).
		Complete(r)
}

// mapToChildProfiles returns reconcile requests for all descendants of the given profile: the profiles
// in the same namespace with the same Sonar instance and language whose spec.parent chain leads to it.
// SonarQube deletes the whole subtree with the profile, and a deleted intermediate profile is recreated
// by its own reconcile, so only the root of the subtree produces a delete event.
func (r *SonarQualityProfileReconciler) mapToChildProfiles(ctx context.Context, obj client.Object) []reconcile.Request {
	parent, ok := obj.(*sonarApi.SonarQualityProfile)
	if !ok {
		return nil
	}

	profiles := &sonarApi.SonarQualityProfileList{}
	if err := r.client.List(ctx, profiles, client.InNamespace(parent.Namespace)); err != nil {
		ctrl.LoggerFrom(ctx).Error(err, "Failed to list SonarQualityProfiles to find children", "parent", parent.Name)

		return nil
	}

	var (
		requests []reconcile.Request
		// visited holds profile names, so parent cycles can't loop forever.
		visited = map[string]struct{}{parent.Spec.Name: {}}
		queue   = []string{parent.Spec.Name}
	)

	for len(queue) > 0 {
		name := queue[0]
		queue = queue[1:]

		for i := range profiles.Items {
			child := &profiles.Items[i]

			if child.Name == parent.Name ||
				child.Spec.Parent != name ||
				child.Spec.Language != parent.Spec.Language ||
				child.Spec.SonarRef.Name != parent.Spec.SonarRef.Name {
				continue
			}

			requests = append(requests, reconcile.Request{NamespacedName: client.ObjectKeyFromObject(child)})

			if _, seen := visited[child.Spec.Name]; !seen {
				visited[child.Spec.Name] = struct{}{}

				queue = append(queue, child.Spec.Name)
			}
		}
	}

	return requests
}

func (r *SonarQualityProfileReconciler) updateSonarQualityProfileStatus(
	ctx context.Context,
	profile *sonarApi.SonarQualityProfile,
	oldStatus sonarApi.SonarQualityProfileStatus,
) error {
	if profile.Status == oldStatus {
		return nil
	}

	if err := r.client.Status().Update(ctx, profile); err != nil {
		return fmt.Errorf("failed to update SonarQualityProfile status: %w", err)
	}

	return nil
}
