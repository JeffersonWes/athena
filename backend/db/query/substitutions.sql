-- name: CreateSubstitution :one
INSERT INTO substitutions (period_id, absent_teacher_id, substitute_teacher_id, substitution_date) 
VALUES ($1, $2, $3, $4) RETURNING *;

-- name: GetSubstitution :one
SELECT * FROM substitutions WHERE id = $1 AND is_deleted = false LIMIT 1;

-- name: ListSubstitutions :many
SELECT * FROM substitutions
WHERE is_deleted = false
ORDER BY substitution_date DESC, period_id
LIMIT $1 OFFSET $2;

-- name: GetActiveSubstitutionsBySectionAndDay :many
SELECT s.*, p.period_number, sub.name as subject_name, 
       absent.full_name as absent_teacher_name, substitute.full_name as substitute_teacher_name
FROM substitutions s
JOIN periods p ON s.period_id = p.id
JOIN subjects sub ON p.subject_id = sub.id
JOIN users absent ON s.absent_teacher_id = absent.id
JOIN users substitute ON s.substitute_teacher_id = substitute.id
WHERE p.section_id = $1 AND p.day_order_id = $2 AND s.substitution_date = CURRENT_DATE
  AND s.is_deleted = false AND p.is_deleted = false AND sub.is_deleted = false
  AND absent.is_deleted = false AND substitute.is_deleted = false
ORDER BY p.period_number;

-- name: ListSubstitutionsByDate :many
SELECT * FROM substitutions
WHERE substitution_date = $1 AND is_deleted = false
ORDER BY period_id
LIMIT $2 OFFSET $3;

-- name: ListSubstitutionsByTeacher :many
SELECT * FROM substitutions
WHERE (absent_teacher_id = $1 OR substitute_teacher_id = $1) AND is_deleted = false
ORDER BY substitution_date DESC
LIMIT $2 OFFSET $3;

-- name: GetSubstitutionForUpdate :one
SELECT * FROM substitutions 
WHERE id = $1 AND is_deleted = false
FOR UPDATE;

-- name: UpdateSubstitution :one
UPDATE substitutions
SET period_id = $2, absent_teacher_id = $3, substitute_teacher_id = $4, substitution_date = $5
WHERE id = $1 AND is_deleted = false
RETURNING *;

-- name: DeleteSubstitution :exec
UPDATE substitutions
SET is_deleted = true, updated_at = NOW()
WHERE id = $1;

-- name: CountSubstitutions :one
SELECT COUNT(*) FROM substitutions WHERE is_deleted = false;

-- name: GetActiveSubstitutionsToday :many
SELECT s.*, p.period_number, p.section_id, p.day_order_id, sub.name as subject_name, 
       absent.full_name as absent_teacher_name, substitute.full_name as substitute_teacher_name,
       sec.name as section_name, dept.name as department_name
FROM substitutions s
JOIN periods p ON s.period_id = p.id
JOIN subjects sub ON p.subject_id = sub.id
JOIN users absent ON s.absent_teacher_id = absent.id
JOIN users substitute ON s.substitute_teacher_id = substitute.id
JOIN sections sec ON p.section_id = sec.id
JOIN departments dept ON sec.department_id = dept.id
WHERE s.substitution_date = CURRENT_DATE AND s.is_deleted = false AND p.is_deleted = false
  AND sub.is_deleted = false AND absent.is_deleted = false AND substitute.is_deleted = false
  AND sec.is_deleted = false AND dept.is_deleted = false
ORDER BY p.period_number;

-- name: GetMyActiveSubstitutionsAsTeacher :many
SELECT s.*, p.period_number, p.section_id, p.day_order_id, sub.name as subject_name, 
       absent.full_name as absent_teacher_name, substitute.full_name as substitute_teacher_name,
       sec.name as section_name, dept.name as department_name
FROM substitutions s
JOIN periods p ON s.period_id = p.id
JOIN subjects sub ON p.subject_id = sub.id
JOIN users absent ON s.absent_teacher_id = absent.id
JOIN users substitute ON s.substitute_teacher_id = substitute.id
JOIN sections sec ON p.section_id = sec.id
JOIN departments dept ON sec.department_id = dept.id
WHERE s.substitution_date = CURRENT_DATE 
AND (s.absent_teacher_id = $1 OR s.substitute_teacher_id = $1)
AND s.is_deleted = false AND p.is_deleted = false AND sub.is_deleted = false
AND absent.is_deleted = false AND substitute.is_deleted = false
AND sec.is_deleted = false AND dept.is_deleted = false
ORDER BY p.period_number;

-- name: GetMyActiveSubstitutionsAsStudent :many
SELECT s.*, p.period_number, p.section_id, p.day_order_id, sub.name as subject_name, 
       absent.full_name as absent_teacher_name, substitute.full_name as substitute_teacher_name,
       sec.name as section_name, dept.name as department_name
FROM substitutions s
JOIN periods p ON s.period_id = p.id
JOIN subjects sub ON p.subject_id = sub.id
JOIN users absent ON s.absent_teacher_id = absent.id
JOIN users substitute ON s.substitute_teacher_id = substitute.id
JOIN sections sec ON p.section_id = sec.id
JOIN departments dept ON sec.department_id = dept.id
WHERE s.substitution_date = CURRENT_DATE 
AND p.section_id = $1
AND s.is_deleted = false AND p.is_deleted = false AND sub.is_deleted = false
AND absent.is_deleted = false AND substitute.is_deleted = false
AND sec.is_deleted = false AND dept.is_deleted = false
ORDER BY p.period_number;

-- name: ApproveSubstitution :one
UPDATE substitutions
SET status = 'approved',
    approved_by = $2,
    status_updated_at = NOW(),
    updated_at = NOW()
WHERE id = $1 AND is_deleted = false
RETURNING *;

-- name: RejectSubstitution :one
UPDATE substitutions
SET status = 'rejected',
    rejected_by = $2,
    rejection_reason = $3,
    status_updated_at = NOW(),
    updated_at = NOW()
WHERE id = $1 AND is_deleted = false
RETURNING *;

-- name: GetSubstitutionsByStatus :many
SELECT * FROM substitutions
WHERE status = $1 AND is_deleted = false
ORDER BY substitution_date DESC, created_at DESC
LIMIT $2 OFFSET $3;

-- name: CountSubstitutionsByStatus :one
SELECT COUNT(*) FROM substitutions
WHERE status = $1 AND is_deleted = false;
