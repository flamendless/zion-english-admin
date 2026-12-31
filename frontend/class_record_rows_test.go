package frontend

import (
	"strings"
	"testing"

	"zion-english/internal/constants"
)

func TestClassRecordRowData_StatusIconKind(t *testing.T) {
	overdueScheduled := ClassRecordRowData{
		Status:  constants.ClassListFilterScheduled,
		Overdue: true,
	}
	if overdueScheduled.StatusIconKind() != IconKindOverdue {
		t.Fatalf("expected overdue icon for overdue scheduled row")
	}

	if (ClassRecordRowData{Status: constants.ClassListFilterConducted}).StatusIconKind() != IconKindConduct {
		t.Fatal("expected conduct icon for conducted")
	}
	if (ClassRecordRowData{Status: constants.ClassListFilterCancelled}).StatusIconKind() != IconKindCancel {
		t.Fatal("expected cancel icon for cancelled")
	}
}

func TestClassRecordRowData_RowClass_Trial(t *testing.T) {
	row := ClassRecordRowData{
		IsTrialClass: true,
		Status:       constants.ClassListFilterConducted,
		Date:         "2026-12-15",
	}
	cls := row.RowClass()
	if !containsClass(cls, "row-trial-class") {
		t.Fatalf("RowClass() = %q, want row-trial-class", cls)
	}
}

func containsClass(classes, want string) bool {
	for _, c := range splitClasses(classes) {
		if c == want {
			return true
		}
	}
	return false
}

func splitClasses(s string) []string {
	if s == "" {
		return nil
	}
	var out []string
	for _, part := range strings.Split(s, " ") {
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}
