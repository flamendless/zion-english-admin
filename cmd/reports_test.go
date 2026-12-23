package cmd

import "testing"

func TestFormatReportCutoffLabel(t *testing.T) {
	tests := []struct {
		start, end, want string
	}{
		{"2026-12-01", "2026-12-15", "Dec. 1 - 15 2026"},
		{"2026-12-16", "2026-12-31", "Dec. 16 - 31 2026"},
		{"2026-12-28", "2027-01-15", "Dec. 28 2026 - Jan. 15 2027"},
	}
	for _, tt := range tests {
		got := formatReportCutoffLabel(tt.start, tt.end)
		if got != tt.want {
			t.Errorf("formatReportCutoffLabel(%q, %q) = %q, want %q", tt.start, tt.end, got, tt.want)
		}
	}
}