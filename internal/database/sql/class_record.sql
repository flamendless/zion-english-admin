-- name: InsertClassRecord :one
INSERT INTO tbl_class_records (student_id, teacher_id, date, start_time, end_time, duration_minutes, rate, currency, is_trial_class, status, reason, notes, recorded_by_role)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
RETURNING id;

-- name: GetClassRecordsByTeacherAndDateRange :many
SELECT cr.id, cr.student_id, cr.teacher_id, cr.date, cr.duration_minutes, cr.rate, cr.currency, cr.status, cr.reason, cr.notes, cr.created_at, cr.updated_at, cr.recorded_by_role,
	s.name as student_name,
	s.student_number as student_number,
	trim(t.first_name || CASE WHEN t.middle_name != '' THEN ' ' || t.middle_name ELSE '' END || CASE WHEN t.last_name != '' THEN ' ' || t.last_name ELSE '' END) as teacher_name
FROM tbl_class_records cr
JOIN tbl_students s ON cr.student_id = s.id
JOIN tbl_teachers t ON cr.teacher_id = t.id
WHERE cr.teacher_id = ? AND cr.date >= ? AND cr.date <= ?
	AND cr.deleted_at IS NULL
ORDER BY cr.created_at DESC;

-- name: GetTotalRateByTeacherAndDateRange :one
SELECT COALESCE(SUM(cr.rate), 0) as total_rate
FROM tbl_class_records cr
WHERE (? = 0 OR cr.teacher_id = ?) AND cr.date >= ? AND cr.date <= ?
	AND cr.status IN ('conducted', 'cancelled', 'rescheduled')
	AND cr.deleted_at IS NULL;

-- name: GetClassRecordByID :one
SELECT cr.id, cr.student_id, cr.teacher_id, cr.date, cr.start_time, cr.end_time, cr.duration_minutes, cr.rate, cr.currency, cr.is_trial_class, cr.status, cr.reason, cr.notes, cr.created_at, cr.updated_at, cr.recorded_by_role,
	s.name as student_name,
	s.student_number as student_number,
	s.legal_name as student_legal_name,
	s.nationality_id as student_nationality_id,
	s.assigned_color as student_assigned_color,
	s.is_test_seed as student_is_test_seed,
	trim(t.first_name || CASE WHEN t.middle_name != '' THEN ' ' || t.middle_name ELSE '' END || CASE WHEN t.last_name != '' THEN ' ' || t.last_name ELSE '' END) as teacher_name,
	t.first_name as teacher_first_name,
	t.middle_name as teacher_middle_name,
	t.last_name as teacher_last_name,
	t.assigned_color as teacher_assigned_color,
	t.profile_picture as teacher_profile_picture
FROM tbl_class_records cr
JOIN tbl_students s ON cr.student_id = s.id
JOIN tbl_teachers t ON cr.teacher_id = t.id
WHERE cr.id = ? AND cr.deleted_at IS NULL;

-- name: UpdateClassRecord :exec
UPDATE tbl_class_records
SET student_id = ?, teacher_id = ?, date = ?, start_time = ?, end_time = ?, duration_minutes = ?, rate = ?, currency = ?, is_trial_class = ?, status = ?, reason = ?, notes = ?, updated_at = datetime('now')
WHERE id = ? AND deleted_at IS NULL;

-- name: SoftDeleteClassRecord :exec
UPDATE tbl_class_records
SET reason = ?, deleted_at = datetime('now'), updated_at = datetime('now')
WHERE id = ? AND deleted_at IS NULL;

-- name: CountClassRecordDuplicate :one
SELECT COUNT(*) as count
FROM tbl_class_records
WHERE student_id = ? AND teacher_id = ? AND date = ?
	AND COALESCE(trim(start_time), '') = ?
	AND deleted_at IS NULL
	AND (? = 0 OR id != ?);

-- name: GetClassRecordDuplicate :one
SELECT
	cr.id,
	cr.date,
	cr.start_time,
	cr.end_time,
	cr.duration_minutes,
	cr.status,
	s.name as student_name,
	s.student_number as student_number,
	trim(t.first_name || CASE WHEN t.middle_name != '' THEN ' ' || t.middle_name ELSE '' END || CASE WHEN t.last_name != '' THEN ' ' || t.last_name ELSE '' END) as teacher_name
FROM tbl_class_records cr
JOIN tbl_students s ON cr.student_id = s.id
JOIN tbl_teachers t ON cr.teacher_id = t.id
WHERE cr.student_id = ? AND cr.teacher_id = ? AND cr.date = ?
	AND COALESCE(trim(cr.start_time), '') = ?
	AND cr.deleted_at IS NULL
	AND (? = 0 OR cr.id != ?)
LIMIT 1;

