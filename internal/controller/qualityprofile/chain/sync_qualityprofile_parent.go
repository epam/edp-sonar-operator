package chain

import (
	"context"
	"fmt"

	ctrl "sigs.k8s.io/controller-runtime"

	sonarApi "github.com/epam/edp-sonar-operator/api/v1alpha1"
	"github.com/epam/edp-sonar-operator/pkg/client/sonar"
)

// SyncQualityProfileParent is a handler for syncing the parent of the quality profile.
type SyncQualityProfileParent struct {
	sonarApiClient sonar.QualityProfileClient
}

// NewSyncQualityProfileParent returns an instance of SyncQualityProfileParent handler.
func NewSyncQualityProfileParent(sonarApiClient sonar.QualityProfileClient) *SyncQualityProfileParent {
	return &SyncQualityProfileParent{sonarApiClient: sonarApiClient}
}

// ServeRequest sets the parent of the quality profile if Spec.Parent is set.
// An empty Spec.Parent leaves the existing parent unchanged.
func (h SyncQualityProfileParent) ServeRequest(ctx context.Context, profile *sonarApi.SonarQualityProfile) error {
	if profile.Spec.Parent == "" {
		return nil
	}

	log := ctrl.LoggerFrom(ctx).WithValues("name", profile.Spec.Name, "parent", profile.Spec.Parent)

	sonarProfile, err := h.sonarApiClient.GetQualityProfile(ctx, profile.Spec.Name, profile.Spec.Language)
	if err != nil {
		return fmt.Errorf("failed to get quality profile: %w", err)
	}

	if sonarProfile.ParentName == profile.Spec.Parent {
		return nil
	}

	// SonarQube deletes child profiles with their parent, so the parent can be gone. Fail with a clear status.
	if _, err = h.sonarApiClient.GetQualityProfile(ctx, profile.Spec.Parent, profile.Spec.Language); err != nil {
		if sonar.IsErrNotFound(err) {
			return fmt.Errorf("parent quality profile %q not found", profile.Spec.Parent)
		}

		return fmt.Errorf("failed to get parent quality profile: %w", err)
	}

	log.Info("Changing quality profile parent")

	if err = h.sonarApiClient.ChangeQualityProfileParent(
		ctx,
		profile.Spec.Name,
		profile.Spec.Language,
		profile.Spec.Parent,
	); err != nil {
		return fmt.Errorf("failed to change quality profile parent: %w", err)
	}

	log.Info("Quality profile parent has been changed")

	return nil
}
