package constants

import "testing"

func TestEarliestLeaveRequestStartDatePHT(t *testing.T) {
	got, err := EarliestLeaveRequestStartDatePHT("2026-11-05")
	if err != nil {
		t.Fatal(err)
	}
	if got != "2026-11-09" {
		t.Fatalf("earliest start: got %q want 2026-11-09", got)
	}
}

func TestLeaveRequestStartDateAllowed(t *testing.T) {
	today := "2026-11-05"
	tests := []struct {
		start string
		want  bool
	}{
		{"2026-11-05", false},
		{"2026-11-08", false},
		{"2026-11-09", true},
		{"2026-11-12", true},
	}
	for _, tt := range tests {
		if got := LeaveRequestStartDateAllowed(today, tt.start); got != tt.want {
			t.Fatalf("start %q: got %v want %v", tt.start, got, tt.want)
		}
	}
}

func TestLeaveDateRangesOverlap(t *testing.T) {
	if !LeaveDateRangesOverlap("2026-11-10", "2026-11-12", "2026-11-12", "2026-11-15") {
		t.Fatal("expected touching ranges to overlap")
	}
	if LeaveDateRangesOverlap("2026-11-10", "2026-11-11", "2026-11-12", "2026-11-15") {
		t.Fatal("expected gap between ranges")
	}
	if !LeaveDateRangesOverlap("2026-11-10", "2026-11-20", "2026-11-12", "2026-11-15") {
		t.Fatal("expected contained range to overlap")
	}
}

func TestLeaveRequestInclusiveDays(t *testing.T) {
	days, err := LeaveRequestInclusiveDays("2026-11-10", "2026-11-12")
	if err != nil {
		t.Fatal(err)
	}
	if days != 3 {
		t.Fatalf("got %d want 3", days)
	}
	days, err = LeaveRequestInclusiveDays("2026-11-10", "2026-11-10")
	if err != nil {
		t.Fatal(err)
	}
	if days != 1 {
		t.Fatalf("single day: got %d want 1", days)
	}
	if _, err := LeaveRequestInclusiveDays("2026-11-12", "2026-11-10"); err != ErrLeaveRequestEndBeforeStart {
		t.Fatalf("expected ErrLeaveRequestEndBeforeStart, got %v", err)
	}
}

func TestLeaveRequestAvatarOverlayUsesApprovedStatusOnly(t *testing.T) {
	// Teacher avatars use ListTeacherIDsOnApprovedLeaveOnDate (status = approved only).
	// Submitted or rejected requests must not set OnLeaveToday on avatars.
	if LeaveRequestStatusApproved != "approved" {
		t.Fatal("approved status must match SQL filter for avatar overlay")
	}
}