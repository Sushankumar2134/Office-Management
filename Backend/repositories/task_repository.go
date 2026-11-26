package repositories

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"strings"

	"Officemanagement/backend/models"
)

var createTaskQuery = `
INSERT INTO tasks (
    title,
    description,
    assigned_by,
    assigned_to,
    department_id,
    priority,
    status,
    start_date,
    due_date
)
VALUES (
    $1, $2, $3, $4,
    NULLIF($5, '')::uuid,
    $6, $7,
    NULLIF($8, '')::date,
    NULLIF($9, '')::date
)
RETURNING id;
`

var getTasksQuery = `
SELECT
    t.id,
    t.title,
    COALESCE(t.description, ''),
    COALESCE(t.assigned_by::text, ''),
    COALESCE(t.assigned_to::text, ''),
    COALESCE(t.department_id::text, ''),
    t.priority,
    t.status,
    COALESCE(t.start_date::text, ''),
    COALESCE(t.due_date::text, ''),
    COALESCE(t.completed_at::text, ''),
    COALESCE(t.created_at::text, ''),
    COALESCE(t.updated_at::text, ''),
    u.username AS assigned_by_username,
    e.full_name AS assigned_to_full_name
FROM tasks t
LEFT JOIN users u ON t.assigned_by = u.id
LEFT JOIN employees e ON t.assigned_to = e.id
WHERE ($1::varchar IS NULL OR t.status = $1::varchar);
`
var getTaskByIDQuery = `
SELECT
    t.id,
    t.title,
    COALESCE(t.description, ''),
    COALESCE(t.assigned_by::text, ''),
    COALESCE(t.assigned_to::text, ''),
    COALESCE(t.department_id::text, ''),
    t.priority,
    t.status,
    COALESCE(t.start_date::text, ''),
    COALESCE(t.due_date::text, ''),
    COALESCE(t.completed_at::text, ''),
    COALESCE(t.created_at::text, ''),
    COALESCE(t.updated_at::text, ''),
    u.username AS assigned_by_username,
    e.full_name AS assigned_to_full_name
FROM tasks t
LEFT JOIN users u ON t.assigned_by = u.id
LEFT JOIN employees e ON t.assigned_to = e.id
WHERE t.id = $1;
`
var updateTaskQuery = `
UPDATE tasks
SET title = $2,
    description = $3,
    assigned_to = $4,
    department_id = NULLIF($5, '')::uuid,
    priority = $6,
    status = $7::varchar,
    start_date = NULLIF($8, '')::date,
    due_date = NULLIF($9, '')::date,
    updated_at = CURRENT_TIMESTAMP,
    completed_at = CASE
        WHEN $7::varchar = 'COMPLETED'
        AND (completed_at IS NULL OR status != 'COMPLETED')
        THEN CURRENT_TIMESTAMP
        WHEN $7::varchar = 'COMPLETED' THEN completed_at
        ELSE NULL
    END
WHERE id = $1;
`
var deleteTaskQuery = `
DELETE FROM tasks
WHERE id = $1;

`

var getTaskSummaryQuery = `
SELECT
    COUNT(*) FILTER (WHERE LOWER(status) = 'todo') AS pending,
    COUNT(*) FILTER (WHERE LOWER(status) = 'in_progress') AS in_progress,
    COUNT(*) FILTER (WHERE LOWER(status) = 'review') AS review,
    COUNT(*) FILTER (WHERE LOWER(status) = 'completed') AS completed
FROM tasks;
`

var checkTaskExistsQuery = `
SELECT EXISTS(SELECT 1 FROM tasks WHERE id = $1);

`

var checkAssignedToEmployeeQuery = `
SELECT EXISTS(
    SELECT 1 FROM employees e
    JOIN users u ON e.user_id = u.id
  	WHERE e.id = $1
    AND LOWER(u.role) = 'employee'
    AND u.is_active = TRUE
);
`

