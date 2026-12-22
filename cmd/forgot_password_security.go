package cmd

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"
	"zion-english/frontend"
	"zion-english/internal/auth"
	"zion-english/internal/constants"
	"zion-english/internal/database/queries"
	"zion-english/internal/logs"
	"zion-english/internal/securityqa"
	"zion-english/internal/utils"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

const msgForgotPasswordNoSecurityQA = "Self-service password reset is unavailable until a security question and answer are set on your account. Contact an administrator."

func teacherSecurityQAConfigured(ctx context.Context, teacherID int64) (bool, error) {
	row, err := dbRO.GetQueries().GetTeacherSecurityQAByID(ctx, teacherID)
	if err != nil {
		return false, err
	}
	return securityqa.Configured(row.SecurityQuestion, row.SecurityAnswerHash), nil
}

func issuePasswordResetToken(ctx context.Context, w http.ResponseWriter, r *http.Request, email, ip string, teacher queries.GetTeacherByEmailRow) error {
	resetToken := uuid.New().String()
	expiresAt := time.Now().Add(passwordResetTokenTTL).Format("2006-01-02 15:04:05")
	if err := insertPasswordResetEvent(ctx, email, ip, "token_issued", "token_issued", sql.NullInt64{Int64: teacher.ID, Valid: true}, sql.NullString{String: resetToken, Valid: true}, sql.NullString{String: expiresAt, Valid: true}); err != nil {
		return err
	}
	insertAuditLogAs(ctx, auth.User{
		ID:   teacher.ID,
		Name: utils.ComposePersonName(teacher.FirstName, teacher.MiddleName, teacher.LastName),
	}, "auth", fmt.Sprintf("requested password reset for '%s'", email))
	resetURL := "/auth/forgot-password/reset?token=" + url.QueryEscape(resetToken)
	if r.Header.Get("HX-Request") != "" {
		setHXRedirect(w, resetURL)
		return nil
	}
	HttpRedirect(w, r, resetURL)
	return nil
}

func handleForgotPasswordVerifySecurity(w http.ResponseWriter, r *http.Request) {
	const logtag = "[Handle Forgot Password Verify Security]"
	if !requireMethod(w, r, http.MethodPost) {
		return
	}
	ctx := r.Context()
	ip := clientIP(r)

	if err := r.ParseForm(); err != nil {
		logs.Log().Error(logtag, zap.Error(err))
		http.Error(w, "Invalid form submission", http.StatusBadRequest)
		return
	}

	email := utils.NormalizeEmail(r.FormValue("email"))
	answer := r.FormValue("securityAnswer")
	if email == "" {
		if err := frontend.ForgotPasswordError("Email is required").Render(ctx, w); err != nil {
			HttpError(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	if !auth.ResetRequestAllowed(ip) {
		if err := frontend.ForgotPasswordError("Too many attempts. Please try again in 30 minutes.").Render(ctx, w); err != nil {
			HttpError(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}
	auth.RecordResetRequest(ip)

	sq, err := dbRO.GetQueries().GetTeacherSecurityQAByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			if err := frontend.ForgotPasswordError("Incorrect security answer").Render(ctx, w); err != nil {
				HttpError(w, err.Error(), http.StatusInternalServerError)
			}
			return
		}
		logs.Log().Error(logtag, zap.Error(err))
		HttpError(w, MsgSomethingWrong, http.StatusInternalServerError)
		return
	}

	if sq.Status != string(constants.TeacherStatusApproved) {
		if err := frontend.ForgotPasswordError("Incorrect security answer").Render(ctx, w); err != nil {
			HttpError(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	if !securityqa.Configured(sq.SecurityQuestion, sq.SecurityAnswerHash) {
		if err := frontend.ForgotPasswordError(msgForgotPasswordNoSecurityQA).Render(ctx, w); err != nil {
			HttpError(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	if err := securityqa.VerifyStoredAnswer(sq.SecurityAnswerHash, answer); err != nil {
		if logErr := insertPasswordResetEvent(ctx, email, ip, "failed", "security_answer_failed", sql.NullInt64{Int64: sq.ID, Valid: true}, sql.NullString{}, sql.NullString{}); logErr != nil {
			logs.Log().Error(logtag, zap.Error(logErr))
		}
		if err := frontend.ForgotPasswordError("Incorrect security answer").Render(ctx, w); err != nil {
			HttpError(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	teacher, err := dbRO.GetQueries().GetTeacherByEmail(ctx, email)
	if err != nil {
		logs.Log().Error(logtag, zap.Error(err))
		HttpError(w, MsgSomethingWrong, http.StatusInternalServerError)
		return
	}

	if err := issuePasswordResetToken(ctx, w, r, email, ip, teacher); err != nil {
		logs.Log().Error(logtag, zap.Error(err))
		HttpError(w, MsgSomethingWrong, http.StatusInternalServerError)
	}
}