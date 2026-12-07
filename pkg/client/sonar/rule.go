package sonar

import (
	"context"
	"fmt"
	"strconv"
	"strings"
)

const (
	// rulesSearchPageSize is the maximum page size accepted by /rules/search.
	rulesSearchPageSize = 500
)

// Inheritance describes how a rule is activated in a quality profile relative to its parent profile.
type Inheritance string

const (
	// InheritanceNone marks a rule activated directly in the profile.
	InheritanceNone Inheritance = "NONE"
	// InheritanceInherited marks a rule inherited from the parent profile.
	InheritanceInherited Inheritance = "INHERITED"
	// InheritanceOverrides marks an inherited rule overridden in the profile.
	InheritanceOverrides Inheritance = "OVERRIDES"
)

// Rule is a rule activation request: the rule key with the severity and params to activate it with.
// Params is in the activate_rule format: "key1=v1;key2=v2", see ParseRuleParams.
type Rule struct {
	Rule     string
	Severity string
	Params   string
}

// ActiveRule is a rule activated in a quality profile.
type ActiveRule struct {
	Key      string
	Severity string
	Params   map[string]string
	Inherit  Inheritance
}

type rulesSearchRule struct {
	Key string `json:"key"`
}

type rulesSearchActive struct {
	QProfile string      `json:"qProfile"`
	Inherit  Inheritance `json:"inherit"`
	Severity string      `json:"severity"`
	Params   []struct {
		Key   string `json:"key"`
		Value string `json:"value"`
	} `json:"params"`
}

type rulesSearchResponse struct {
	Rules   []rulesSearchRule              `json:"rules"`
	Actives map[string][]rulesSearchActive `json:"actives"`
	Total   int                            `json:"total"`
	Paging  struct {
		Total int `json:"total"`
	} `json:"paging"`
}

// total returns the total number of rules from the response, or 0 if the response has none.
func (r rulesSearchResponse) total() int {
	if r.Paging.Total > 0 {
		return r.Paging.Total
	}

	return r.Total
}

// GetQualityProfileActiveRules returns the active rules of the quality profile with the given key.
// Severity, Params and Inherit of the returned rules describe the activation in this profile.
func (sc *Client) GetQualityProfileActiveRules(ctx context.Context, profileKey string) ([]ActiveRule, error) {
	var rules []ActiveRule

	for page := 1; ; page++ {
		rulesResp := rulesSearchResponse{}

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
			// A rule activated directly in the profile can come without the inherit field.
			rule := ActiveRule{Key: r.Key, Inherit: InheritanceNone}

			if active, ok := findActiveRule(rulesResp.Actives[r.Key], profileKey); ok {
				rule.Severity = active.Severity

				if active.Inherit != "" {
					rule.Inherit = active.Inherit
				}

				rule.Params = activeRuleParams(active)
			}

			rules = append(rules, rule)
		}

		// Without a total in the response, keep paging until an empty page.
		if len(rulesResp.Rules) == 0 || (rulesResp.total() > 0 && len(rules) >= rulesResp.total()) {
			return rules, nil
		}
	}
}

func findActiveRule(actives []rulesSearchActive, profileKey string) (rulesSearchActive, bool) {
	for _, a := range actives {
		if a.QProfile == profileKey {
			return a, true
		}
	}

	return rulesSearchActive{}, false
}

func activeRuleParams(a rulesSearchActive) map[string]string {
	params := make(map[string]string, len(a.Params))
	for _, p := range a.Params {
		params[p.Key] = p.Value
	}

	return params
}

// ParseRuleParams parses params in the activate_rule format "key1=v1;key2=v2" into a map.
// Each value has one pair of surrounding double quotes removed. A ';' inside a
// double-quoted value does not split the pair; only the first '=' separates key from value.
// Escaped quotes are not supported.
func ParseRuleParams(params string) map[string]string {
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
