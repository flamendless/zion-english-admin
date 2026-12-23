package onboardingenforce

import (
	"context"

	"zion-english/internal/database"
	"zion-english/internal/featureflags"
	"zion-english/internal/onboarding"
)

func PendingForTeacher(ctx context.Context, db database.Service, teacherID int64, conn onboarding.Connector) (bool, []onboarding.Item, error) {
	if !featureflags.EnforceOnboardingEnabled(ctx, db) {
		return false, nil, nil
	}
	input, err := onboarding.LoadInput(ctx, db, teacherID, conn)
	if err != nil {
		return false, nil, err
	}
	incomplete := onboarding.EnforceIncompleteItems(input)
	if len(incomplete) == 0 {
		return false, nil, nil
	}
	return true, incomplete, nil
}
