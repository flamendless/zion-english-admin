package cmd

import (
	"context"
	"strings"
	"zion-english/internal/database/queries"
	"zion-english/internal/models"
	"zion-english/internal/securityqa"
)

func securityQAFieldsEmpty(req *models.TeacherRegisterRequest) bool {
	return strings.TrimSpace(req.SecurityQuestion) == "" &&
		strings.TrimSpace(req.SecurityAnswer) == "" &&
		strings.TrimSpace(req.ConfirmSecurityAnswer) == ""
}

func validateTeacherSecurityQA(req *models.TeacherRegisterRequest, required bool) error {
	if !required && securityQAFieldsEmpty(req) {
		return nil
	}
	if _, err := securityqa.ValidateQuestion(req.SecurityQuestion); err != nil {
		return err
	}
	_, err := securityqa.ValidateAnswerPair(req.SecurityAnswer, req.ConfirmSecurityAnswer)
	return err
}

func applyTeacherSecurityQAFromForm(ctx context.Context, q *queries.Queries, teacherID int64, req *models.TeacherRegisterRequest, existing queries.GetTeacherSecurityQAByIDRow) error {
	if securityQAFieldsEmpty(req) {
		return nil
	}
	campaign := securityqa.CampaignTokenForPersist(ctx, dbRO)
	answerBlank := strings.TrimSpace(req.SecurityAnswer) == "" && strings.TrimSpace(req.ConfirmSecurityAnswer) == ""
	if answerBlank {
		if !securityqa.Configured(existing.SecurityQuestion, existing.SecurityAnswerHash) {
			return validateTeacherSecurityQA(req, true)
		}
		qValidated, err := securityqa.ValidateQuestion(req.SecurityQuestion)
		if err != nil {
			return err
		}
		return q.UpdateTeacherSecurityQA(ctx, queries.UpdateTeacherSecurityQAParams{
			SecurityQuestion:   qValidated,
			SecurityAnswerHash: existing.SecurityAnswerHash,
			SecurityQaCampaign: campaign,
			ID:                 teacherID,
		})
	}
	if err := validateTeacherSecurityQA(req, true); err != nil {
		return err
	}
	qValidated, err := securityqa.ValidateQuestion(req.SecurityQuestion)
	if err != nil {
		return err
	}
	normalized, err := securityqa.ValidateAnswerPair(req.SecurityAnswer, req.ConfirmSecurityAnswer)
	if err != nil {
		return err
	}
	hashed, err := securityqa.HashAnswer(normalized)
	if err != nil {
		return err
	}
	return q.UpdateTeacherSecurityQA(ctx, queries.UpdateTeacherSecurityQAParams{
		SecurityQuestion:   qValidated,
		SecurityAnswerHash: hashed,
		SecurityQaCampaign: campaign,
		ID:                 teacherID,
	})
}