var getMyTasksQuery = `
SELECT
    t.id,
    t.title,
    COALESCE(t.description, ''),
    COALESCE(t.assigned_by::text, ''),
    COALESCE(t.assigned_to::text, ''),
    COALESCE(t.department_id::text, ''),
    t.priority,
    t.status,
    COALESCE(t.start_date::text, ''),
    COALESCE(t.due_date::text, ''),
    COALESCE(t.completed_at::text, ''),
    COALESCE(t.created_at::text, ''),
    COALESCE(t.updated_at::text, ''),
    u.username AS assigned_by_username,
    e.full_name AS assigned_to_full_name
FROM tasks t
LEFT JOIN users u ON t.assigned_by = u.id
LEFT JOIN employees e ON t.assigned_to = e.id
WHERE e.user_id = $1::uuid
AND ($2::varchar IS NULL OR t.status = $2::varchar)
ORDER BY t.created_at DESC, t.id DESC;
`

var getMyTaskByIDQuery = `
SELECT
    t.id,
    t.title,
    COALESCE(t.description, ''),
    COALESCE(t.assigned_by::text, ''),
    COALESCE(t.assigned_to::text, ''),
    COALESCE(t.department_id::text, ''),
    t.priority,
    t.status,
    COALESCE(t.start_date::text, ''),
    COALESCE(t.due_date::text, ''),
    COALESCE(t.completed_at::text, ''),
    COALESCE(t.created_at::text, ''),
    COALESCE(t.updated_at::text, ''),
    u.username AS assigned_by_username,
    e.full_name AS assigned_to_full_name
FROM tasks t
LEFT JOIN users u ON t.assigned_by = u.id
LEFT JOIN employees e ON t.assigned_to = e.id
WHERE t.id = $1
AND EXISTS (
    SELECT 1 FROM employees e2
    WHERE e2.id = t.assigned_to
    AND e2.user_id = $2
);
`

var updateMyTaskStatusQuery = `
WITH updated_task AS (
    UPDATE tasks AS t
    SET status = $3::varchar,
        updated_at = CURRENT_TIMESTAMP,
        completed_at = CASE
            WHEN $3::varchar = 'COMPLETED'
                 AND (t.completed_at IS NULL OR t.status != 'COMPLETED')
            THEN CURRENT_TIMESTAMP
            WHEN $3::varchar = 'COMPLETED' THEN t.completed_at
            ELSE NULL
        END
    WHERE t.id = $1::uuid
    AND EXISTS (
        SELECT 1 FROM employees e
        WHERE e.id = t.assigned_to
        AND e.user_id = $2::uuid
    )
    RETURNING t.*
)
SELECT
    t.id,
    t.title,
    COALESCE(t.description, ''),
    COALESCE(t.assigned_by::text, ''),
    COALESCE(t.assigned_to::text, ''),
    COALESCE(t.department_id::text, ''),
    t.priority,
    t.status,
    COALESCE(t.start_date::text, ''),
    COALESCE(t.due_date::text, ''),
    COALESCE(t.completed_at::text, ''),
    COALESCE(t.created_at::text, ''),
    COALESCE(t.updated_at::text, ''),
    u.username AS assigned_by_username,
    e.full_name AS assigned_to_full_name
FROM updated_task t
LEFT JOIN users u ON t.assigned_by = u.id
LEFT JOIN employees e ON t.assigned_to = e.id;
`

func CreateTask(db *sql.DB, title, description, assignedBy, assignedTo, departmentID, priority, status, startDate, dueDate string) (string, error) {
	var id string
	err := db.QueryRow(
		createTaskQuery,
		title,
		description,
		assignedBy,
		assignedTo,
		departmentID,
		priority,
		status,
		startDate,
		dueDate,
	).Scan(&id)

	if err != nil {
		log.Printf("Error creating task: %v", err)
		return "", fmt.Errorf("error creating task: %w", err)
	}

	return id, nil
}

