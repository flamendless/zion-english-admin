-- +goose Up
ALTER TABLE tbl_teachers ADD COLUMN security_qa_changed_at DATETIME;

-- +goose Down
ALTER TABLE tbl_teachers DROP COLUMN security_qa_changed_at;