package parentpaymentocr

import "testing"

func TestSplitDisplayRows(t *testing.T) {
	entries := []PaymentOCREntry{
		{LegalName: "Kim", Amount: 100, HasName: true, HasAmount: true},
		{LegalName: "Lee", HasName: true, HasAmount: false},
		{ScanFailed: true},
	}
	parsed, errors := SplitDisplayRows(entries)
	if len(parsed) != 1 {
		t.Fatalf("parsed len = %d, want 1", len(parsed))
	}
	if len(errors) != 2 {
		t.Fatalf("errors len = %d, want 2", len(errors))
	}
	if !parsed[0].Complete {
		t.Fatal("expected complete parsed row")
	}
}