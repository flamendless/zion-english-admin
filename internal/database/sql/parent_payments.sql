-- name: GetPayrollParentPaymentImportBySessionID :one
SELECT
	id,
	session_id,
	raw_ocr_text,
	ocr_failed,
	ocr_error_msg,
	created_by_teacher_id,
	created_at,
	updated_at
FROM tbl_payroll_parent_payment_imports
WHERE session_id = ?;

-- name: DeletePayrollParentPaymentImportBySessionID :exec
DELETE FROM tbl_payroll_parent_payment_imports
WHERE session_id = ?;

-- name: InsertPayrollParentPaymentImport :one
INSERT INTO tbl_payroll_parent_payment_imports (
	session_id,
	raw_ocr_text,
	ocr_failed,
	ocr_error_msg,
	created_by_teacher_id,
	created_at,
	updated_at
) VALUES (
	?,
	?,
	?,
	?,
	?,
	datetime('now'),
	datetime('now')
)
RETURNING id;

-- name: InsertPayrollParentPaymentImportRow :one
INSERT INTO tbl_payroll_parent_payment_import_rows (
	import_id,
	sort_order,
	tx_datetime,
	legal_name,
	amount,
	other_details,
	raw_line,
	is_complete,
	is_error,
	student_id,
	review_status,
	created_at,
	updated_at
) VALUES (
	?,
	?,
	?,
	?,
	?,
	?,
	?,
	?,
	?,
	NULL,
	'pending',
	datetime('now'),
	datetime('now')
)
RETURNING id;

-- name: ListPayrollParentPaymentImportRows :many
SELECT
	id,
	import_id,
	sort_order,
	tx_datetime,
	legal_name,
	amount,
	other_details,
	raw_line,
	is_complete,
	is_error,
	student_id,
	review_status,
	created_at,
	updated_at
FROM tbl_payroll_parent_payment_import_rows
WHERE import_id = ?
ORDER BY sort_order ASC, id ASC;

-- name: GetPayrollParentPaymentImportRow :one
SELECT
	r.id,
	r.import_id,
	r.sort_order,
	r.tx_datetime,
	r.legal_name,
	r.amount,
	r.other_details,
	r.raw_line,
	r.is_complete,
	r.is_error,
	r.student_id,
	r.review_status,
	r.created_at,
	r.updated_at,
	i.session_id
FROM tbl_payroll_parent_payment_import_rows r
INNER JOIN tbl_payroll_parent_payment_imports i ON i.id = r.import_id
WHERE r.id = ?;

-- name: UpdatePayrollParentPaymentImportRowFields :exec
UPDATE tbl_payroll_parent_payment_import_rows
SET
	tx_datetime = ?,
	legal_name = ?,
	amount = ?,
	other_details = ?,
	student_id = ?,
	updated_at = datetime('now')
WHERE id = ?
	AND review_status = 'pending';

-- name: ConfirmPayrollParentPaymentImportRow :exec
UPDATE tbl_payroll_parent_payment_import_rows
SET
	tx_datetime = ?,
	legal_name = ?,
	amount = ?,
	other_details = ?,
	student_id = ?,
	review_status = 'confirmed',
	updated_at = datetime('now')
WHERE id = ?
	AND review_status = 'pending';

-- name: DiscardPayrollParentPaymentImportRow :exec
UPDATE tbl_payroll_parent_payment_import_rows
SET
	review_status = 'discarded',
	updated_at = datetime('now')
WHERE id = ?
	AND review_status = 'pending';

-- name: CountPayrollParentPaymentImportRowsPending :one
SELECT COUNT(*)
FROM tbl_payroll_parent_payment_import_rows r
INNER JOIN tbl_payroll_parent_payment_imports i ON i.id = r.import_id
WHERE i.session_id = ?
	AND r.review_status = 'pending'
	AND r.is_error = 0;

-- name: ListPayrollParentPaymentImportRowsConfirmed :many
SELECT
	id,
	import_id,
	sort_order,
	tx_datetime,
	legal_name,
	amount,
	other_details,
	raw_line,
	is_complete,
	is_error,
	student_id,
	review_status,
	created_at,
	updated_at
FROM tbl_payroll_parent_payment_import_rows
WHERE import_id = ?
	AND review_status = 'confirmed'
ORDER BY sort_order ASC, id ASC;

-- name: ListPayrollParentPaymentImportRowsPendingNonError :many
SELECT
	id,
	import_id,
	sort_order,
	tx_datetime,
	legal_name,
	amount,
	other_details,
	raw_line,
	is_complete,
	is_error,
	student_id,
	review_status,
	created_at,
	updated_at
FROM tbl_payroll_parent_payment_import_rows
WHERE import_id = ?
	AND is_error = 0
	AND review_status = 'pending'
ORDER BY sort_order ASC, id ASC;

-- name: CountPayrollParentPaymentImportRowsConfirmedNonError :one
SELECT COUNT(*)
FROM tbl_payroll_parent_payment_import_rows
WHERE import_id = ?
	AND is_error = 0
	AND review_status = 'confirmed';

-- name: CountPayrollParentPaymentImportRowsAuditableNonError :one
SELECT COUNT(*)
FROM tbl_payroll_parent_payment_import_rows
WHERE import_id = ?
	AND is_error = 0
	AND review_status IN ('pending', 'confirmed');

-- name: ListPayrollParentPaymentImportRowsForConfirm :many
SELECT
	id,
	import_id,
	sort_order,
	tx_datetime,
	legal_name,
	amount,
	other_details,
	raw_line,
	is_complete,
	is_error,
	student_id,
	review_status,
	created_at,
	updated_at
FROM tbl_payroll_parent_payment_import_rows
WHERE import_id = ?
	AND review_status IN ('pending', 'confirmed')
ORDER BY sort_order ASC, id ASC;

-- name: InsertStudentParentPayment :one
INSERT INTO tbl_student_parent_payments (
	student_id,
	payroll_session_id,
	import_row_id,
	period_start,
	period_end,
	amount,
	currency,
	payer_legal_name,
	tx_datetime,
	other_details,
	recorded_by_teacher_id,
	received_at,
	created_at,
	updated_at
) VALUES (
	?,
	?,
	?,
	?,
	?,
	?,
	?,
	?,
	?,
	?,
	?,
	datetime('now'),
	datetime('now'),
	datetime('now')
)
RETURNING id;

-- name: CountStudentParentPaymentsForSession :one
SELECT COUNT(*)
FROM tbl_student_parent_payments
WHERE payroll_session_id = ?;

-- name: StudentParentPaymentExistsForImportRow :one
SELECT EXISTS(
	SELECT 1
	FROM tbl_student_parent_payments
	WHERE import_row_id = ?
);