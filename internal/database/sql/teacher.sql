-- name: InsertTeacher :exec
INSERT INTO tbl_teachers (first_name, middle_name, last_name, birthdate, address, joining_date, mobile_number, email, certifications, assigned_color, rate_per_class, rate_duration_minutes, currency, drive_url, sex, password, status)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: GetTeacherCountByEmail :one
SELECT COUNT(*) as count FROM tbl_teachers WHERE email = ? AND deleted = 0;

-- name: GetTeacherCountByEmailExcludingID :one
SELECT COUNT(*) as count FROM tbl_teachers WHERE email = ? AND id != ? AND deleted = 0;

-- name: GetTeacherCountByMobile :one
SELECT COUNT(*) as count FROM tbl_teachers WHERE mobile_number = ? AND deleted = 0;

-- name: GetTeacherCountByMobileExcludingID :one
SELECT COUNT(*) as count FROM tbl_teachers WHERE mobile_number = ? AND id != ? AND deleted = 0;

-- name: GetTeacherByEmail :one
SELECT id, first_name, middle_name, last_name, email, password, status FROM tbl_teachers WHERE email = ? AND deleted = 0;

-- name: GetTeacherByMobile :one
SELECT id, first_name, middle_name, last_name, email, password, status FROM tbl_teachers WHERE mobile_number = ? AND deleted = 0;

-- name: GetAllTeachers :many
SELECT id, first_name, middle_name, last_name, birthdate, address, joining_date, mobile_number, email, certifications, assigned_color, rate_per_class, rate_duration_minutes, currency, drive_url, sex, password, template, created_at, updated_at, status
FROM tbl_teachers
WHERE deleted = 0
ORDER BY CASE WHEN deleted = 1 THEN 2 WHEN status = 'pending' THEN 0 ELSE 1 END, last_name ASC, first_name ASC, middle_name ASC;

-- name: GetApprovedTeachers :many
SELECT id, first_name, middle_name, last_name, birthdate, address, joining_date, mobile_number, email, certifications, assigned_color, rate_per_class, rate_duration_minutes, currency, drive_url, sex, password, template, created_at, updated_at, status
FROM tbl_teachers
WHERE status = 'approved' AND deleted = 0
	AND NOT EXISTS (
		SELECT 1 FROM tbl_teacher_roles tr
		WHERE tr.teacher_id = tbl_teachers.id AND tr.role = 'tester'
	)
ORDER BY last_name ASC, first_name ASC, middle_name ASC;

-- name: SearchApprovedTeachersByName :many
SELECT id, first_name, middle_name, last_name, drive_url, rate_per_class, template
FROM tbl_teachers
WHERE status = 'approved' AND deleted = 0
	AND NOT EXISTS (
		SELECT 1 FROM tbl_teacher_roles tr
		WHERE tr.teacher_id = tbl_teachers.id AND tr.role = 'tester'
	)
	AND (
		trim(first_name || CASE WHEN middle_name != '' THEN ' ' || middle_name ELSE '' END || CASE WHEN last_name != '' THEN ' ' || last_name ELSE '' END) LIKE '%' || ? || '%'
		OR first_name LIKE '%' || ? || '%'
		OR last_name LIKE '%' || ? || '%'
	)
ORDER BY last_name ASC, first_name ASC, middle_name ASC
LIMIT 10;

-- name: SearchApprovedTeachersByFirstAndLast :many
SELECT id, first_name, middle_name, last_name, drive_url, rate_per_class, template
FROM tbl_teachers
WHERE status = 'approved' AND deleted = 0
	AND NOT EXISTS (
		SELECT 1 FROM tbl_teacher_roles tr
		WHERE tr.teacher_id = tbl_teachers.id AND tr.role = 'tester'
	)
	AND first_name LIKE '%' || ? || '%'
	AND last_name LIKE '%' || ? || '%'
ORDER BY last_name ASC, first_name ASC, middle_name ASC
LIMIT 10;

-- name: ApproveTeacher :exec
UPDATE tbl_teachers SET status = 'approved', updated_at = CURRENT_TIMESTAMP WHERE id = ? AND status = 'pending' AND deleted = 0;