func GetTasks(db *sql.DB, status string) ([]models.TaskResponse, error) {
	rows, err := db.Query(getTasksQuery, status)
	if err != nil {
		log.Printf("Error fetching tasks: %v", err)
		return nil, fmt.Errorf("error fetching tasks: %w", err)
	}
	defer rows.Close()

	tasks := make([]models.TaskResponse, 0, 10)

	for rows.Next() {
		var t models.TaskResponse
		var assignedByUsername sql.NullString
		var assignedToFullName sql.NullString

		err := rows.Scan(
			&t.ID,
			&t.Title,
			&t.Description,
			&t.AssignedBy,
			&t.AssignedTo,
			&t.DepartmentID,
			&t.Priority,
			&t.Status,
			&t.StartDate,
			&t.DueDate,
			&t.CompletedAt,
			&t.CreatedAt,
			&t.UpdatedAt,
			&assignedByUsername,
			&assignedToFullName,
		)
		if err != nil {
			log.Printf("Error scanning task: %v", err)
			return nil, fmt.Errorf("error scanning task: %w", err)
		}

		if assignedByUsername.Valid {
			t.AssignedByUsername = assignedByUsername.String
		}
		if assignedToFullName.Valid {
			t.AssignedToFullName = assignedToFullName.String
		}

		tasks = append(tasks, t)
	}

	if err = rows.Err(); err != nil {
		log.Printf("Error after iterating tasks: %v", err)
		return nil, fmt.Errorf("error after iterating tasks: %w", err)
	}

	return tasks, nil
}

func GetTaskByID(db *sql.DB, taskID string) (models.TaskResponse, error) {
	row := db.QueryRow(getTaskByIDQuery, taskID)
	var t models.TaskResponse
	var assignedByUsername sql.NullString
	var assignedToFullName sql.NullString

	err := row.Scan(
		&t.ID,
		&t.Title,
		&t.Description,
		&t.AssignedBy,
		&t.AssignedTo,
		&t.DepartmentID,
		&t.Priority,
		&t.Status,
		&t.StartDate,
		&t.DueDate,
		&t.CompletedAt,
		&t.CreatedAt,
		&t.UpdatedAt,
		&assignedByUsername,
		&assignedToFullName,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return models.TaskResponse{}, errors.New("task not found")
		}
		log.Printf("Error fetching task: %v", err)
		return models.TaskResponse{}, fmt.Errorf("error fetching task: %w", err)
	}

	if assignedByUsername.Valid {
		t.AssignedByUsername = assignedByUsername.String
	}
	if assignedToFullName.Valid {
		t.AssignedToFullName = assignedToFullName.String
	}

	return t, nil
}

