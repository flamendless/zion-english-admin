package constants

type PayrollReceivePaymentsStatus string

const (
	PayrollReceivePaymentsStatusNotStarted PayrollReceivePaymentsStatus = "not_started"
	PayrollReceivePaymentsStatusInProgress PayrollReceivePaymentsStatus = "in_progress"
	PayrollReceivePaymentsStatusCompleted  PayrollReceivePaymentsStatus = "completed"
)

func (s PayrollReceivePaymentsStatus) String() string {
	return string(s)
}

func (s PayrollReceivePaymentsStatus) Label() string {
	switch s {
	case PayrollReceivePaymentsStatusNotStarted:
		return "Not started"
	case PayrollReceivePaymentsStatusInProgress:
		return "In progress"
	case PayrollReceivePaymentsStatusCompleted:
		return "Completed"
	default:
		return string(s)
	}
}

func ValidPayrollReceivePaymentsStatus(status string) bool {
	switch PayrollReceivePaymentsStatus(status) {
	case PayrollReceivePaymentsStatusNotStarted,
		PayrollReceivePaymentsStatusInProgress,
		PayrollReceivePaymentsStatusCompleted:
		return true
	default:
		return false
	}
}