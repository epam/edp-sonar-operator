package sonar

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

const (
	// rulesSearchPageSize is the maximum page size accepted by /rules/search.
	rulesSearchPageSize = 500

	// InheritNone marks a rule activated directly in the profile.
	InheritNone = "NONE"
	// InheritInherited marks a rule inherited from the parent profile.
	InheritInherited = "INHERITED"
	// InheritOverrides marks an inherited rule overridden in the profile.
	InheritOverrides = "OVERRIDES"
)

type Rule struct {
	//
	Key      string `json:"key"`
	Rule     string `json:"rule"`
	Severity string `json:"severity"`
	Params   string `json:"-"`
	// Inherit is the inheritance of the active rule: NONE, INHERITED or OVERRIDES.
	Inherit string `json:"-"`
}

type activeRule struct {
	QProfile string `json:"qProfile"`
	Inherit  string `json:"inherit"`
	Severity string `json:"severity"`
	Params   []struct {
		Key   string `json:"key"`
		Value string `json:"value"`
	} `json:"params"`
}

// GetQualityProfileActiveRules returns the active rules of the quality profile with the given key.
// Severity, Params and Inherit of the returned rules describe the activation in this profile.
func (sc *Client) GetQualityProfileActiveRules(ctx context.Context, profileKey string) ([]Rule, error) {
	var rules []Rule

	for page := 1; ; page++ {
		rulesResp := struct {
			Rules   []Rule                  `json:"rules"`
			Actives map[string][]activeRule `json:"actives"`
			Total   int                     `json:"total"`
		}{}

		resp, err := sc.startRequest(ctx).
			SetQueryParams(map[string]string{
				"activation": "true",
				"qprofile":   profileKey,
				"f":          "actives",
				"ps":         strconv.Itoa(rulesSearchPageSize),
				"p":          strconv.Itoa(page),
			}).
			SetResult(&rulesResp).
			Get("/rules/search")

		if err = sc.checkError(resp, err); err != nil {
			return nil, fmt.Errorf("failed to get quality profile active rules: %w", err)
		}

		for _, r := range rulesResp.Rules {
			if active, ok := findActiveRule(rulesResp.Actives[r.Key], profileKey); ok {
				r.Severity = active.Severity
				r.Inherit = active.Inherit
				r.Params = formatActiveRuleParams(active)
			}

			rules = append(rules, r)
		}

		if len(rulesResp.Rules) == 0 || len(rules) >= rulesResp.Total {
			return rules, nil
		}
	}
}

func findActiveRule(actives []activeRule, profileKey string) (activeRule, bool) {
	for _, a := range actives {
		if a.QProfile == profileKey {
			return a, true
		}
	}

	if len(actives) > 0 {
		return actives[0], true
	}

	return activeRule{}, false
}

func formatActiveRuleParams(a activeRule) string {
	params := make([]string, 0, len(a.Params))
	for _, p := range a.Params {
		params = append(params, p.Key+"="+p.Value)
	}

	sort.Strings(params)

	return strings.Join(params, ";")
}
