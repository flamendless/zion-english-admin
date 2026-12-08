-- name: InsertTeacherActivityEvent :exec
INSERT INTO tbl_teacher_activity_events (
	teacher_id,
	event_type,
	page_path,
	element_kind,
	label,
	target_path,
	metadata
) VALUES (?, ?, ?, ?, ?, ?, ?);

-- name: CountTeacherActivityEventsFiltered :one
SELECT COUNT(*) AS count
FROM tbl_teacher_activity_events e
INNER JOIN tbl_teachers t ON t.id = e.teacher_id
WHERE t.deleted = 0
	AND (? = 0 OR e.teacher_id = ?)
	AND (? = '' OR e.event_type = ?)
	AND (
		? = ''
		OR e.page_path LIKE '%' || ? || '%'
	)
	AND (? = '' OR e.created_at >= ?)
	AND (? = '' OR e.created_at <= ?);

-- name: ListTeacherActivityEventsFiltered :many
SELECT
	e.id,
	e.teacher_id,
	e.event_type,
	e.page_path,
	e.element_kind,
	e.label,
	e.target_path,
	e.metadata,
	e.created_at,
	t.first_name AS teacher_first_name,
	t.middle_name AS teacher_middle_name,
	t.last_name AS teacher_last_name,
	t.assigned_color AS teacher_assigned_color,
	t.profile_picture AS teacher_profile_picture
FROM tbl_teacher_activity_events e
INNER JOIN tbl_teachers t ON t.id = e.teacher_id
WHERE t.deleted = 0
	AND (? = 0 OR e.teacher_id = ?)
	AND (? = '' OR e.event_type = ?)
	AND (
		? = ''
		OR e.page_path LIKE '%' || ? || '%'
	)
	AND (? = '' OR e.created_at >= ?)
	AND (? = '' OR e.created_at <= ?)
ORDER BY e.created_at DESC, e.id DESC
LIMIT ?
OFFSET ?;

-- name: SummaryTeacherActivityEventsFiltered :one
SELECT
	COUNT(*) AS total_events,
	COUNT(DISTINCT e.teacher_id) AS distinct_teachers,
	COALESCE(SUM(CASE WHEN e.event_type = 'page_view' THEN 1 ELSE 0 END), 0) AS page_views,
	COALESCE(SUM(CASE WHEN e.event_type = 'click' THEN 1 ELSE 0 END), 0) AS clicks
FROM tbl_teacher_activity_events e
INNER JOIN tbl_teachers t ON t.id = e.teacher_id
WHERE t.deleted = 0
	AND (? = 0 OR e.teacher_id = ?)
	AND (? = '' OR e.event_type = ?)
	AND (
		? = ''
		OR e.page_path LIKE '%' || ? || '%'
	)
	AND (? = '' OR e.created_at >= ?)
	AND (? = '' OR e.created_at <= ?);

-- name: AggregateTeacherActivityEventsByDay :many
SELECT
	date(e.created_at) AS day_label,
	e.event_type,
	COUNT(*) AS event_count
FROM tbl_teacher_activity_events e
INNER JOIN tbl_teachers t ON t.id = e.teacher_id
WHERE t.deleted = 0
	AND (? = 0 OR e.teacher_id = ?)
	AND (? = '' OR e.event_type = ?)
	AND (
		? = ''
		OR e.page_path LIKE '%' || ? || '%'
	)
	AND (? = '' OR e.created_at >= ?)
	AND (? = '' OR e.created_at <= ?)
GROUP BY date(e.created_at), e.event_type
ORDER BY day_label ASC, e.event_type ASC;