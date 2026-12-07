package sonar

import (
	"context"
	"fmt"
	"net/http"
)

type QualityProfile struct {
	Key       string `json:"key"`
	Name      string `json:"name"`
	Language  string `json:"language"`
	IsDefault bool   `json:"isDefault"`
	// ParentKey is the key of the parent profile. Empty if the profile has no parent.
	ParentKey string `json:"parentKey"`
	// ParentName is the name of the parent profile. Empty if the profile has no parent.
	ParentName string `json:"parentName"`
}

// CreateQualityProfile creates a new quality profile.
func (sc *Client) CreateQualityProfile(ctx context.Context, name, language string) (*QualityProfile, error) {
	profile := struct {
		Profile QualityProfile `json:"profile"`
	}{}

	resp, err := sc.startRequest(ctx).
		SetFormData(map[string]string{
			nameField:     name,
			languageField: language,
		}).
		SetResult(&profile).
		Post("/qualityprofiles/create")

	if err = sc.checkError(resp, err); err != nil {
		return nil, fmt.Errorf("failed to create quality profile: %w", err)
	}

	return &profile.Profile, nil
}

// GetQualityProfile returns the quality profile with the given name and language.
//
// The search is by language only and the name is matched here: SonarQube 26.5 returns parentKey
// but no parentName when /qualityprofiles/search is filtered by the qualityProfile parameter.
func (sc *Client) GetQualityProfile(ctx context.Context, name, language string) (*QualityProfile, error) {
	profiles := struct {
		Profiles []QualityProfile `json:"profiles"`
	}{}

	resp, err := sc.startRequest(ctx).
		SetQueryParam(languageField, language).
		SetResult(&profiles).
		Get("/qualityprofiles/search")

	if err = sc.checkError(resp, err); err != nil {
		return nil, fmt.Errorf("failed to get quality profile: %w", err)
	}

	for _, profile := range profiles.Profiles {
		if profile.Name == name && profile.Language == language {
			return &profile, nil
		}
	}

	return nil, NewHTTPError(http.StatusNotFound, fmt.Sprintf("quality profile %s not found", name))
}

// DeleteQualityProfile deletes the quality profile with the given name and language.
func (sc *Client) DeleteQualityProfile(ctx context.Context, name, language string) error {
	resp, err := sc.startRequest(ctx).
		SetFormData(map[string]string{
			qualityProfileField: name,
			languageField:       language,
		}).
		Post("/qualityprofiles/delete")

	if err = sc.checkError(resp, err); err != nil {
		return fmt.Errorf("failed to delete quality profile: %w", err)
	}

	return nil
}

// SetAsDefaultQualityProfile sets the quality profile with the given name and language as default.
func (sc *Client) SetAsDefaultQualityProfile(ctx context.Context, name, language string) error {
	resp, err := sc.startRequest(ctx).
		SetFormData(map[string]string{
			qualityProfileField: name,
			languageField:       language,
		}).
		Post("/qualityprofiles/set_default")

	if err = sc.checkError(resp, err); err != nil {
		return fmt.Errorf("failed to set default quality profile: %w", err)
	}

	return nil
}

// ChangeQualityProfileParent sets the parent of the quality profile. The call is idempotent.
func (sc *Client) ChangeQualityProfileParent(ctx context.Context, name, language, parentName string) error {
	resp, err := sc.startRequest(ctx).
		SetFormData(map[string]string{
			qualityProfileField:    name,
			languageField:          language,
			"parentQualityProfile": parentName,
		}).
		Post("/qualityprofiles/change_parent")

	if err = sc.checkError(resp, err); err != nil {
		return fmt.Errorf("failed to change quality profile parent: %w", err)
	}

	return nil
}

// ActivateQualityProfileRule activates the rule in the quality profile.
func (sc *Client) ActivateQualityProfileRule(ctx context.Context, profileKey string, rule Rule) error {
	form := map[string]string{
		keyField:  profileKey,
		ruleField: rule.Rule,
	}

	// Empty severity and params are omitted so SonarQube applies the rule defaults.
	if rule.Severity != "" {
		form["severity"] = rule.Severity
	}

	if rule.Params != "" {
		form["params"] = rule.Params
	}

	resp, err := sc.startRequest(ctx).
		SetFormData(form).
		Post("/qualityprofiles/activate_rule")

	if err = sc.checkError(resp, err); err != nil {
		return fmt.Errorf("failed to activate rule %s: %w", rule.Rule, err)
	}

	return nil
}

// ResetQualityProfileRule resets the rule overridden in the quality profile to the values of the parent profile.
func (sc *Client) ResetQualityProfileRule(ctx context.Context, profileKey, ruleKey string) error {
	resp, err := sc.startRequest(ctx).
		SetFormData(map[string]string{
			keyField:  profileKey,
			ruleField: ruleKey,
			"reset":   "true",
		}).
		Post("/qualityprofiles/activate_rule")

	if err = sc.checkError(resp, err); err != nil {
		return fmt.Errorf("failed to reset rule %s: %w", ruleKey, err)
	}

	return nil
}

// DeactivateQualityProfileRule deactivates the rule in the quality profile.
func (sc *Client) DeactivateQualityProfileRule(ctx context.Context, profileKey, ruleKey string) error {
	resp, err := sc.startRequest(ctx).
		SetFormData(map[string]string{
			keyField:  profileKey,
			ruleField: ruleKey,
		}).
		Post("/qualityprofiles/deactivate_rule")

	if err = sc.checkError(resp, err); err != nil {
		return fmt.Errorf("failed to deactivate rule %s: %w", ruleKey, err)
	}

	return nil
}
