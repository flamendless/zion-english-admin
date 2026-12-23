package featureflags

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"strconv"
	"strings"
	"zion-english/internal/constants"
	"zion-english/internal/database"
	"zion-english/internal/database/queries"
)

func DefaultVisibleRoles() []constants.TeacherRole {
	return slices.Clone(constants.AllTeacherRoles())
}

func FormatVisibleRoles(roles []constants.TeacherRole) string {
	if len(roles) == 0 {
		return ""
	}
	parts := make([]string, len(roles))
	for i, role := range roles {
		parts[i] = string(role)
	}
	return strings.Join(parts, ",")
}

func ParseVisibleRoles(raw string) []constants.TeacherRole {
	if strings.TrimSpace(raw) == "" {
		return DefaultVisibleRoles()
	}
	valid := make(map[constants.TeacherRole]struct{}, len(constants.AllTeacherRoles()))
	for _, role := range constants.AllTeacherRoles() {
		valid[role] = struct{}{}
	}
	seen := make(map[constants.TeacherRole]struct{})
	roles := make([]constants.TeacherRole, 0)
	for _, part := range strings.Split(raw, ",") {
		role := constants.TeacherRole(strings.TrimSpace(part))
		if role == "" {
			continue
		}
		if _, ok := valid[role]; !ok {
			continue
		}
		if _, ok := seen[role]; ok {
			continue
		}
		seen[role] = struct{}{}
		roles = append(roles, role)
	}
	if len(roles) == 0 {
		return DefaultVisibleRoles()
	}
	return roles
}

func GetFlag(ctx context.Context, db database.Service, key constants.FeatureFlagKey) (enabled bool, visibleRoles []constants.TeacherRole, err error) {
	return GetFlagDefault(ctx, db, key, true)
}

func GetFlagDefault(ctx context.Context, db database.Service, key constants.FeatureFlagKey, defaultEnabled bool) (enabled bool, visibleRoles []constants.TeacherRole, err error) {
	row, err := db.GetQueries().GetFeatureFlag(ctx, string(key))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return defaultEnabled, DefaultVisibleRoles(), nil
		}
		return defaultEnabled, DefaultVisibleRoles(), err
	}
	return row.Enabled == 1, ParseVisibleRoles(row.VisibleRoles), nil
}

func IsEnabled(ctx context.Context, db database.Service, key constants.FeatureFlagKey) bool {
	enabled, _, err := GetFlag(ctx, db, key)
	if err != nil {
		return true
	}
	return enabled
}

func VisibleRoles(ctx context.Context, db database.Service, key constants.FeatureFlagKey) []constants.TeacherRole {
	_, roles, err := GetFlag(ctx, db, key)
	if err != nil {
		return DefaultVisibleRoles()
	}
	return roles
}

func IsVisibleToTeacherRoles(ctx context.Context, db database.Service, key constants.FeatureFlagKey, roles []constants.TeacherRole) bool {
	allowed := VisibleRoles(ctx, db, key)
	for _, role := range roles {
		if slices.Contains(allowed, role) {
			return true
		}
	}
	return false
}

func CanConnect(ctx context.Context, db database.Service, key constants.FeatureFlagKey, roles []constants.TeacherRole) bool {
	return IsEnabled(ctx, db, key) && IsVisibleToTeacherRoles(ctx, db, key, roles)
}

func SetFlag(ctx context.Context, db database.Service, key constants.FeatureFlagKey, enabled bool, visibleRoles []constants.TeacherRole) error {
	var enabledInt int64
	if enabled {
		enabledInt = 1
	}
	return db.GetQueries().UpsertFeatureFlag(ctx, queries.UpsertFeatureFlagParams{
		Key:          string(key),
		Enabled:      enabledInt,
		VisibleRoles: FormatVisibleRoles(visibleRoles),
	})
}

func SetEnabled(ctx context.Context, db database.Service, key constants.FeatureFlagKey, enabled bool) error {
	visibleRoles := VisibleRoles(ctx, db, key)
	return SetFlag(ctx, db, key, enabled, visibleRoles)
}

