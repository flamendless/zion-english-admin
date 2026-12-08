package cmd

import (
	"testing"

	"zion-english/internal/constants"
	"zion-english/internal/database/queries"
)

func TestPayrollSessionAllowsReceivePayments(t *testing.T) {
	active := queries.GetPayrollSessionByIDRow{
		Status: string(constants.PayrollSessionStatusActive),
	}
	if !payrollSessionAllowsReceivePayments(active) {
		t.Fatal("expected active payroll session to allow receive payments")
	}
	finished := queries.GetPayrollSessionByIDRow{
		Status: string(constants.PayrollSessionStatusFinished),
	}
	if !payrollSessionAllowsReceivePayments(finished) {
		t.Fatal("expected finished payroll session to allow receive payments")
	}
}

func TestPayrollSessionAllowsReceivePaymentsWizard(t *testing.T) {
	finished := queries.GetPayrollSessionByIDRow{
		Status: string(constants.PayrollSessionStatusFinished),
	}
	if !payrollSessionAllowsReceivePaymentsWizard(finished) {
		t.Fatal("expected finished session to allow receive payments wizard")
	}
}

func TestReceivePaymentsToolbarCanOpen(t *testing.T) {
	activeNotCompleted := queries.GetPayrollSessionByIDRow{
		Status:                string(constants.PayrollSessionStatusActive),
		ReceivePaymentsStatus: string(constants.PayrollReceivePaymentsStatusNotStarted),
	}
	if !receivePaymentsToolbarCanOpen(activeNotCompleted) {
		t.Fatal("expected active not-completed session to open toolbar")
	}
	activeCompleted := queries.GetPayrollSessionByIDRow{
		Status:                string(constants.PayrollSessionStatusActive),
		ReceivePaymentsStatus: string(constants.PayrollReceivePaymentsStatusCompleted),
	}
	if receivePaymentsToolbarCanOpen(activeCompleted) {
		t.Fatal("payroll session toolbar should stay closed on active session after completed")
	}
	finishedCompleted := queries.GetPayrollSessionByIDRow{
		Status:                string(constants.PayrollSessionStatusFinished),
		ReceivePaymentsStatus: string(constants.PayrollReceivePaymentsStatusCompleted),
	}
	if !receivePaymentsToolbarCanOpen(finishedCompleted) {
		t.Fatal("finished session should always allow receive payments toolbar")
	}
}
