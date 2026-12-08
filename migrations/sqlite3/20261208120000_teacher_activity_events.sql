-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS tbl_teacher_activity_events (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	teacher_id INTEGER NOT NULL REFERENCES tbl_teachers(id),
	event_type TEXT NOT NULL CHECK (event_type IN ('page_view', 'click')),
	page_path TEXT NOT NULL,
	element_kind TEXT CHECK (
		element_kind IS NULL
		OR element_kind IN ('icon_action', 'nav', 'button', 'link')
	),
	label TEXT NOT NULL,
	target_path TEXT,
	metadata TEXT,
	created_at TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE INDEX IF NOT EXISTS idx_teacher_activity_events_teacher_created
	ON tbl_teacher_activity_events(teacher_id, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_teacher_activity_events_type_created
	ON tbl_teacher_activity_events(event_type, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_teacher_activity_events_page_created
	ON tbl_teacher_activity_events(page_path, created_at DESC);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS tbl_teacher_activity_events;
-- +goose StatementEnd