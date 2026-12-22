package securityqa

import "testing"

func TestNormalizeAnswer(t *testing.T) {
	if got := NormalizeAnswer("Abcd1234!@#"); got != "Abcd1234" {
		t.Fatalf("NormalizeAnswer = %q, want Abcd1234", got)
	}
}

func TestValidateAnswerPair(t *testing.T) {
	_, err := ValidateAnswerPair("abc", "abc")
	if err == nil {
		t.Fatal("expected error for short answer")
	}
	norm, err := ValidateAnswerPair("abcd", "abcd")
	if err != nil || norm != "abcd" {
		t.Fatalf("valid pair: norm=%q err=%v", norm, err)
	}
	_, err = ValidateAnswerPair("abcd", "abce")
	if err != ErrAnswerMismatch {
		t.Fatalf("want mismatch, got %v", err)
	}
}

func TestConfigured(t *testing.T) {
	if Configured("", "hash") || Configured("q?", "") || !Configured(" question ", "hash") {
		t.Fatal("Configured mismatch")
	}
}

func TestHashAndVerify(t *testing.T) {
	hash, err := HashAnswer("abcd")
	if err != nil {
		t.Fatal(err)
	}
	if err := VerifyStoredAnswer(hash, "abcd"); err != nil {
		t.Fatalf("verify: %v", err)
	}
	if err := VerifyStoredAnswer(hash, "wrong"); err != ErrAnswerIncorrect {
		t.Fatalf("want incorrect, got %v", err)
	}
}