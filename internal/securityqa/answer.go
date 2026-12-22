package securityqa

import (
	"regexp"
	"strings"
	"unicode"

	"golang.org/x/crypto/bcrypt"
)

var reNonAnswerChar = regexp.MustCompile(`[^A-Za-z0-9]+`)

func NormalizeAnswer(raw string) string {
	return reNonAnswerChar.ReplaceAllString(raw, "")
}

func Configured(question, hash string) bool {
	return strings.TrimSpace(question) != "" && strings.TrimSpace(hash) != ""
}

func ValidateQuestion(question string) (string, error) {
	q := strings.TrimSpace(question)
	if q == "" {
		return "", ErrQuestionRequired
	}
	if len(q) < MinQuestionLen {
		return "", ErrQuestionTooShort
	}
	if len(q) > MaxQuestionLen {
		return "", ErrQuestionTooLong
	}
	return q, nil
}

func ValidateAnswerPair(answer, confirm string) (normalized string, err error) {
	normalized = NormalizeAnswer(answer)
	if normalized == "" {
		return "", ErrAnswerRequired
	}
	if len(normalized) < MinAnswerLen {
		return "", ErrAnswerTooShort
	}
	if len(normalized) > MaxAnswerLen {
		return "", ErrAnswerTooLong
	}
	if !hasLower(normalized) {
		return "", ErrAnswerNeedsLower
	}
	confirmNorm := NormalizeAnswer(confirm)
	if confirmNorm == "" {
		return "", ErrAnswerConfirmNeeded
	}
	if normalized != confirmNorm {
		return "", ErrAnswerMismatch
	}
	return normalized, nil
}

func ValidateAnswerOnly(raw string) (string, error) {
	return ValidateAnswerPair(raw, raw)
}

func HashAnswer(normalized string) (string, error) {
	hashed, err := bcrypt.GenerateFromPassword([]byte(normalized), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashed), nil
}

func VerifyStoredAnswer(storedHash, rawAnswer string) error {
	if strings.TrimSpace(storedHash) == "" {
		return ErrAnswerIncorrect
	}
	normalized, err := ValidateAnswerOnly(rawAnswer)
	if err != nil {
		return ErrAnswerIncorrect
	}
	if err := bcrypt.CompareHashAndPassword([]byte(storedHash), []byte(normalized)); err != nil {
		return ErrAnswerIncorrect
	}
	return nil
}

func hasLower(s string) bool {
	for _, r := range s {
		if unicode.IsLower(r) {
			return true
		}
	}
	return false
}
