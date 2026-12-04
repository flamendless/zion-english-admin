-- name: InsertTeacherMeetingLinkEvent :exec
INSERT INTO tbl_teacher_meeting_link_events (
	teacher_id,
	scheduled_class_id,
	provider,
	action
) VALUES (?, ?, ?, ?);

-- name: CountTeacherMeetingLinkEventsFiltered :one
SELECT COUNT(*) AS count
FROM tbl_teacher_meeting_link_events e
WHERE (? = 0 OR e.teacher_id = ?)
	AND (? = '' OR e.provider = ?)
	AND (? = '' OR e.action = ?)
	AND (? = '' OR e.clicked_at >= ?)
	AND (? = '' OR e.clicked_at <= ?);

-- name: ListTeacherMeetingLinkEventsFiltered :many
SELECT
	e.id,
	e.teacher_id,
	e.scheduled_class_id,
	e.provider,
	e.action,
	e.clicked_at,
	t.first_name AS teacher_first_name,
	t.middle_name AS teacher_middle_name,
	t.last_name AS teacher_last_name,
	t.assigned_color AS teacher_assigned_color,
	t.profile_picture AS teacher_profile_picture,
	sc.scheduled_date,
	sc.start_time,
	s.name AS student_name,
	s.student_number AS student_number
FROM tbl_teacher_meeting_link_events e
INNER JOIN tbl_teachers t ON t.id = e.teacher_id
INNER JOIN tbl_scheduled_classes sc ON sc.id = e.scheduled_class_id
INNER JOIN tbl_students s ON s.id = sc.student_id
WHERE (? = 0 OR e.teacher_id = ?)
	AND (? = '' OR e.provider = ?)
	AND (? = '' OR e.action = ?)
	AND (? = '' OR e.clicked_at >= ?)
	AND (? = '' OR e.clicked_at <= ?)
	AND t.deleted = 0
ORDER BY e.clicked_at DESC, e.id DESC
LIMIT ?
OFFSET ?;