-- name: CountClassRecordsByTeacherAndDateRange :one
SELECT COUNT(*) as count
FROM tbl_class_records cr
WHERE cr.teacher_id = ? AND cr.date >= ? AND cr.date <= ?
	AND cr.deleted_at IS NULL;

-- name: CountClassRecordsFiltered :one
SELECT COUNT(*) as count
FROM tbl_class_records cr
JOIN tbl_students s ON cr.student_id = s.id
WHERE (? = 0 OR cr.teacher_id = ?) AND cr.date >= ? AND cr.date <= ?
	AND cr.deleted_at IS NULL
	AND (? = '' OR cr.status = ?)
	AND (
		? = ''
		OR s.name LIKE '%' || ? || '%'
		OR COALESCE(s.legal_name, '') LIKE '%' || ? || '%'
	)
	AND s.is_test_seed = 0;

-- name: GetClassRecordsFiltered :many
SELECT cr.id, cr.student_id, cr.teacher_id, cr.date, cr.start_time, cr.end_time, cr.duration_minutes, cr.rate, cr.currency, cr.status, cr.reason, cr.notes, cr.created_at, cr.updated_at, cr.recorded_by_role,
	s.name as student_name,
	s.student_number as student_number,
	trim(t.first_name || CASE WHEN t.middle_name != '' THEN ' ' || t.middle_name ELSE '' END || CASE WHEN t.last_name != '' THEN ' ' || t.last_name ELSE '' END) as teacher_name
FROM tbl_class_records cr
JOIN tbl_students s ON cr.student_id = s.id
JOIN tbl_teachers t ON cr.teacher_id = t.id
WHERE (? = 0 OR cr.teacher_id = ?) AND cr.date >= ? AND cr.date <= ?
	AND cr.deleted_at IS NULL
	AND (? = '' OR cr.status = ?)
	AND (
		? = ''
		OR s.name LIKE '%' || ? || '%'
		OR COALESCE(s.legal_name, '') LIKE '%' || ? || '%'
	)
	AND s.is_test_seed = 0
ORDER BY CASE WHEN cr.date = date('now', 'localtime') THEN 0 ELSE 1 END, cr.date DESC, cr.created_at DESC
LIMIT ? OFFSET ?;

-- name: CountClassesListFiltered :one
SELECT (
	SELECT COUNT(*) as count
	FROM tbl_class_records cr
	JOIN tbl_students s ON cr.student_id = s.id
	WHERE (? = 0 OR cr.teacher_id = ?) AND cr.date >= ? AND cr.date <= ?
		AND ((? = 'deleted' AND cr.deleted_at IS NOT NULL) OR (? != 'deleted' AND cr.deleted_at IS NULL))
		AND (? = '' OR (? != 'scheduled' AND ? != 'overdue'))
		AND (? = '' OR ? = 'deleted' OR cr.status = ?)
		AND (
		? = ''
		OR s.name LIKE '%' || ? || '%'
		OR COALESCE(s.legal_name, '') LIKE '%' || ? || '%'
	)
		AND (
			? = 'all'
			OR (? = 'only' AND s.is_test_seed = 1)
			OR (? = '' AND s.is_test_seed = 0)
		)
) + (
	SELECT COUNT(*) as count
	FROM tbl_scheduled_classes sc
	JOIN tbl_students s ON sc.student_id = s.id
	WHERE (? = 0 OR sc.teacher_id = ?) AND sc.scheduled_date >= ? AND sc.scheduled_date <= ?
		AND ((? = 'deleted' AND sc.deleted_at IS NOT NULL) OR (? != 'deleted' AND sc.deleted_at IS NULL AND sc.status = 'scheduled'))
		AND (? = '' OR ? = 'scheduled' OR ? = 'deleted' OR ? = 'overdue')
		AND (
			? != 'overdue'
			OR (
				CASE
					WHEN sc.start_time IS NOT NULL
						AND TRIM(sc.start_time) != ''
						AND sc.duration_minutes > 0
					THEN datetime(sc.scheduled_date || ' ' || sc.start_time, '+' || sc.duration_minutes || ' minutes')
					ELSE datetime(sc.scheduled_date || ' 23:59:59')
				END
			) < datetime(?)
		)
		AND (
		? = ''
		OR s.name LIKE '%' || ? || '%'
		OR COALESCE(s.legal_name, '') LIKE '%' || ? || '%'
	)
		AND (
			? = 'all'
			OR (? = 'only' AND s.is_test_seed = 1)
			OR (? = '' AND s.is_test_seed = 0)
		)
) AS count;