-- name: UnapproveTeacher :exec
UPDATE tbl_teachers SET status = 'pending', updated_at = CURRENT_TIMESTAMP WHERE id = ? AND status = 'approved' AND deleted = 0;

-- name: SoftDeleteTeacher :exec
UPDATE tbl_teachers SET deleted = 1, deleted_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP WHERE id = ? AND status = 'pending' AND deleted = 0;

-- name: GetTeacherByID :one
SELECT id, template, status FROM tbl_teachers WHERE id = ?;

-- name: GetTeacherFullByID :one
SELECT id, first_name, middle_name, last_name, birthdate, address, joining_date, mobile_number, email, certifications, assigned_color, rate_per_class, rate_duration_minutes, currency, drive_url, sex, password, template, created_at, updated_at, status, deleted, resigned_at, resigned_reason
FROM tbl_teachers
WHERE id = ?;

-- name: UpdateTeacherTemplate :exec
UPDATE tbl_teachers SET template = ? WHERE id = ?;

-- name: UpdateTeacherPassword :exec
UPDATE tbl_teachers SET password = ?, password_changed_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP WHERE id = ?;

-- name: GetTeacherProfileByID :one
SELECT id, first_name, middle_name, last_name, birthdate, address, joining_date, mobile_number, email, certifications, assigned_color, rate_per_class, rate_duration_minutes, currency, drive_url, sex, template, status, profile_picture, password_changed_at, mobile_changed_at, security_qa_changed_at, created_at, updated_at, resigned_at, resigned_reason
FROM tbl_teachers
WHERE id = ?;

-- name: GetTeacherPasswordByID :one
SELECT password FROM tbl_teachers WHERE id = ?;

-- name: GetTeacherSecurityQAByID :one
SELECT security_question, security_answer_hash, security_qa_campaign
FROM tbl_teachers
WHERE id = ? AND deleted = 0;

-- name: GetTeacherSecurityQAByEmail :one
SELECT id, status, security_question, security_answer_hash, security_qa_campaign
FROM tbl_teachers
WHERE email = ? AND deleted = 0;

-- name: UpdateTeacherSecurityQA :exec
UPDATE tbl_teachers
SET security_question = ?, security_answer_hash = ?, security_qa_campaign = ?, security_qa_changed_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP
WHERE id = ?;

-- name: ClearTeacherSecurityQA :exec
UPDATE tbl_teachers
SET
	security_question = '',
	security_answer_hash = '',
	security_qa_campaign = '',
	security_qa_changed_at = NULL,
	updated_at = CURRENT_TIMESTAMP
WHERE id = ?
	AND deleted = 0;

-- name: UpdateTeacherMobile :exec
UPDATE tbl_teachers SET mobile_number = ?, mobile_changed_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP WHERE id = ?;

-- name: UpdateTeacherNames :exec
UPDATE tbl_teachers
SET first_name = ?, middle_name = ?, last_name = ?, updated_at = CURRENT_TIMESTAMP
WHERE id = ?;

-- name: UpdateTeacherProfilePicture :exec
UPDATE tbl_teachers SET profile_picture = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?;

-- name: UpdateTeacherBySuperuser :exec
UPDATE tbl_teachers
SET first_name = ?, middle_name = ?, last_name = ?, birthdate = ?, address = ?, joining_date = ?,
	mobile_number = ?, email = ?, certifications = ?, assigned_color = ?, rate_per_class = ?, rate_duration_minutes = ?, currency = ?,
	drive_url = ?, sex = ?, template = ?, updated_at = datetime('now')
WHERE id = ?;

-- name: UpdateTeacherStatus :exec
UPDATE tbl_teachers
SET status = ?, resigned_at = ?, resigned_reason = ?, updated_at = datetime('now')
WHERE id = ?;

