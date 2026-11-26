package repositories

import (
	"database/sql"
	"errors"
	"fmt"

	"Officemanagement/backend/models"
)

var getUnlinkedUsersQuery = `
SELECT
    u.id,
    u.username,
    u.email,
    u.role,
    u.is_active
FROM users u
LEFT JOIN employees e
    ON u.id = e.user_id
WHERE LOWER(u.role) = 'employee'
AND e.id IS NULL;

`

var createEmployeeQuery = `
INSERT INTO employees (user_id, full_name, email, phone, designation, joining_date)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id;
`

var getEmployeesQuery = `
SELECT
    e.id,
    e.user_id,
    e.full_name,
    e.phone,
    e.designation,
    e.joining_date,
    e.created_at,
    u.email
FROM employees e
JOIN users u ON e.user_id = u.id;

`

var getEmployeeByIDQuery = `
SELECT
    e.id,
    e.user_id,
    e.full_name,
    e.phone,
    e.designation,
    e.joining_date,
    e.created_at,
    u.email
FROM employees e
JOIN users u ON e.user_id = u.id
WHERE e.id = $1;

`

var updateEmployeeQuery = `
UPDATE employees
SET full_name = $2,
    phone = $3,
    designation = $4,
    joining_date = $5
WHERE id = $1;

`

var deleteEmployeeQuery = `
DELETE FROM employees
WHERE id = $1;

`
var checkEmployeeByUserIDQuery = `
SELECT EXISTS(
    SELECT 1 FROM employees WHERE user_id = $1
);

`

func GetUnlinkedUsers(db *sql.DB) ([]models.UserResponse, error) {
	rows, err := db.Query(getUnlinkedUsersQuery)
	if err != nil {
		return nil, fmt.Errorf("error fetching unlinked users: %w", err)
	}
	defer rows.Close()

	var users []models.UserResponse
	for rows.Next() {
		var u models.UserResponse
		err := rows.Scan(
			&u.UserID,
			&u.Username,
			&u.Email,
			&u.Role,
			&u.IsActive,
		)
		if err != nil {
			return nil, fmt.Errorf("error scanning user: %w", err)
		}
		users = append(users, u)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error after iterating users: %w", err)
	}

	return users, nil
}

func CreateEmployee(db *sql.DB, userID, fullName, email, phone, designation, joiningDate string) (string, error) {

	var id string

	err := db.QueryRow(
		createEmployeeQuery,
		userID,
		fullName,
		email,
		phone,
		designation,
		joiningDate,
	).Scan(&id)

	if err != nil {
		return "", fmt.Errorf("error creating employee: %w", err)
	}

	return id, nil
}
func GetEmployeeByID(db *sql.DB, employeeID string) (models.EmployeeResponse, error) {
	row := db.QueryRow(getEmployeeByIDQuery, employeeID)
	var e models.EmployeeResponse
	err := row.Scan(
		&e.ID,
		&e.UserID,
		&e.FullName,
		&e.Phone,
		&e.Designation,
		&e.JoiningDate,
		&e.CreatedAt,
		&e.Email,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return models.EmployeeResponse{}, errors.New("employee not found")
		}
		return models.EmployeeResponse{}, fmt.Errorf("error fetching employee: %w", err)
	}

	return e, nil
}

func UpdateEmployee(db *sql.DB, employeeID string, fullName, phone, designation, joiningDate string) error {
	result, err := db.Exec(updateEmployeeQuery, employeeID, fullName, phone, designation, joiningDate)
	if err != nil {
		return fmt.Errorf("error updating employee: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("error checking rows affected: %w", err)
	}
	if rowsAffected == 0 {
		return errors.New("employee not found")
	}

	return nil
}

func DeleteEmployee(db *sql.DB, employeeID string) error {
	result, err := db.Exec(deleteEmployeeQuery, employeeID)
	if err != nil {
		return fmt.Errorf("error deleting employee: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("error checking rows affected: %w", err)
	}
	if rowsAffected == 0 {
		return errors.New("employee not found")
	}

	return nil
}

func CheckEmployeeByUserID(db *sql.DB, userID string) (bool, error) {
	var exists bool
	err := db.QueryRow(checkEmployeeByUserIDQuery, userID).Scan(&exists)
	if err != nil {
		return false, err
	}
	return exists, nil
}
func GetEmployees(db *sql.DB) ([]models.EmployeeResponse, error) {
	rows, err := db.Query(getEmployeesQuery)
	if err != nil {
		return nil, fmt.Errorf("error fetching employees: %w", err)
	}
	defer rows.Close()

	employees := []models.EmployeeResponse{}

	for rows.Next() {
		var e models.EmployeeResponse

		err := rows.Scan(
			&e.ID,
			&e.UserID,
			&e.FullName,
			&e.Phone,
			&e.Designation,
			&e.JoiningDate,
			&e.CreatedAt,
			&e.Email,
		)

		if err != nil {
			return nil, fmt.Errorf("error scanning employee: %w", err)
		}

		employees = append(employees, e)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return employees, nil
}
