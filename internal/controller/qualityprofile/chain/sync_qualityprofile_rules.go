package chain

import (
	"context"
	"fmt"

	ctrl "sigs.k8s.io/controller-runtime"

	sonarApi "github.com/epam/edp-sonar-operator/api/v1alpha1"
	"github.com/epam/edp-sonar-operator/pkg/client/sonar"
)

// SyncQualityProfileRules is a handler for syncing quality profile rules.
type SyncQualityProfileRules struct {
	sonarApiClient sonarApiClient
}

// NewSyncQualityProfileRules returns an instance of SyncQualityProfileRules handler.
func NewSyncQualityProfileRules(sonarApiClient sonarApiClient) *SyncQualityProfileRules {
	return &SyncQualityProfileRules{sonarApiClient: sonarApiClient}
}

// ServeRequest implements the logic of syncing quality profile rules.
// Rules absent from the spec are handled by their inheritance:
//   - inherited from the parent profile: kept;
//   - overridden from the parent profile: reset to the parent values;
//   - activated in the profile itself: deactivated.
func (h SyncQualityProfileRules) ServeRequest(ctx context.Context, profile *sonarApi.SonarQualityProfile) error {
	log := ctrl.LoggerFrom(ctx).WithValues("name", profile.Spec.Name)
	log.Info("Start syncing quality profile rules")

	sonarProfile, err := h.sonarApiClient.GetQualityProfile(ctx, profile.Spec.Name, profile.Spec.Language)
	if err != nil {
		return fmt.Errorf("failed to get quality profile: %w", err)
	}

	activeRules, err := h.sonarApiClient.GetQualityProfileActiveRules(ctx, sonarProfile.Key)
	if err != nil {
		return fmt.Errorf("failed to get quality profile active rules: %w", err)
	}

	existingRulesMap := rulesToMap(activeRules)

	for ruleKey, rule := range profile.Spec.Rules {
		existing, ok := existingRulesMap[ruleKey]
		if ok {
			delete(existingRulesMap, ruleKey)

			if !ruleDrifted(existing, rule) {
				continue
			}

			log.Info("Updating quality profile rule", "rule", ruleKey)
		} else {
			log.Info("Activating quality profile rule", "rule", ruleKey)
		}

		severity := rule.Severity
		if severity == "" {
			severity = existing.Severity
		}

		if err = h.sonarApiClient.ActivateQualityProfileRule(
			ctx,
			sonarProfile.Key,
			sonar.Rule{
				Rule:     ruleKey,
				Severity: severity,
				Params:   rule.Params,
			},
		); err != nil {
			return fmt.Errorf("failed to activate quality profile rule: %w", err)
		}
	}

	for ruleKey, rule := range existingRulesMap {
		switch rule.Inherit {
		case sonar.InheritanceInherited:
			continue
		case sonar.InheritanceOverrides:
			log.Info("Resetting quality profile rule to the parent", "rule", ruleKey)

			if err = h.sonarApiClient.ResetQualityProfileRule(ctx, sonarProfile.Key, ruleKey); err != nil {
				return fmt.Errorf("failed to reset quality profile rule: %w", err)
			}
		default:
			log.Info("Deactivating quality profile rule", "rule", ruleKey)

			if err = h.sonarApiClient.DeactivateQualityProfileRule(ctx, sonarProfile.Key, ruleKey); err != nil {
				return fmt.Errorf("failed to deactivate quality profile rule: %w", err)
			}
		}
	}

	log.Info("Quality profile rules have been synced")

	return nil
}

func rulesToMap(rules []sonar.ActiveRule) map[string]sonar.ActiveRule {
	res := make(map[string]sonar.ActiveRule, len(rules))
	for _, r := range rules {
		res[r.Key] = r
	}

	return res
}

// ruleDrifted reports whether the active rule differs from the spec rule.
// Empty spec severity and empty spec params are not drift.
func ruleDrifted(active sonar.ActiveRule, spec sonarApi.Rule) bool {
	if spec.Severity != "" && active.Severity != spec.Severity {
		return true
	}

	for k, v := range sonar.ParseRuleParams(spec.Params) {
		if got, ok := active.Params[k]; !ok || got != v {
			return true
		}
	}

	return false
}
