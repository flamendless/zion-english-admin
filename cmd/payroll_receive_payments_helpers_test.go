package cmd

import (
	"testing"

	"zion-english/internal/constants"
	"zion-english/internal/database/queries"
)

func TestActivePayrollSessionAllowsReceivePayments(t *testing.T) {
	active := queries.GetPayrollSessionByIDRow{
		Status: string(constants.PayrollSessionStatusActive),
	}
	if !activePayrollSessionAllowsReceivePayments(active) {
		t.Fatal("expected active payroll session to allow receive payments on OCR page")
	}
	finished := queries.GetPayrollSessionByIDRow{
		Status: string(constants.PayrollSessionStatusFinished),
	}
	if activePayrollSessionAllowsReceivePayments(finished) {
		t.Fatal("expected non-active session to block receive payments")
	}
}

func TestReceivePaymentsToolbarCanOpenExcludesCompleted(t *testing.T) {
	session := queries.GetPayrollSessionByIDRow{
		Status:                string(constants.PayrollSessionStatusActive),
		ReceivePaymentsStatus: string(constants.PayrollReceivePaymentsStatusCompleted),
	}
	if receivePaymentsToolbarCanOpen(session) {
		t.Fatal("payroll session toolbar should stay closed after completed")
	}
	if !activePayrollSessionAllowsReceivePayments(session) {
		t.Fatal("OCR page should still allow reopen when session is active")
	}
}