-- name: CountTeachersFiltered :one
SELECT COUNT(*) as count
FROM tbl_teachers
WHERE (? = '' OR trim(first_name || CASE WHEN middle_name != '' THEN ' ' || middle_name ELSE '' END || CASE WHEN last_name != '' THEN ' ' || last_name ELSE '' END) LIKE '%' || ? || '%' OR email LIKE '%' || ? || '%')
	AND (
	(? = 'deleted' AND deleted = 1)
	OR (deleted = 0 AND (
		? = ''
		OR (? != 'deleted' AND ? != '' AND tbl_teachers.status = ?)
	))
	)
	AND (
	? = ''
	OR (
		? = 'none'
		AND NOT EXISTS (
			SELECT 1 FROM tbl_teacher_documents d
			WHERE d.teacher_id = tbl_teachers.id AND d.type = 'document'
		)
	)
	OR (
		? = 'missing_valid'
		AND COALESCE((
			SELECT d.status FROM tbl_teacher_documents d
			WHERE d.teacher_id = tbl_teachers.id AND d.type = 'document'
			ORDER BY d.uploaded_at DESC
			LIMIT 1
		), '') != 'approved'
	)
	OR (
		? != ''
		AND ? != 'none'
		AND ? != 'missing_valid'
		AND (
			SELECT d.status FROM tbl_teacher_documents d
			WHERE d.teacher_id = tbl_teachers.id AND d.type = 'document'
			ORDER BY d.uploaded_at DESC
			LIMIT 1
		) = ?
	)
	)
	AND (
	? = ''
	OR (
		? = 'none'
		AND NOT EXISTS (
			SELECT 1 FROM tbl_teacher_documents d
			WHERE d.teacher_id = tbl_teachers.id AND d.type = 'resume'
		)
	)
	OR (
		? != ''
		AND ? != 'none'
		AND (
			SELECT d.status FROM tbl_teacher_documents d
			WHERE d.teacher_id = tbl_teachers.id AND d.type = 'resume'
			ORDER BY d.uploaded_at DESC
			LIMIT 1
		) = ?
	)
	)
	AND (
	(? = 0 AND ? = 0)
	OR (? = 1 AND EXISTS (
		SELECT 1 FROM tbl_teacher_meeting_accounts m
		WHERE m.teacher_id = tbl_teachers.id AND m.service = 'zoom'
	))
	OR (? = 1 AND EXISTS (
		SELECT 1 FROM tbl_teacher_meeting_accounts m
		WHERE m.teacher_id = tbl_teachers.id AND m.service = 'google_calendar'
	))
	)
	AND (
	? = ''
	OR (
		? = 'missing_zoom'
		AND NOT EXISTS (
			SELECT 1 FROM tbl_teacher_meeting_accounts m
			WHERE m.teacher_id = tbl_teachers.id AND m.service = 'zoom'
		)
	)
	OR (
		? = 'missing_google'
		AND NOT EXISTS (
			SELECT 1 FROM tbl_teacher_meeting_accounts m
			WHERE m.teacher_id = tbl_teachers.id AND m.service = 'google_calendar'
		)
	)
	OR (
		? = 'missing_both'
		AND NOT EXISTS (
			SELECT 1 FROM tbl_teacher_meeting_accounts m
			WHERE m.teacher_id = tbl_teachers.id AND m.service = 'zoom'
		)
		AND NOT EXISTS (
			SELECT 1 FROM tbl_teacher_meeting_accounts m
			WHERE m.teacher_id = tbl_teachers.id AND m.service = 'google_calendar'
		)
	)
	)
	AND (
	? = ''
	OR (
		? = 'missing'
		AND TRIM(COALESCE(tbl_teachers.profile_picture, '')) = ''
	)
	);

