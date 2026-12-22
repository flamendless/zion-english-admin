package cmd

import (
	"net/http"
	"zion-english/internal/auth"
	"zion-english/internal/securityqa"
)

func handleSecurityQASubmit(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodPost) {
		return
	}

	ctx := r.Context()
	user := auth.GetUser(ctx)
	if user.Role != auth.RoleTeacher || user.ID <= 0 {
		HttpError(w, MsgAccessDenied, http.StatusForbidden)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form submission", http.StatusBadRequest)
		return
	}

	question := r.FormValue("securityQuestion")
	answer := r.FormValue("securityAnswer")
	confirm := r.FormValue("confirmSecurityAnswer")
	campaign := securityqa.CampaignTokenForPersist(ctx, dbRW)

	if err := securityqa.Persist(ctx, dbRW, user.ID, question, answer, confirm, campaign); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	insertAuditLogAs(ctx, user, "security-qa", "set security question and answer")
	setHXRedirect(w, "/dashboard")
}