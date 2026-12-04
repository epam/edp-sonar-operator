package chain

import (
	"context"
	"fmt"
	"strings"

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
// Rules absent from the spec are deactivated only if they are not inherited from the parent profile.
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
			return fmt.Errorf("failed to acticate rule: %w", err)
		}
	}

	for ruleKey, rule := range existingRulesMap {
		if rule.Inherit == sonar.InheritInherited || rule.Inherit == sonar.InheritOverrides {
			continue
		}

		log.Info("Deactivating quality profile rule", "rule", ruleKey)

		if err = h.sonarApiClient.DeactivateQualityProfileRule(ctx, sonarProfile.Key, ruleKey); err != nil {
			return fmt.Errorf("failed to deactivate quality profile rule: %w", err)
		}
	}

	log.Info("Quality profile rules have been synced")

	return nil
}

func rulesToMap(rules []sonar.Rule) map[string]sonar.Rule {
	res := make(map[string]sonar.Rule, len(rules))
	for _, r := range rules {
		res[r.Key] = r
	}

	return res
}

// ruleDrifted reports whether the active rule differs from the spec rule.
// Empty spec severity and empty spec params are not drift.
func ruleDrifted(active sonar.Rule, spec sonarApi.Rule) bool {
	if spec.Severity != "" && !strings.EqualFold(active.Severity, spec.Severity) {
		return true
	}

	if spec.Params == "" {
		return false
	}

	activeParams := parseRuleParams(active.Params)
	for k, v := range parseRuleParams(spec.Params) {
		if got, ok := activeParams[k]; !ok || got != v {
			return true
		}
	}

	return false
}

// parseRuleParams parses "key1=v1;key2=v2" into a map.
// Each value has one pair of surrounding double quotes removed. A ';' inside a
// double-quoted value does not split the pair; only the first '=' separates key from value.
// Escaped quotes are not supported.
func parseRuleParams(params string) map[string]string {
	res := make(map[string]string)

	for _, p := range splitParams(params) {
		if p == "" {
			continue
		}

		k, v, _ := strings.Cut(p, "=")
		res[strings.TrimSpace(k)] = unquote(v)
	}

	return res
}

// splitParams splits on ';' outside double quotes.
func splitParams(params string) []string {
	var (
		parts    []string
		inQuotes bool
		start    int
	)

	for i := 0; i < len(params); i++ {
		switch params[i] {
		case '"':
			inQuotes = !inQuotes
		case ';':
			if !inQuotes {
				parts = append(parts, params[start:i])
				start = i + 1
			}
		}
	}

	return append(parts, params[start:])
}

// unquote removes one pair of matching surrounding double quotes.
func unquote(v string) string {
	if len(v) >= 2 && v[0] == '"' && v[len(v)-1] == '"' {
		return v[1 : len(v)-1]
	}

	return v
}
