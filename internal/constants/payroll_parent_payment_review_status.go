package constants

type PayrollParentPaymentReviewStatus string

const (
	PayrollParentPaymentReviewPending    PayrollParentPaymentReviewStatus = "pending"
	PayrollParentPaymentReviewConfirmed  PayrollParentPaymentReviewStatus = "confirmed"
	PayrollParentPaymentReviewDiscarded PayrollParentPaymentReviewStatus = "discarded"
)

func (s PayrollParentPaymentReviewStatus) String() string {
	return string(s)
}

func ValidPayrollParentPaymentReviewStatus(status string) bool {
	switch PayrollParentPaymentReviewStatus(status) {
	case PayrollParentPaymentReviewPending,
		PayrollParentPaymentReviewConfirmed,
		PayrollParentPaymentReviewDiscarded:
		return true
	default:
		return false
	}
}