-- name: GetClassesListFiltered :many
SELECT * FROM (
	SELECT
		cr.id,
	'record' AS source,
	cr.student_id,
	cr.teacher_id,
	cr.date AS date,
	cr.start_time,
	cr.end_time,
	cr.duration_minutes,
		cr.rate,
		cr.currency,
		cr.is_trial_class,
		CAST(CASE WHEN cr.deleted_at IS NOT NULL THEN 'deleted' ELSE cr.status END AS TEXT) AS status,
	cr.reason,
	cr.notes,
	cr.created_at,
	s.name AS student_name,
	s.student_number AS student_number,
	s.legal_name AS student_legal_name,
	s.nationality_id AS student_nationality_id,
	s.assigned_color AS student_assigned_color,
	s.is_test_seed AS student_is_test_seed,
	trim(t.first_name || CASE WHEN t.middle_name != '' THEN ' ' || t.middle_name ELSE '' END || CASE WHEN t.last_name != '' THEN ' ' || t.last_name ELSE '' END) AS teacher_name,
	t.first_name AS teacher_first_name,
	t.middle_name AS teacher_middle_name,
	t.last_name AS teacher_last_name,
	t.assigned_color AS teacher_assigned_color,
	t.profile_picture AS teacher_profile_picture
	FROM tbl_class_records cr
	JOIN tbl_students s ON cr.student_id = s.id
	JOIN tbl_teachers t ON cr.teacher_id = t.id
	WHERE (? = 0 OR cr.teacher_id = ?) AND cr.date >= ? AND cr.date <= ?
		AND ((? = 'deleted' AND cr.deleted_at IS NOT NULL) OR (? != 'deleted' AND cr.deleted_at IS NULL))
		AND (? = '' OR (? != 'scheduled' AND ? != 'overdue'))
		AND (? = '' OR ? = 'deleted' OR cr.status = ?)
		AND (
		? = ''
		OR s.name LIKE '%' || ? || '%'
		OR COALESCE(s.legal_name, '') LIKE '%' || ? || '%'
	)
		AND (
			? = 'all'
			OR (? = 'only' AND s.is_test_seed = 1)
			OR (? = '' AND s.is_test_seed = 0)
		)

	UNION ALL

	SELECT
		sc.id,
	'scheduled' AS source,
	sc.student_id,
	sc.teacher_id,
	sc.scheduled_date AS date,
	sc.start_time,
	NULL AS end_time,
	sc.duration_minutes,
		sc.rate,
		sc.currency,
		sc.is_trial_class,
		CAST(CASE WHEN sc.deleted_at IS NOT NULL THEN 'deleted' ELSE sc.status END AS TEXT) AS status,
	sc.reason,
	NULL AS notes,
	sc.created_at,
	s.name AS student_name,
	s.student_number AS student_number,
	s.legal_name AS student_legal_name,
	s.nationality_id AS student_nationality_id,
	s.assigned_color AS student_assigned_color,
	s.is_test_seed AS student_is_test_seed,
	trim(t.first_name || CASE WHEN t.middle_name != '' THEN ' ' || t.middle_name ELSE '' END || CASE WHEN t.last_name != '' THEN ' ' || t.last_name ELSE '' END) AS teacher_name,
	t.first_name AS teacher_first_name,
	t.middle_name AS teacher_middle_name,
	t.last_name AS teacher_last_name,
	t.assigned_color AS teacher_assigned_color,
	t.profile_picture AS teacher_profile_picture
	FROM tbl_scheduled_classes sc
	JOIN tbl_students s ON sc.student_id = s.id
	JOIN tbl_teachers t ON sc.teacher_id = t.id
	WHERE (? = 0 OR sc.teacher_id = ?) AND sc.scheduled_date >= ? AND sc.scheduled_date <= ?
		AND ((? = 'deleted' AND sc.deleted_at IS NOT NULL) OR (? != 'deleted' AND sc.deleted_at IS NULL AND sc.status = 'scheduled'))
		AND (? = '' OR ? = 'scheduled' OR ? = 'deleted' OR ? = 'overdue')
		AND (
			? != 'overdue'
			OR (
				CASE
					WHEN sc.start_time IS NOT NULL
						AND TRIM(sc.start_time) != ''
						AND sc.duration_minutes > 0
					THEN datetime(sc.scheduled_date || ' ' || sc.start_time, '+' || sc.duration_minutes || ' minutes')
					ELSE datetime(sc.scheduled_date || ' 23:59:59')
				END
			) < datetime(?)
		)
		AND (
		? = ''
		OR s.name LIKE '%' || ? || '%'
		OR COALESCE(s.legal_name, '') LIKE '%' || ? || '%'
	)
		AND (
			? = 'all'
			OR (? = 'only' AND s.is_test_seed = 1)
			OR (? = '' AND s.is_test_seed = 0)
		)
) AS combined
ORDER BY CASE WHEN combined.date = date('now', 'localtime') THEN 0 ELSE 1 END, combined.date DESC, combined.start_time DESC, combined.created_at DESC
LIMIT ? OFFSET ?;

