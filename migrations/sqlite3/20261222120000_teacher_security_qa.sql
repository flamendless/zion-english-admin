-- +goose Up
-- +goose StatementBegin
ALTER TABLE tbl_teachers ADD COLUMN security_question TEXT NOT NULL DEFAULT '';
ALTER TABLE tbl_teachers ADD COLUMN security_answer_hash TEXT NOT NULL DEFAULT '';
ALTER TABLE tbl_teachers ADD COLUMN security_qa_campaign TEXT NOT NULL DEFAULT '';

INSERT INTO tbl_feature_flags (key, enabled, visible_roles, value_text, updated_at)
VALUES ('security_qa.collection', 0, '', '', datetime('now'))
ON CONFLICT(key) DO NOTHING;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM tbl_feature_flags WHERE key = 'security_qa.collection';
-- SQLite cannot DROP COLUMN in older versions; recreate would be heavy — leave columns on down.
-- +goose StatementEnd