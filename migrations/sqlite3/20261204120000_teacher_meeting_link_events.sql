-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS tbl_teacher_meeting_link_events (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	teacher_id INTEGER NOT NULL REFERENCES tbl_teachers(id),
	scheduled_class_id INTEGER NOT NULL REFERENCES tbl_scheduled_classes(id) ON DELETE CASCADE,
	provider TEXT NOT NULL CHECK (provider IN ('zoom', 'google_calendar')),
	action TEXT NOT NULL CHECK (action IN ('click', 'open')),
	clicked_at TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE INDEX IF NOT EXISTS idx_teacher_meeting_link_events_teacher_clicked
	ON tbl_teacher_meeting_link_events(teacher_id, clicked_at DESC);

CREATE INDEX IF NOT EXISTS idx_teacher_meeting_link_events_class_clicked
	ON tbl_teacher_meeting_link_events(scheduled_class_id, clicked_at DESC);

CREATE INDEX IF NOT EXISTS idx_teacher_meeting_link_events_provider_action_clicked
	ON tbl_teacher_meeting_link_events(provider, action, clicked_at DESC);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS tbl_teacher_meeting_link_events;
-- +goose StatementEnd