-- name: CountOverdueScheduledClassesByDateRange :one
SELECT COUNT(*) as count
FROM tbl_scheduled_classes sc
INNER JOIN tbl_students s ON s.id = sc.student_id
WHERE sc.deleted_at IS NULL
	AND sc.status = 'scheduled'
	AND (? = 0 OR sc.teacher_id = ?)
	AND sc.scheduled_date >= ?
	AND sc.scheduled_date <= ?
	AND (
		CASE
			WHEN sc.start_time IS NOT NULL
				AND TRIM(sc.start_time) != ''
				AND sc.duration_minutes > 0
			THEN datetime(sc.scheduled_date || ' ' || sc.start_time, '+' || sc.duration_minutes || ' minutes')
			ELSE datetime(sc.scheduled_date || ' 23:59:59')
		END
	) < datetime(?)
	AND s.is_test_seed = 0;

-- name: ListOverdueScheduledClassesByDateRange :many
SELECT
	sc.id,
	sc.scheduled_date,
	sc.start_time,
	sc.duration_minutes,
	s.name AS student_name,
	s.student_number AS student_number
FROM tbl_scheduled_classes sc
INNER JOIN tbl_students s ON s.id = sc.student_id
WHERE sc.deleted_at IS NULL
	AND sc.status = 'scheduled'
	AND (? = 0 OR sc.teacher_id = ?)
	AND sc.scheduled_date >= ?
	AND sc.scheduled_date <= ?
	AND (
		CASE
			WHEN sc.start_time IS NOT NULL
				AND TRIM(sc.start_time) != ''
				AND sc.duration_minutes > 0
			THEN datetime(sc.scheduled_date || ' ' || sc.start_time, '+' || sc.duration_minutes || ' minutes')
			ELSE datetime(sc.scheduled_date || ' 23:59:59')
		END
	) < datetime(?)
	AND s.is_test_seed = 0
ORDER BY sc.scheduled_date ASC, sc.start_time ASC
LIMIT ?;

-- name: CountClassRecordsByStatusAndDateRange :many
SELECT cr.status, COUNT(*) as count
FROM tbl_class_records cr
WHERE cr.date >= ? AND cr.date <= ?
	AND cr.deleted_at IS NULL
	AND (? = 0 OR cr.teacher_id = ?)
GROUP BY cr.status;

-- name: SumConductedRateByCurrencyAndDateRange :many
SELECT cr.currency, COALESCE(SUM(cr.rate), 0) as total_rate
FROM tbl_class_records cr
WHERE cr.date >= ? AND cr.date <= ?
	AND cr.status IN ('conducted', 'cancelled', 'rescheduled')
	AND cr.deleted_at IS NULL
	AND (? = 0 OR cr.teacher_id = ?)
GROUP BY cr.currency;

-- name: SumConductedParentRateByCurrencyAndDateRange :many
-- Parent bill per row: billing.EffectiveParentBillAmount (zero / half / full rules for cancelled/rescheduled).
SELECT
	s.parent_currency AS currency,
	COALESCE(SUM(
		CASE
			WHEN cr.status = 'conducted'
				AND cr.duration_minutes > 0
				AND t.rate_duration_minutes > 0
				THEN s.parent_rate * (cr.duration_minutes * 1.0 / t.rate_duration_minutes)
			WHEN cr.status IN ('cancelled', 'rescheduled') AND cr.rate = 0 THEN 0
			WHEN cr.status IN ('cancelled', 'rescheduled')
				AND cr.rate > 0
				AND t.rate_per_class > 0
				AND ABS(cr.rate - t.rate_per_class * 0.5) < 0.01
				THEN s.parent_rate * 0.5
			ELSE s.parent_rate
		END
	), 0) AS total_rate
FROM tbl_class_records cr
JOIN tbl_students s ON cr.student_id = s.id
JOIN tbl_teachers t ON cr.teacher_id = t.id
WHERE cr.date >= ? AND cr.date <= ?
	AND cr.status IN ('conducted', 'cancelled', 'rescheduled')
	AND cr.deleted_at IS NULL
	AND cr.is_trial_class = 0
	AND s.is_test_seed = 0
	AND s.parent_rate IS NOT NULL
	AND s.parent_currency IS NOT NULL
	AND s.parent_currency != ''
	AND (? = 0 OR cr.teacher_id = ?)
GROUP BY s.parent_currency;

-- name: GetMinClassRecordDateForTeacher :one
SELECT MIN(cr.date) AS min_date
FROM tbl_class_records cr
WHERE cr.deleted_at IS NULL
	AND cr.teacher_id = ?;