func GetIntValue(ctx context.Context, db database.Service, key constants.FeatureFlagKey, defaultValue int64) int64 {
	row, err := db.GetQueries().GetFeatureFlag(ctx, string(key))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return defaultValue
		}
		return defaultValue
	}
	if strings.TrimSpace(row.ValueText) == "" {
		return defaultValue
	}
	value, err := strconv.ParseInt(strings.TrimSpace(row.ValueText), 10, 64)
	if err != nil || value < 0 {
		return defaultValue
	}
	return value
}

func SetIntValue(ctx context.Context, db database.Service, key constants.FeatureFlagKey, value int64) error {
	return db.GetQueries().UpsertFeatureFlagValue(ctx, queries.UpsertFeatureFlagValueParams{
		Key:       string(key),
		ValueText: strconv.FormatInt(value, 10),
	})
}

func GetStringValue(ctx context.Context, db database.Service, key constants.FeatureFlagKey, defaultValue string) string {
	row, err := db.GetQueries().GetFeatureFlag(ctx, string(key))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return defaultValue
		}
		return defaultValue
	}
	value := strings.TrimSpace(row.ValueText)
	if value == "" {
		return defaultValue
	}
	return value
}

func SetStringValue(ctx context.Context, db database.Service, key constants.FeatureFlagKey, value string) error {
	return db.GetQueries().UpsertFeatureFlagValue(ctx, queries.UpsertFeatureFlagValueParams{
		Key:       string(key),
		ValueText: strings.TrimSpace(value),
	})
}

func ClassOverdueGracePeriodMinutes(ctx context.Context, db database.Service) int64 {
	value := GetIntValue(ctx, db, constants.FeatureFlagClassOverdueGracePeriod, constants.DefaultClassOverdueGracePeriodMinutes)
	if value > constants.MaxClassOverdueGracePeriodMinutes {
		return constants.MaxClassOverdueGracePeriodMinutes
	}
	return value
}

func PersistentOnboardingEnabled(ctx context.Context, db database.Service) bool {
	enabled, _, err := GetFlagDefault(ctx, db, constants.FeatureFlagPersistentOnboarding, false)
	return err == nil && enabled
}

func EnforceOnboardingEnabled(ctx context.Context, db database.Service) bool {
	enabled, _, err := GetFlagDefault(ctx, db, constants.FeatureFlagEnforceOnboarding, false)
	return err == nil && enabled
}

func SecurityQACollectionEnabled(ctx context.Context, db database.Service) bool {
	enabled, _, err := GetFlagDefault(ctx, db, constants.FeatureFlagSecurityQACollection, false)
	return err == nil && enabled
}

func SecurityQACampaign(ctx context.Context, db database.Service) string {
	if !SecurityQACollectionEnabled(ctx, db) {
		return ""
	}
	return GetStringValue(ctx, db, constants.FeatureFlagSecurityQACollection, "")
}

func BumpSecurityQACampaign(ctx context.Context, db database.Service, token string) error {
	return SetStringValue(ctx, db, constants.FeatureFlagSecurityQACollection, token)
}

func AdsDisplayEnabled(ctx context.Context, db database.Service) bool {
	enabled, _, err := GetFlagDefault(ctx, db, constants.FeatureFlagAdsDisplay, true)
	return err == nil && enabled
}

func IntroVideoCompressPreset(ctx context.Context, db database.Service) constants.IntroVideoCompressPreset {
	value := GetStringValue(ctx, db, constants.FeatureFlagIntroVideoCompressPreset, string(constants.DefaultIntroVideoCompressPreset()))
	if !constants.ValidIntroVideoCompressPreset(value) {
		return constants.DefaultIntroVideoCompressPreset()
	}
	return constants.IntroVideoCompressPreset(value)
}

func IntroVideoCompressSettings(ctx context.Context, db database.Service) constants.IntroVideoEncodeSettings {
	return constants.IntroVideoEncodeSettingsForPreset(IntroVideoCompressPreset(ctx, db))
}

func IntroVideoUploadAccess(ctx context.Context, db database.Service, roles []constants.TeacherRole) (visible bool, uploadAllowed bool) {
	enabled, allowedRoles, err := GetFlagDefault(ctx, db, constants.FeatureFlagIntroVideoUploads, false)
	if err != nil {
		return false, false
	}
	for _, role := range roles {
		if slices.Contains(allowedRoles, role) {
			visible = true
			break
		}
	}
	uploadAllowed = enabled && visible
	return visible, uploadAllowed
}
