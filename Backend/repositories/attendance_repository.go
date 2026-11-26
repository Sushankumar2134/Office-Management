package repositories

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"Officemanagement/backend/models"
)

var baseAttendanceQuery = `
SELECT
    a.id,
    a.employee_id,
    e.full_name AS employee_name,
    a.attendance_date,
    a.status,
    a.created_at
FROM attendance a
JOIN employees e ON a.employee_id = e.id
`

var statusCheckQuery = `
SELECT EXISTS(
    SELECT 1 FROM employees WHERE id = $1
);
`

// Validate date format and actual calendar date
func ValidateDate(dateStr string) bool {
	if len(dateStr) != 10 {
		return false
	}

	parsedDate, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return false
	}

	return parsedDate.Year() >= 1900 &&
		parsedDate.Year() <= 2100
}

// Validate attendance status
func ValidateStatus(status string) (string, error) {
	upper := strings.ToUpper(status)

	valid := map[string]bool{
		"PRESENT":  true,
		"ABSENT":   true,
		"ON_LEAVE": true,
		"HALF_DAY": true,
	}

	if !valid[upper] {
		return "", errors.New(
			"invalid status value, must be one of: PRESENT, ABSENT, ON_LEAVE, HALF_DAY",
		)
	}

	return upper, nil
}

// Reuse existing UUID validation
func ValidateEmployeeID(employeeID string) bool {
	return ValidateUUID(employeeID)
}

// Fetch attendance records with optional filters
func GetAttendanceRecords(
	db *sql.DB,
	dateStr *string,
	employeeID *string,
	statusStr *string,
) ([]models.Attendance, error) {

	whereParts := []string{}
	args := []interface{}{}

	// Date filter
	if dateStr != nil {
		if !ValidateDate(*dateStr) {
			return nil, errors.New(
				"invalid date format, use YYYY-MM-DD",
			)
		}

		args = append(args, *dateStr)

		whereParts = append(
			whereParts,
			fmt.Sprintf("a.attendance_date = $%d", len(args)),
		)
	}

	// Employee filter
	if employeeID != nil {
		if !ValidateEmployeeID(*employeeID) {
			return nil, errors.New(
				"invalid employee UUID format",
			)
		}

		var exists bool

		err := db.QueryRow(
			statusCheckQuery,
			*employeeID,
		).Scan(&exists)

		if err != nil {
			return nil, fmt.Errorf(
				"error checking employee: %w", err,
			)
		}

		if !exists {
			return nil, errors.New("employee not found")
		}

		args = append(args, *employeeID)

		whereParts = append(
			whereParts,
			fmt.Sprintf("a.employee_id = $%d", len(args)),
		)
	}

	// Status filter
	if statusStr != nil {
		normalizedStatus, err := ValidateStatus(*statusStr)

		if err != nil {
			return nil, err
		}

		args = append(args, normalizedStatus)

		whereParts = append(
			whereParts,
			fmt.Sprintf("a.status = $%d", len(args)),
		)
	}

	// Construct SQL query
	query := baseAttendanceQuery

	// Add WHERE conditions only when filters exist
	if len(whereParts) > 0 {
		query += " WHERE " +
			strings.Join(whereParts, " AND ")
	}

	// ORDER BY must always come after WHERE
	query += " ORDER BY a.attendance_date DESC, e.full_name ASC"

	rows, err := db.Query(query, args...)

	if err != nil {
		log.Printf(
			"Error fetching attendance records: %v", err,
		)

		return nil, fmt.Errorf(
			"error fetching attendance records: %w", err,
		)
	}

	defer rows.Close()

	records := []models.Attendance{}

	for rows.Next() {
		var r models.Attendance
		var createdAt sql.NullTime

		err := rows.Scan(
			&r.ID,
			&r.EmployeeID,
			&r.EmployeeName,
			&r.AttendanceDate,
			&r.Status,
			&createdAt,
		)

		if err != nil {
			log.Printf(
				"Error scanning attendance record: %v", err,
			)

			return nil, fmt.Errorf(
				"error scanning attendance record: %w", err,
			)
		}

		if createdAt.Valid {
			r.CreatedAt = createdAt.Time.Format(
				"2006-01-02 15:04:05",
			)
		}

		records = append(records, r)
	}

	if err = rows.Err(); err != nil {
		log.Printf(
			"Error after iterating attendance records: %v", err,
		)

		return nil, fmt.Errorf(
			"error after iterating attendance records: %w", err,
		)
	}

	return records, nil
}

