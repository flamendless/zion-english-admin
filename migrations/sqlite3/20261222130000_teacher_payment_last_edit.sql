-- +goose Up
-- +goose StatementBegin
ALTER TABLE tbl_teacher_payments ADD COLUMN last_edit_reason TEXT NULL;
ALTER TABLE tbl_teacher_payments ADD COLUMN last_edited_at TEXT NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE tbl_teacher_payments DROP COLUMN last_edited_at;
ALTER TABLE tbl_teacher_payments DROP COLUMN last_edit_reason;
-- +goose StatementEnd