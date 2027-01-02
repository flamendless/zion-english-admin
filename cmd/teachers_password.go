package cmd

import (
	"errors"
	"fmt"
	"net/http"

	"zion-english/internal/auth"
	"zion-english/internal/constants"
	"zion-english/internal/database/queries"
	"zion-english/internal/logs"
	"zion-english/internal/utils"

	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

const msgTeacherPasswordUpdated = "Password updated."

func handleTeacherPassword(w http.ResponseWriter, r *http.Request, teacherID int64) {
	if !requireMethod(w, r, http.MethodPost) {
		return
	}

	ctx := r.Context()
	if !auth.HasAdminAccess(auth.GetRole(ctx)) {
		HttpError(w, MsgAccessDenied, http.StatusForbidden)
		return
	}

	if err := r.ParseForm(); err != nil {
		renderTeacherViewModalWithPasswordFeedback(w, r, teacherID, "", "Invalid form submission")
		return
	}

	newPassword := r.FormValue("newPassword")
	confirmPassword := r.FormValue("confirmPassword")

	if errMsg := validateTeacherAdminPasswordChange(newPassword, confirmPassword); errMsg != "" {
		renderTeacherViewModalWithPasswordFeedback(w, r, teacherID, "", errMsg)
		return
	}

	row, err := dbRO.GetQueries().GetTeacherProfileByID(ctx, teacherID)
	if err != nil {
		HttpError(w, MsgTeacherNotFound, http.StatusNotFound)
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		logs.Log().Error("hash teacher password for admin change", zap.Error(err), zap.Int64("teacher_id", teacherID))
		HttpError(w, MsgSomethingWrong, http.StatusInternalServerError)
		return
	}

	if err := dbRW.GetQueries().UpdateTeacherPassword(ctx, queries.UpdateTeacherPasswordParams{
		Password: string(hashedPassword),
		ID:       teacherID,
	}); err != nil {
		logs.Log().Error("admin update teacher password", zap.Error(err), zap.Int64("teacher_id", teacherID))
		HttpError(w, MsgSomethingWrong, http.StatusInternalServerError)
		return
	}

	teacherName := utils.ComposePersonName(row.FirstName, row.MiddleName, row.LastName)
	insertAuditLogAs(ctx, auth.GetUser(ctx), "teachers", fmt.Sprintf("changed password for teacher '%s' (id %d)", teacherName, teacherID))

	renderTeacherViewModalWithPasswordFeedback(w, r, teacherID, msgTeacherPasswordUpdated, "")
}

func validateTeacherAdminPasswordChange(newPassword, confirmPassword string) string {
	if newPassword == "" {
		return "New password is required"
	}
	if confirmPassword == "" {
		return "Confirm new password is required"
	}
	if !constants.ValidPassword(newPassword) {
		return "Password must be 8-32 characters with uppercase, lowercase, number, and symbol (!@#$%^&*?)"
	}
	if newPassword != confirmPassword {
		return "Passwords do not match"
	}
	return ""
}

func renderTeacherViewModalWithPasswordFeedback(w http.ResponseWriter, r *http.Request, teacherID int64, success, errMsg string) {
	ctx := r.Context()
	data, err := buildTeacherViewData(ctx, teacherID, auth.GetRole(ctx), "security")
	if err != nil {
		if errors.Is(err, ErrTeacherNotFound) {
			HttpError(w, MsgTeacherNotFound, http.StatusNotFound)
			return
		}
		if errors.Is(err, ErrFailedToLoadTeacherRoles) {
			HttpError(w, MsgFailedToLoadTeacherRoles, http.StatusInternalServerError)
			return
		}
		HttpError(w, MsgSomethingWrong, http.StatusInternalServerError)
		return
	}
	data.PasswordChangeSuccess = success
	data.PasswordChangeError = errMsg
	renderTeacherViewModal(w, r, data)
}