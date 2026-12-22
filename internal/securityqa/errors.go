package securityqa

import "errors"

var (
	ErrQuestionRequired    = errors.New("[SECURITY QA] security question is required")
	ErrQuestionTooShort    = errors.New("[SECURITY QA] security question must be at least 8 characters")
	ErrQuestionTooLong     = errors.New("[SECURITY QA] security question must be at most 200 characters")
	ErrAnswerRequired      = errors.New("[SECURITY QA] security answer is required")
	ErrAnswerTooShort      = errors.New("[SECURITY QA] security answer must be at least 4 characters")
	ErrAnswerTooLong       = errors.New("[SECURITY QA] security answer must be at most 32 characters")
	ErrAnswerNeedsLower    = errors.New("[SECURITY QA] security answer must include a lowercase letter")
	ErrAnswerMismatch      = errors.New("[SECURITY QA] security answers do not match")
	ErrAnswerIncorrect     = errors.New("[SECURITY QA] incorrect security answer")
	ErrAnswerConfirmNeeded = errors.New("[SECURITY QA] confirm your security answer")
)