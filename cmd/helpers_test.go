package cmd

import "testing"

func TestParseOptionalTeacherFilterID(t *testing.T) {
	tests := []struct {
		raw     string
		wantID  int64
		wantErr bool
	}{
		{"", 0, false},
		{"0", 0, false},
		{"  0  ", 0, false},
		{"42", 42, false},
		{"abc", 0, true},
		{"-1", 0, true},
	}
	for _, tt := range tests {
		got, err := parseOptionalTeacherFilterID(tt.raw)
		if tt.wantErr {
			if err == nil {
				t.Fatalf("parseOptionalTeacherFilterID(%q) error = nil, want error", tt.raw)
			}
			continue
		}
		if err != nil {
			t.Fatalf("parseOptionalTeacherFilterID(%q) error = %v", tt.raw, err)
		}
		if got != tt.wantID {
			t.Fatalf("parseOptionalTeacherFilterID(%q) = %d, want %d", tt.raw, got, tt.wantID)
		}
	}
}

func TestFormatOptionalTeacherFilterID(t *testing.T) {
	if got := formatOptionalTeacherFilterID(0); got != "" {
		t.Fatalf("formatOptionalTeacherFilterID(0) = %q, want empty", got)
	}
	if got := formatOptionalTeacherFilterID(7); got != "7" {
		t.Fatalf("formatOptionalTeacherFilterID(7) = %q, want 7", got)
	}
}
