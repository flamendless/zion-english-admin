package cmd

import (
	"errors"
	"fmt"
	"net/http"

	"zion-english/internal/auth"
	"zion-english/internal/logs"
	"zion-english/internal/securityqa"
	"zion-english/internal/utils"

	"go.uber.org/zap"
)

func handleTeacherSecurityQAReset(w http.ResponseWriter, r *http.Request, teacherID int64) {
	if !requireMethod(w, r, http.MethodPost) {
		return
	}

	ctx := r.Context()
	if !auth.HasAdminAccess(auth.GetRole(ctx)) {
		HttpError(w, MsgAccessDenied, http.StatusForbidden)
		return
	}

	sqRow, err := dbRO.GetQueries().GetTeacherSecurityQAByID(ctx, teacherID)
	if err != nil {
		HttpError(w, MsgTeacherNotFound, http.StatusNotFound)
		return
	}
	if !securityqa.Configured(sqRow.SecurityQuestion, sqRow.SecurityAnswerHash) {
		HttpError(w, MsgTeacherSecurityQANotConfigured, http.StatusBadRequest)
		return
	}

	row, err := dbRO.GetQueries().GetTeacherProfileByID(ctx, teacherID)
	if err != nil {
		HttpError(w, MsgTeacherNotFound, http.StatusNotFound)
		return
	}

	if err := securityqa.Clear(ctx, dbRW, teacherID); err != nil {
		logs.Log().Error("clear teacher security qa", zap.Error(err), zap.Int64("teacher_id", teacherID))
		HttpError(w, MsgSomethingWrong, http.StatusInternalServerError)
		return
	}

	teacherName := utils.ComposePersonName(row.FirstName, row.MiddleName, row.LastName)
	insertAuditLogAs(ctx, auth.GetUser(ctx), "teachers", fmt.Sprintf("reset security question and answer for teacher '%s' (id %d)", teacherName, teacherID))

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
	renderTeacherViewModal(w, r, data)
}