package cmd

import (
	"fmt"
	"net/http"
	"time"

	"zion-english/internal/auth"
	"zion-english/internal/logs"
	"zion-english/internal/notifications"
	"zion-english/internal/securityqa"
	"zion-english/internal/utils"

	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

func handleProfileSecurityQA(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodPost) {
		return
	}

	ctx := r.Context()
	user := auth.GetUser(ctx)
	if !auth.IsTeacherScoped(auth.GetRole(ctx)) {
		HttpError(w, MsgAccessDenied, http.StatusForbidden)
		return
	}

	if err := r.ParseForm(); err != nil {
		setErrorFlash(w, "Invalid form submission")
		HttpRedirect(w, r, "/profile")
		return
	}

	row, err := dbRO.GetQueries().GetTeacherProfileByID(ctx, user.ID)
	if err != nil {
		logs.Log().Error("get teacher profile for security qa update", zap.Error(err))
		setErrorFlash(w, "Failed to load profile")
		HttpRedirect(w, r, "/profile")
		return
	}

	if allowed, days := utils.SensitiveChangeAllowed(row.SecurityQaChangedAt, time.Now()); !allowed {
		setErrorFlash(w, fmt.Sprintf("You can change your security question and answer again in %d day(s).", days))
		HttpRedirect(w, r, "/profile")
		return
	}

	currentPassword := r.FormValue("currentPassword")
	if currentPassword == "" {
		setErrorFlash(w, "Current password is required")
		HttpRedirect(w, r, "/profile")
		return
	}

	storedPassword, err := dbRO.GetQueries().GetTeacherPasswordByID(ctx, user.ID)
	if err != nil {
		logs.Log().Error("get teacher password for security qa update", zap.Error(err))
		setErrorFlash(w, "Failed to verify current password")
		HttpRedirect(w, r, "/profile")
		return
	}
	if err := bcrypt.CompareHashAndPassword([]byte(storedPassword), []byte(currentPassword)); err != nil {
		setErrorFlash(w, "Current password is incorrect")
		HttpRedirect(w, r, "/profile")
		return
	}

	question := r.FormValue("securityQuestion")
	answer := r.FormValue("securityAnswer")
	confirm := r.FormValue("confirmSecurityAnswer")
	campaign := securityqa.CampaignTokenForPersist(ctx, dbRO)

	if err := securityqa.Persist(ctx, dbRW, user.ID, question, answer, confirm, campaign); err != nil {
		setErrorFlash(w, err.Error())
		HttpRedirect(w, r, "/profile")
		return
	}

	insertAuditLogAs(ctx, user, "profile", "updated security question and answer")
	notifySuperuser(ctx, user, notifications.KindProfileUpdated, fmt.Sprintf("Teacher '%s' updated their security question and answer", user.Name), "")
	setSuccessFlash(w, "Security question and answer updated successfully.")
	HttpRedirect(w, r, "/profile")
}