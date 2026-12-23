package cmd

import (
	"context"
	"net/http"

	"zion-english/frontend"
	"zion-english/internal/auth"
	"zion-english/internal/featureflags"
	"zion-english/internal/onboarding"
)

func loadTeacherOnboardingChecklist(ctx context.Context, teacherID int64) ([]onboarding.Item, error) {
	input, err := onboarding.LoadInput(ctx, dbRO, teacherID, onboardingConnector)
	if err != nil {
		return nil, err
	}
	return onboarding.Build(input), nil
}

func handlePersistentOnboardingPartial(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}

	ctx := r.Context()
	if auth.GetRole(ctx) != auth.RoleTeacher {
		return
	}
	if !featureflags.PersistentOnboardingEnabled(ctx, dbRO) {
		return
	}

	user := auth.GetUser(ctx)
	checklist, err := loadTeacherOnboardingChecklist(ctx, user.ID)
	if err != nil || onboarding.IsComplete(checklist) || len(onboarding.IncompleteItems(checklist)) == 0 {
		return
	}

	panel := frontend.BuildOnboardingPersistentPanel(checklist)
	if err := frontend.PersistentPanel(panel).Render(ctx, w); err != nil {
		HttpError(w, err.Error(), http.StatusInternalServerError)
	}
}