-- name: GetTeachersFiltered :many
SELECT id, first_name, middle_name, last_name, birthdate, address, joining_date, mobile_number, email, certifications, assigned_color, rate_per_class, rate_duration_minutes, currency, drive_url, sex, password, template, created_at, updated_at, status, deleted, deleted_at, profile_picture
FROM tbl_teachers
WHERE (? = '' OR trim(first_name || CASE WHEN middle_name != '' THEN ' ' || middle_name ELSE '' END || CASE WHEN last_name != '' THEN ' ' || last_name ELSE '' END) LIKE '%' || ? || '%' OR email LIKE '%' || ? || '%')
	AND (
	(? = 'deleted' AND deleted = 1)
	OR (deleted = 0 AND (
		? = ''
		OR (? != 'deleted' AND ? != '' AND tbl_teachers.status = ?)
	))
	)
	AND (
	? = ''
	OR (
		? = 'none'
		AND NOT EXISTS (
			SELECT 1 FROM tbl_teacher_documents d
			WHERE d.teacher_id = tbl_teachers.id AND d.type = 'document'
		)
	)
	OR (
		? = 'missing_valid'
		AND COALESCE((
			SELECT d.status FROM tbl_teacher_documents d
			WHERE d.teacher_id = tbl_teachers.id AND d.type = 'document'
			ORDER BY d.uploaded_at DESC
			LIMIT 1
		), '') != 'approved'
	)
	OR (
		? != ''
		AND ? != 'none'
		AND ? != 'missing_valid'
		AND (
			SELECT d.status FROM tbl_teacher_documents d
			WHERE d.teacher_id = tbl_teachers.id AND d.type = 'document'
			ORDER BY d.uploaded_at DESC
			LIMIT 1
		) = ?
	)
	)
	AND (
	? = ''
	OR (
		? = 'none'
		AND NOT EXISTS (
			SELECT 1 FROM tbl_teacher_documents d
			WHERE d.teacher_id = tbl_teachers.id AND d.type = 'resume'
		)
	)
	OR (
		? != ''
		AND ? != 'none'
		AND (
			SELECT d.status FROM tbl_teacher_documents d
			WHERE d.teacher_id = tbl_teachers.id AND d.type = 'resume'
			ORDER BY d.uploaded_at DESC
			LIMIT 1
		) = ?
	)
	)
	AND (
	(? = 0 AND ? = 0)
	OR (? = 1 AND EXISTS (
		SELECT 1 FROM tbl_teacher_meeting_accounts m
		WHERE m.teacher_id = tbl_teachers.id AND m.service = 'zoom'
	))
	OR (? = 1 AND EXISTS (
		SELECT 1 FROM tbl_teacher_meeting_accounts m
		WHERE m.teacher_id = tbl_teachers.id AND m.service = 'google_calendar'
	))
	)
	AND (
	? = ''
	OR (
		? = 'missing_zoom'
		AND NOT EXISTS (
			SELECT 1 FROM tbl_teacher_meeting_accounts m
			WHERE m.teacher_id = tbl_teachers.id AND m.service = 'zoom'
		)
	)
	OR (
		? = 'missing_google'
		AND NOT EXISTS (
			SELECT 1 FROM tbl_teacher_meeting_accounts m
			WHERE m.teacher_id = tbl_teachers.id AND m.service = 'google_calendar'
		)
	)
	OR (
		? = 'missing_both'
		AND NOT EXISTS (
			SELECT 1 FROM tbl_teacher_meeting_accounts m
			WHERE m.teacher_id = tbl_teachers.id AND m.service = 'zoom'
		)
		AND NOT EXISTS (
			SELECT 1 FROM tbl_teacher_meeting_accounts m
			WHERE m.teacher_id = tbl_teachers.id AND m.service = 'google_calendar'
		)
	)
	)
	AND (
	? = ''
	OR (
		? = 'missing'
		AND TRIM(COALESCE(tbl_teachers.profile_picture, '')) = ''
	)
	)
ORDER BY CASE WHEN deleted = 1 THEN 2 WHEN tbl_teachers.status = 'pending' THEN 0 ELSE 1 END, last_name ASC, first_name ASC, middle_name ASC
LIMIT ? OFFSET ?;

-- name: CountTeachersByStatus :one
SELECT COUNT(*) as count FROM tbl_teachers WHERE status = ? AND deleted = 0;

-- name: GetTeacherStatusesByIDs :many
SELECT id, status
FROM tbl_teachers
WHERE id IN (sqlc.slice('teacher_ids'));
