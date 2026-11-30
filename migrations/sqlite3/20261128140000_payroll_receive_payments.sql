-- +goose Up
-- +goose StatementBegin
ALTER TABLE tbl_payroll_sessions ADD COLUMN receive_payments_status TEXT NOT NULL DEFAULT 'not_started' CHECK (receive_payments_status IN ('not_started', 'in_progress', 'completed'));

CREATE TABLE IF NOT EXISTS tbl_payroll_parent_payment_imports (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	session_id INTEGER NOT NULL REFERENCES tbl_payroll_sessions(id) ON DELETE CASCADE,
	raw_ocr_text TEXT NOT NULL DEFAULT '',
	ocr_failed INTEGER NOT NULL DEFAULT 0 CHECK (ocr_failed IN (0, 1)),
	ocr_error_msg TEXT NOT NULL DEFAULT '',
	created_by_teacher_id INTEGER NOT NULL REFERENCES tbl_teachers(id),
	created_at TEXT NOT NULL DEFAULT (datetime('now')),
	updated_at TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_payroll_parent_payment_imports_open_session
	ON tbl_payroll_parent_payment_imports(session_id);

CREATE TABLE IF NOT EXISTS tbl_payroll_parent_payment_import_rows (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	import_id INTEGER NOT NULL REFERENCES tbl_payroll_parent_payment_imports(id) ON DELETE CASCADE,
	sort_order INTEGER NOT NULL DEFAULT 0,
	tx_datetime TEXT NOT NULL DEFAULT '',
	legal_name TEXT NOT NULL DEFAULT '',
	amount REAL NOT NULL DEFAULT 0,
	other_details TEXT NOT NULL DEFAULT '',
	raw_line TEXT NOT NULL DEFAULT '',
	is_complete INTEGER NOT NULL DEFAULT 0 CHECK (is_complete IN (0, 1)),
	is_error INTEGER NOT NULL DEFAULT 0 CHECK (is_error IN (0, 1)),
	student_id INTEGER NULL REFERENCES tbl_students(id),
	review_status TEXT NOT NULL DEFAULT 'pending' CHECK (review_status IN ('pending', 'confirmed', 'discarded')),
	created_at TEXT NOT NULL DEFAULT (datetime('now')),
	updated_at TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE INDEX IF NOT EXISTS idx_payroll_parent_payment_import_rows_import
	ON tbl_payroll_parent_payment_import_rows(import_id);

CREATE TABLE IF NOT EXISTS tbl_student_parent_payments (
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

CREATE INDEX IF NOT EXISTS idx_student_parent_payments_session ON tbl_student_parent_payments(payroll_session_id);
CREATE INDEX IF NOT EXISTS idx_student_parent_payments_student ON tbl_student_parent_payments(student_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_student_parent_payments_student;
DROP INDEX IF EXISTS idx_student_parent_payments_session;
DROP TABLE IF EXISTS tbl_student_parent_payments;
DROP INDEX IF EXISTS idx_payroll_parent_payment_import_rows_import;
DROP TABLE IF EXISTS tbl_payroll_parent_payment_import_rows;
DROP INDEX IF EXISTS idx_payroll_parent_payment_imports_open_session;
DROP TABLE IF EXISTS tbl_payroll_parent_payment_imports;
-- SQLite does not support DROP COLUMN on older versions; recreate would be heavy — leave column for dev down.
-- +goose StatementEnd