func GetMyAttendanceRecords(db *sql.DB, userID string, dateStr *string, statusStr *string, monthStr *string) ([]models.Attendance, error) {
	query := baseAttendanceQuery + " WHERE e.user_id = $1::uuid"
	var queryArgs []interface{}
	queryArgs = append(queryArgs, userID)

	whereParts := []string{}
	// Date filter
	if dateStr != nil && *dateStr != "" {
		if !ValidateDate(*dateStr) {
			return nil, errors.New(
				"invalid date format, use YYYY-MM-DD",
			)
		}
		whereParts = append(whereParts, fmt.Sprintf("a.attendance_date = $%d", len(queryArgs)+1))
		queryArgs = append(queryArgs, *dateStr)
	}

	// Status filter
	if statusStr != nil && *statusStr != "" {
		normalizedStatus, err := ValidateStatus(*statusStr)
		if err != nil {
			return nil, err
		}
		whereParts = append(whereParts, fmt.Sprintf("a.status = $%d", len(queryArgs)+1))
		queryArgs = append(queryArgs, normalizedStatus)
	}

	// Month filter
	if monthStr != nil && *monthStr != "" {
		if len(*monthStr) != 7 || (*monthStr)[4] != '-' {
			return nil, errors.New(
				"invalid month format, use YYYY-MM",
			)
		}
		year, err := strconv.Atoi((*monthStr)[:4])
		if err != nil || year < 1900 || year > 2100 {
			return nil, errors.New(
				"invalid month year, must be between 1900 and 2100",
			)
		}
		month, err := strconv.Atoi((*monthStr)[5:])
		if err != nil || month < 1 || month > 12 {
			return nil, errors.New(
				"invalid month, must be between 01 and 12",
			)
		}
		monthStart := fmt.Sprintf("%s-01", *monthStr)
		nextMonth := month + 1
		nextYear := year
		if nextMonth > 12 {
			nextMonth = 1
			nextYear++
		}
		nextMonthStart := fmt.Sprintf("%d-%02d-01", nextYear, nextMonth)
		whereParts = append(whereParts, fmt.Sprintf("a.attendance_date >= $%d::date AND a.attendance_date < $%d::date", len(queryArgs)+1, len(queryArgs)+2))
		queryArgs = append(queryArgs, monthStart, nextMonthStart)
	}

	if len(whereParts) > 0 {
		query += " AND " + strings.Join(whereParts, " AND ")
	}
	query += " ORDER BY a.attendance_date DESC, a.id DESC"

	rows, err := db.Query(query, queryArgs...)
	if err != nil {
		log.Printf("Error fetching my attendance records: %v", err)
		return nil, fmt.Errorf("error fetching my attendance records: %w", err)
	}
	defer rows.Close()

	records := make([]models.Attendance, 0)

	for rows.Next() {
		var r models.Attendance
		var createdAt sql.NullTime

		err := rows.Scan(
			&r.ID,
			&r.EmployeeID,
			&r.EmployeeName,
			&r.AttendanceDate,
			&r.Status,
			&createdAt,
		)
		if err != nil {
			log.Printf("Error scanning attendance record: %v", err)
			return nil, fmt.Errorf("error scanning attendance record: %w", err)
		}

		if createdAt.Valid {
			r.CreatedAt = createdAt.Time.Format("2006-01-02 15:04:05")
		}

		records = append(records, r)
	}

	if err = rows.Err(); err != nil {
		log.Printf("Error after iterating my attendance records: %v", err)
		return nil, fmt.Errorf("error after iterating my attendance records: %w", err)
	}

	return records, nil
}

func GetMyTodayAttendance(db *sql.DB, userID string) (models.Attendance, error) {
	query := baseAttendanceQuery + " WHERE e.user_id = $1::uuid AND a.attendance_date = CURRENT_DATE"
	row := db.QueryRow(query, userID)

	var r models.Attendance
	var createdAt sql.NullTime

	err := row.Scan(
		&r.ID,
		&r.EmployeeID,
		&r.EmployeeName,
		&r.AttendanceDate,
		&r.Status,
		&createdAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return models.Attendance{}, nil
		}
		log.Printf("Error fetching my today attendance: %v", err)
		return models.Attendance{}, err
	}

	if createdAt.Valid {
		r.CreatedAt = createdAt.Time.Format("2006-01-02 15:04:05")
	}

	return r, nil
}

func GetMyAttendanceSummary(db *sql.DB, userID string, monthStr *string) (models.AttendanceSummary, error) {
	query := `
		SELECT
			COUNT(*) AS total_records,
			COUNT(*) FILTER (WHERE a.status = 'PRESENT') AS present,
			COUNT(*) FILTER (WHERE a.status = 'ABSENT') AS absent,
			COUNT(*) FILTER (WHERE a.status = 'ON_LEAVE') AS on_leave,
			COUNT(*) FILTER (WHERE a.status = 'HALF_DAY') AS half_day
		FROM attendance a
		JOIN employees e ON a.employee_id = e.id
		WHERE e.user_id = $1::uuid`
	var queryArgs []interface{}
	queryArgs = append(queryArgs, userID)

	// Only apply month filter when monthStr is non-nil AND non-empty
	// This prevents the 400 error when month parameter is omitted
	if monthStr != nil && *monthStr != "" {
		if len(*monthStr) != 7 || (*monthStr)[4] != '-' {
			return models.AttendanceSummary{}, errors.New(
				"invalid month format, use YYYY-MM",
			)
		}
		year, err := strconv.Atoi((*monthStr)[:4])
		if err != nil || year < 1900 || year > 2100 {
			return models.AttendanceSummary{}, errors.New(
				"invalid month year, must be between 1900 and 2100",
			)
		}
		monthVal, err := strconv.Atoi((*monthStr)[5:])
		if err != nil || monthVal < 1 || monthVal > 12 {
			return models.AttendanceSummary{}, errors.New(
				"invalid month, must be between 01 and 12",
			)
		}
		monthStart := fmt.Sprintf("%s-01", *monthStr)
		nextMonth := monthVal + 1
		nextYear := year
		if nextMonth > 12 {
			nextMonth = 1
			nextYear++
		}
		nextMonthStart := fmt.Sprintf("%d-%02d-01", nextYear, nextMonth)
		query += " AND a.attendance_date >= $2::date AND a.attendance_date < $3::date"
		queryArgs = append(queryArgs, monthStart, nextMonthStart)
	}

	row := db.QueryRow(query, queryArgs...)

	var summary models.AttendanceSummary
	err := row.Scan(
		&summary.TotalRecords,
		&summary.Present,
		&summary.Absent,
		&summary.OnLeave,
		&summary.HalfDay,
	)
	if err != nil {
		log.Printf("Error fetching my attendance summary: %v", err)
		return models.AttendanceSummary{}, fmt.Errorf("error fetching my attendance summary: %w", err)
	}

	summary.Month = userID // placeholder; handler will set actual employee ID and name

	return summary, nil
}
