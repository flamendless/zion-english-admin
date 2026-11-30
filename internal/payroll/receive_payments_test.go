package payroll

import "testing"

func TestResolveParentPaymentCurrency(t *testing.T) {
	if got := ResolveParentPaymentCurrency("PHP"); got != "PHP" {
		t.Fatalf("got %q, want PHP", got)
	}
	if got := ResolveParentPaymentCurrency(""); got != "KRW" {
		t.Fatalf("got %q, want KRW", got)
	}
	if got := ResolveParentPaymentCurrency("USD"); got != "KRW" {
		t.Fatalf("got %q, want KRW fallback", got)
	}
}