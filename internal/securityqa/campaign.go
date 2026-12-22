package securityqa

import (
	"context"
	"database/sql"
	"errors"
	"zion-english/internal/constants"
	"zion-english/internal/database"
	"zion-english/internal/featureflags"
)

func CollectionEnabled(ctx context.Context, db database.Service) bool {
	enabled, _, err := featureflags.GetFlagDefault(ctx, db, constants.FeatureFlagSecurityQACollection, false)
	return err == nil && enabled
}

func ActiveCampaign(ctx context.Context, db database.Service) string {
	if !CollectionEnabled(ctx, db) {
		return ""
	}
	return featureflags.GetStringValue(ctx, db, constants.FeatureFlagSecurityQACollection, "")
}

func CampaignTokenForPersist(ctx context.Context, db database.Service) string {
	return ActiveCampaign(ctx, db)
}

func PendingForTeacher(ctx context.Context, db database.Service, teacherID int64) (bool, error) {
	campaign := ActiveCampaign(ctx, db)
	if campaign == "" {
		return false, nil
	}
	row, err := db.GetQueries().GetTeacherSecurityQAByID(ctx, teacherID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		return false, err
	}
	if row.SecurityQaCampaign == campaign && Configured(row.SecurityQuestion, row.SecurityAnswerHash) {
		return false, nil
	}
	return true, nil
}