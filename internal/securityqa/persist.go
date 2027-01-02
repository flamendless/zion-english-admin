package securityqa

import (
	"context"
	"strings"

	"zion-english/internal/database"
	"zion-english/internal/database/queries"
)

func Persist(ctx context.Context, db database.Service, teacherID int64, question, answer, confirm, campaign string) error {
	q, err := ValidateQuestion(question)
	if err != nil {
		return err
	}
	normalized, err := ValidateAnswerPair(answer, confirm)
	if err != nil {
		return err
	}
	hashed, err := HashAnswer(normalized)
	if err != nil {
		return err
	}
	return db.GetQueries().UpdateTeacherSecurityQA(ctx, queries.UpdateTeacherSecurityQAParams{
		SecurityQuestion:   q,
		SecurityAnswerHash: hashed,
		SecurityQaCampaign: campaign,
		ID:                 teacherID,
	})
}

func PersistQuestionOnly(ctx context.Context, db database.Service, teacherID int64, question, existingHash, campaign string) error {
	q, err := ValidateQuestion(question)
	if err != nil {
		return err
	}
	return db.GetQueries().UpdateTeacherSecurityQA(ctx, queries.UpdateTeacherSecurityQAParams{
		SecurityQuestion:   q,
		SecurityAnswerHash: existingHash,
		SecurityQaCampaign: campaign,
		ID:                 teacherID,
	})
}

func PersistWithExistingHash(ctx context.Context, db database.Service, teacherID int64, question, answer, confirm, existingHash, campaign string) error {
	if strings.TrimSpace(answer) == "" && strings.TrimSpace(confirm) == "" {
		return PersistQuestionOnly(ctx, db, teacherID, question, existingHash, campaign)
	}
	return Persist(ctx, db, teacherID, question, answer, confirm, campaign)
}

func Clear(ctx context.Context, db database.Service, teacherID int64) error {
	return db.GetQueries().ClearTeacherSecurityQA(ctx, teacherID)
}
