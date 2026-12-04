package chain

import (
	"context"
	"fmt"

	ctrl "sigs.k8s.io/controller-runtime"

	sonarApi "github.com/epam/edp-sonar-operator/api/v1alpha1"
)

// SyncQualityProfileParent is a handler for syncing the parent of the quality profile.
type SyncQualityProfileParent struct {
	sonarApiClient sonarApiClient
}

// NewSyncQualityProfileParent returns an instance of SyncQualityProfileParent handler.
func NewSyncQualityProfileParent(sonarApiClient sonarApiClient) *SyncQualityProfileParent {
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

	// parentName can be empty in the search response while parentKey is set.
	if sonarProfile.ParentKey != "" {
		parent, err := h.sonarApiClient.GetQualityProfile(ctx, profile.Spec.Parent, profile.Spec.Language)
		if err != nil {
			return fmt.Errorf("failed to get parent quality profile: %w", err)
		}

		if parent.Key == sonarProfile.ParentKey {
			return nil
		}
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
