-- +goose Up
-- +goose StatementBegin
PRAGMA foreign_keys=OFF;

CREATE TABLE tbl_student_parent_payments_reopen (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	student_id INTEGER NOT NULL REFERENCES tbl_students(id),
	payroll_session_id INTEGER NOT NULL REFERENCES tbl_payroll_sessions(id),
	import_row_id INTEGER NULL REFERENCES tbl_payroll_parent_payment_import_rows(id) ON DELETE SET NULL,
	period_start TEXT NOT NULL,
	period_end TEXT NOT NULL,
	amount REAL NOT NULL CHECK (amount > 0),
	currency TEXT NOT NULL CHECK (currency IN ('KRW', 'CAD', 'YEN', 'PHP')),
	payer_legal_name TEXT NOT NULL,
	tx_datetime TEXT NOT NULL DEFAULT '',
	other_details TEXT NOT NULL DEFAULT '',
	recorded_by_teacher_id INTEGER NOT NULL REFERENCES tbl_teachers(id),
	received_at TEXT NOT NULL DEFAULT (datetime('now')),
	created_at TEXT NOT NULL DEFAULT (datetime('now')),
	updated_at TEXT NOT NULL DEFAULT (datetime('now'))
);

INSERT INTO tbl_student_parent_payments_reopen (
	id,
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
)
SELECT
	id,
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
FROM tbl_student_parent_payments;

DROP TABLE tbl_student_parent_payments;
ALTER TABLE tbl_student_parent_payments_reopen RENAME TO tbl_student_parent_payments;

CREATE INDEX IF NOT EXISTS idx_student_parent_payments_session ON tbl_student_parent_payments(payroll_session_id);
CREATE INDEX IF NOT EXISTS idx_student_parent_payments_student ON tbl_student_parent_payments(student_id);
CREATE UNIQUE INDEX IF NOT EXISTS idx_student_parent_payments_import_row
	ON tbl_student_parent_payments(import_row_id)
	WHERE import_row_id IS NOT NULL;

PRAGMA foreign_keys=ON;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
PRAGMA foreign_keys=OFF;

CREATE TABLE tbl_student_parent_payments_legacy (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	student_id INTEGER NOT NULL REFERENCES tbl_students(id),
	payroll_session_id INTEGER NOT NULL REFERENCES tbl_payroll_sessions(id),
	import_row_id INTEGER NOT NULL UNIQUE REFERENCES tbl_payroll_parent_payment_import_rows(id),
	period_start TEXT NOT NULL,
	period_end TEXT NOT NULL,
	amount REAL NOT NULL CHECK (amount > 0),
	currency TEXT NOT NULL CHECK (currency IN ('KRW', 'CAD', 'YEN', 'PHP')),
	payer_legal_name TEXT NOT NULL,
	tx_datetime TEXT NOT NULL DEFAULT '',
	other_details TEXT NOT NULL DEFAULT '',
	recorded_by_teacher_id INTEGER NOT NULL REFERENCES tbl_teachers(id),
	received_at TEXT NOT NULL DEFAULT (datetime('now')),
	created_at TEXT NOT NULL DEFAULT (datetime('now')),
	updated_at TEXT NOT NULL DEFAULT (datetime('now'))
);

INSERT INTO tbl_student_parent_payments_legacy (
	id,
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
)
SELECT
	id,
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
FROM tbl_student_parent_payments
WHERE import_row_id IS NOT NULL;

DROP TABLE tbl_student_parent_payments;
ALTER TABLE tbl_student_parent_payments_legacy RENAME TO tbl_student_parent_payments;

CREATE INDEX IF NOT EXISTS idx_student_parent_payments_session ON tbl_student_parent_payments(payroll_session_id);
CREATE INDEX IF NOT EXISTS idx_student_parent_payments_student ON tbl_student_parent_payments(student_id);

PRAGMA foreign_keys=ON;
-- +goose StatementEnd