func UpdateTask(db *sql.DB, taskID string, title, description, assignedTo, departmentID, priority, status, startDate, dueDate string) error {
	result, err := db.Exec(
		updateTaskQuery,
		taskID,
		title,
		description,
		assignedTo,
		departmentID,
		priority,
		status,
		startDate,
		dueDate,
	)
	if err != nil {
		log.Printf("Error updating task: %v", err)
		return fmt.Errorf("error updating task: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		log.Printf("Error checking rows affected: %v", err)
		return fmt.Errorf("error checking rows affected: %w", err)
	}
	if rowsAffected == 0 {
		return errors.New("task not found")
	}

	return nil
}

func DeleteTask(db *sql.DB, taskID string) error {
	result, err := db.Exec(deleteTaskQuery, taskID)
	if err != nil {
		log.Printf("Error deleting task: %v", err)
		return fmt.Errorf("error deleting task: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		log.Printf("Error checking rows affected: %v", err)
		return fmt.Errorf("error checking rows affected: %w", err)
	}
	if rowsAffected == 0 {
		return errors.New("task not found")
	}

	return nil
}

func TaskExists(db *sql.DB, taskID string) (bool, error) {
	var exists bool
	err := db.QueryRow(checkTaskExistsQuery, taskID).Scan(&exists)
	if err != nil {
		log.Printf("Error checking task exists: %v", err)
		return false, err
	}
	return exists, nil
}

func CheckAssignedToEmployee(db *sql.DB, userID string) (bool, error) {
	var exists bool
	err := db.QueryRow(checkAssignedToEmployeeQuery, userID).Scan(&exists)
	if err != nil {
		log.Printf("Error checking assigned employee: %v", err)
		return false, err
	}
	return exists, nil
}

func GetTaskSummary(db *sql.DB) (map[string]int, error) {
	row := db.QueryRow(getTaskSummaryQuery)
	var pending, inProgress, review, completed int
	err := row.Scan(
		&pending,
		&inProgress,
		&review,
		&completed,
	)
	if err != nil {
		log.Printf("Error fetching task summary: %v", err)
		return nil, fmt.Errorf("error fetching task summary: %w", err)
	}

	return map[string]int{
		"pending":     pending,
		"in_progress": inProgress,
		"review":      review,
		"completed":   completed,
	}, nil
}

func GetMyTasks(db *sql.DB, userID string, status *string) ([]models.TaskResponse, error) {
	rows, err := db.Query(getMyTasksQuery, userID, status)
	if err != nil {
		log.Printf("Error fetching my tasks: %v", err)
		return nil, fmt.Errorf("error fetching my tasks: %w", err)
	}
	defer rows.Close()

	tasks := make([]models.TaskResponse, 0, 10)

	for rows.Next() {
		var t models.TaskResponse
		var assignedByUsername sql.NullString
		var assignedToFullName sql.NullString

		err := rows.Scan(
			&t.ID,
			&t.Title,
			&t.Description,
			&t.AssignedBy,
			&t.AssignedTo,
			&t.DepartmentID,
			&t.Priority,
			&t.Status,
			&t.StartDate,
			&t.DueDate,
			&t.CompletedAt,
			&t.CreatedAt,
			&t.UpdatedAt,
			&assignedByUsername,
			&assignedToFullName,
		)
		if err != nil {
			log.Printf("Error scanning my task: %v", err)
			return nil, fmt.Errorf("error scanning my task: %w", err)
		}

		if assignedByUsername.Valid {
			t.AssignedByUsername = assignedByUsername.String
		}
		if assignedToFullName.Valid {
			t.AssignedToFullName = assignedToFullName.String
		}

		tasks = append(tasks, t)
	}

	if err = rows.Err(); err != nil {
		log.Printf("Error after iterating my tasks: %v", err)
		return nil, fmt.Errorf("error after iterating my tasks: %w", err)
	}

	return tasks, nil
}

func GetMyTaskByID(db *sql.DB, taskID string, userID string) (models.TaskResponse, error) {
	row := db.QueryRow(getMyTaskByIDQuery, taskID, userID)
	var t models.TaskResponse
	var assignedByUsername sql.NullString
	var assignedToFullName sql.NullString

	err := row.Scan(
		&t.ID,
		&t.Title,
		&t.Description,
		&t.AssignedBy,
		&t.AssignedTo,
		&t.DepartmentID,
		&t.Priority,
		&t.Status,
		&t.StartDate,
		&t.DueDate,
		&t.CompletedAt,
		&t.CreatedAt,
		&t.UpdatedAt,
		&assignedByUsername,
		&assignedToFullName,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return models.TaskResponse{}, errors.New("task not found")
		}
		log.Printf("Error fetching my task by ID: %v", err)
		return models.TaskResponse{}, fmt.Errorf("error fetching my task by ID: %w", err)
	}

	if assignedByUsername.Valid {
		t.AssignedByUsername = assignedByUsername.String
	}
	if assignedToFullName.Valid {
		t.AssignedToFullName = assignedToFullName.String
	}

	return t, nil
}

func UpdateMyTaskStatus(db *sql.DB, taskID string, userID string, status string) (models.TaskResponse, error) {
	statusUpper := strings.ToUpper(status)
	validStatuses := map[string]bool{
		"TODO":        true,
		"IN_PROGRESS": true,
		"REVIEW":      true,
		"COMPLETED":   true,
	}
	if !validStatuses[statusUpper] {
		return models.TaskResponse{}, errors.New("invalid status")
	}

	row := db.QueryRow(updateMyTaskStatusQuery, taskID, userID, statusUpper)
	var t models.TaskResponse
	var assignedByUsername sql.NullString
	var assignedToFullName sql.NullString

	err := row.Scan(
		&t.ID,
		&t.Title,
		&t.Description,
		&t.AssignedBy,
		&t.AssignedTo,
		&t.DepartmentID,
		&t.Priority,
		&t.Status,
		&t.StartDate,
		&t.DueDate,
		&t.CompletedAt,
		&t.CreatedAt,
		&t.UpdatedAt,
		&assignedByUsername,
		&assignedToFullName,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return models.TaskResponse{}, errors.New("task not found or does not belong to employee")
		}
		log.Printf("Error updating my task status: %v", err)
		return models.TaskResponse{}, fmt.Errorf("error updating my task status: %w", err)
	}

	if assignedByUsername.Valid {
		t.AssignedByUsername = assignedByUsername.String
	}
	if assignedToFullName.Valid {
		t.AssignedToFullName = assignedToFullName.String
	}

	return t, nil
}
