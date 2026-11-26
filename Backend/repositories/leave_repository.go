package repositories

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"strconv"
	"time"

	"Officemanagement/backend/models"
)

var getLeaveRequestsQuery = `
SELECT
    l.id,
    l.employee_id,
    l.leave_type_id,
    l.start_date,
    l.end_date,
    l.total_days,
    l.reason,
    l.status,
    l.submitted_at,
    l.updated_at,
    COALESCE(l.approved_by::text, '') AS approved_by,
    COALESCE(l.remarks, '') AS remarks,
    COALESCE(lt.leave_name, '') AS leave_name,
    e.full_name AS employee_name
FROM leave_requests l
JOIN employees e ON l.employee_id = e.id
LEFT JOIN leave_types lt ON l.leave_type_id = lt.id
WHERE ($1::varchar IS NULL OR l.status = $1::varchar)
ORDER BY
    CASE WHEN l.submitted_at IS NULL THEN 1 ELSE 0 END,
    l.submitted_at DESC;
`

var getLeaveTypesQuery = `
SELECT
    id,
    leave_name,
    annual_quota,
    is_paid,
    is_active
FROM leave_types;

`

var getLeaveBalanceQuery = `
SELECT
    lt.id AS leave_type_id,
    lt.leave_name,
    lt.annual_quota,
    COALESCE(SUM(CASE WHEN l.status = 'APPROVED' AND EXTRACT(YEAR FROM l.start_date) = $3 THEN l.total_days ELSE 0 END), 0)::numeric(10,2) AS used_days
FROM leave_types lt
LEFT JOIN leave_requests l ON lt.id = l.leave_type_id
    AND l.status = 'APPROVED'
    AND EXTRACT(YEAR FROM l.start_date) = $3
JOIN employees e ON l.employee_id = e.id
WHERE e.id = $1
GROUP BY lt.id, lt.leave_name, lt.annual_quota;

`

var getLeaveSummaryQuery = `
SELECT
    COUNT(*) AS total_requests,
    COUNT(*) FILTER (WHERE LOWER(status) = 'pending') AS pending,
    COUNT(*) FILTER (WHERE LOWER(status) = 'approved') AS approved,
    COUNT(*) FILTER (WHERE LOWER(status) = 'rejected') AS rejected,
    COUNT(*) FILTER (WHERE LOWER(status) = 'cancelled') AS cancelled
FROM leave_requests;
`

var checkEmployeeExistsQuery = `
SELECT EXISTS(SELECT 1 FROM employees WHERE user_id = $1::uuid);
`

var checkLeaveTypeExistsAndActiveQuery = `
SELECT EXISTS(
    SELECT 1 FROM leave_types WHERE id = $1 AND is_active = TRUE
);
`

var checkOverlappingLeaveQuery = `
SELECT EXISTS(
    SELECT 1 FROM leave_requests l
    WHERE l.employee_id = $1::uuid
    AND l.status IN ('PENDING', 'APPROVED')
    AND l.start_date <= $3::date
    AND l.end_date >= $2::date
);
`

var insertLeaveRequestQuery = `
INSERT INTO leave_requests (id, employee_id, leave_type_id, start_date, end_date, total_days, reason, status, approved_by, remarks, submitted_at, updated_at)
VALUES (gen_random_uuid(), $1::uuid, $2::uuid, $3::date, $4::date, $5::integer, $6, 'PENDING', NULL, NULL, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
RETURNING id, employee_id, leave_type_id, start_date, end_date, total_days, reason, status, approved_by, remarks, submitted_at, updated_at;
`

var getMyLeavesQuery = `
SELECT
    l.id,
    l.employee_id,
    l.leave_type_id,
    l.start_date,
    l.end_date,
    l.total_days,
    l.reason,
    l.status,
    l.submitted_at,
    l.updated_at,
    COALESCE(l.approved_by::text, '') AS approved_by,
    COALESCE(l.remarks, '') AS remarks,
    COALESCE(lt.leave_name, '') AS leave_name,
    e.full_name AS employee_name
FROM leave_requests l
JOIN employees e ON l.employee_id = e.id
LEFT JOIN leave_types lt ON l.leave_type_id = lt.id
WHERE e.user_id = $1::uuid
AND ($2::varchar IS NULL OR l.status = $2::varchar)
ORDER BY l.submitted_at DESC NULLS LAST, l.id DESC;
`

var getMyLeaveByIDQuery = `
SELECT
    l.id,
    l.employee_id,
    l.leave_type_id,
    l.start_date,
    l.end_date,
    l.total_days,
    l.reason,
    l.status,
    l.submitted_at,
    l.updated_at,
    COALESCE(l.approved_by::text, '') AS approved_by,
    COALESCE(l.remarks, '') AS remarks,
    COALESCE(lt.leave_name, '') AS leave_name,
    e.full_name AS employee_name
FROM leave_requests l
JOIN employees e ON l.employee_id = e.id
LEFT JOIN leave_types lt ON l.leave_type_id = lt.id
WHERE l.id = $1::uuid
AND e.user_id = $2::uuid;
`

var getEmployeeLeaveTypesQuery = `
SELECT id, leave_name, annual_quota, is_paid, is_active
FROM leave_types
WHERE is_active = TRUE
ORDER BY leave_name, id;
`

var getMyLeaveBalanceQuery = `
WITH balances AS (
    SELECT
        lt.id AS leave_type_id,
        lt.leave_name,
        lt.annual_quota,
        COALESCE(SUM(l.total_days), 0) AS used_days
    FROM leave_types lt
    LEFT JOIN leave_requests l
        ON l.leave_type_id = lt.id
        AND l.employee_id = $1::uuid
        AND l.status = 'APPROVED'
        AND EXTRACT(YEAR FROM l.start_date) = $2::integer
    WHERE lt.is_active = TRUE
    GROUP BY lt.id, lt.leave_name, lt.annual_quota
)
SELECT
    leave_type_id,
    leave_name,
    annual_quota,
    used_days,
    annual_quota - used_days AS remaining_days
FROM balances
ORDER BY leave_name, leave_type_id;
`

var cancelLeaveRequestQuery = `
UPDATE leave_requests AS l
SET status = 'CANCELLED',
    updated_at = CURRENT_TIMESTAMP
WHERE l.id = $1::uuid
AND l.status = 'PENDING'
AND EXISTS (
    SELECT 1 FROM employees e
    WHERE e.id = l.employee_id
    AND e.user_id = $2::uuid
)
RETURNING id, employee_id, leave_type_id, start_date, end_date, total_days, reason, status, approved_by, remarks, submitted_at, updated_at;
`

var getLeaveByIDQuery = `
SELECT
    l.id,
    l.employee_id,
    l.leave_type_id,
    l.start_date,
    l.end_date,
    l.total_days,
    l.reason,
    l.status,
    l.submitted_at,
    l.updated_at,
    COALESCE(l.approved_by::text, '') AS approved_by,
    COALESCE(l.remarks, '') AS remarks,
    COALESCE(lt.leave_name, '') AS leave_name,
    e.full_name AS employee_name
FROM leave_requests l
JOIN employees e ON l.employee_id = e.id
LEFT JOIN leave_types lt ON l.leave_type_id = lt.id
WHERE l.id = $1;
`

func GetLeaveRequests(db *sql.DB, status *string) ([]models.LeaveRequest, error) {
	rows, err := db.Query(getLeaveRequestsQuery, status)
	if err != nil {
		log.Printf("Error fetching leave requests: %v", err)
		return nil, fmt.Errorf("error fetching leave requests: %w", err)
	}
	defer rows.Close()

	requests := make([]models.LeaveRequest, 0)

	for rows.Next() {
		var r models.LeaveRequest
		var submittedAt, updatedAt sql.NullTime

		err := rows.Scan(
			&r.ID,
			&r.EmployeeID,
			&r.LeaveTypeID,
			&r.StartDate,
			&r.EndDate,
			&r.TotalDays,
			&r.Reason,
			&r.Status,
			&submittedAt,
			&updatedAt,
			&r.ApprovedBy,
			&r.Remarks,
			&r.LeaveName,
			&r.EmployeeFullName,
		)
		if err != nil {
			log.Printf("Error scanning leave request: %v", err)
			return nil, fmt.Errorf("error scanning leave request: %w", err)
		}

		if submittedAt.Valid {
			r.SubmittedAt = submittedAt.Time.Format("2006-01-02 15:04:05")
		}
		if updatedAt.Valid {
			r.UpdatedAt = updatedAt.Time.Format("2006-01-02 15:04:05")
		}

		requests = append(requests, r)
	}

	if err = rows.Err(); err != nil {
		log.Printf("Error after iterating leave requests: %v", err)
		return nil, fmt.Errorf("error after iterating leave requests: %w", err)
	}

	return requests, nil
}

func GetLeaveTypes(db *sql.DB) ([]models.LeaveType, error) {
	rows, err := db.Query(getLeaveTypesQuery)
	if err != nil {
		log.Printf("Error fetching leave types: %v", err)
		return nil, fmt.Errorf("error fetching leave types: %w", err)
	}
	defer rows.Close()

	types := make([]models.LeaveType, 0)

	for rows.Next() {
		var t models.LeaveType
		var isPaid, isActive sql.NullBool

		err := rows.Scan(
			&t.ID,
			&t.LeaveName,
			&t.AnnualQuota,
			&isPaid,
			&isActive,
		)
		if err != nil {
			log.Printf("Error scanning leave type: %v", err)
			return nil, fmt.Errorf("error scanning leave type: %w", err)
		}

		if isPaid.Valid {
			t.IsPaid = isPaid.Bool
		}
		if isActive.Valid {
			t.IsActive = isActive.Bool
		}

		types = append(types, t)
	}

	if err = rows.Err(); err != nil {
		log.Printf("Error after iterating leave types: %v", err)
		return nil, fmt.Errorf("error after iterating leave types: %w", err)
	}

	return types, nil
}

func GetLeaveBalance(db *sql.DB, employeeID string, year int) ([]models.LeaveBalance, error) {
	rows, err := db.Query(getLeaveBalanceQuery, employeeID, employeeID, year)
	if err != nil {
		log.Printf("Error fetching leave balance: %v", err)
		return nil, fmt.Errorf("error fetching leave balance: %w", err)
	}
	defer rows.Close()

	balances := make([]models.LeaveBalance, 0)

	for rows.Next() {
		var b models.LeaveBalance
		var annualQuota sql.NullFloat64

		err := rows.Scan(
			&b.LeaveTypeID,
			&b.LeaveName,
			&annualQuota,
			&b.UsedDays,
			&b.RemainingDays,
		)
		if err != nil {
			log.Printf("Error scanning leave balance: %v", err)
			return nil, fmt.Errorf("error scanning leave balance: %w", err)
		}

		if annualQuota.Valid {
			b.AnnualQuota = annualQuota.Float64
		}

		balances = append(balances, b)
	}

	if err = rows.Err(); err != nil {
		log.Printf("Error after iterating leave balance: %v", err)
		return nil, fmt.Errorf("error after iterating leave balance: %w", err)
	}

	return balances, nil
}

func GetLeaveSummary(db *sql.DB) (models.LeaveSummary, error) {
	row := db.QueryRow(getLeaveSummaryQuery)
	var totalRequests, pending, approved, rejected, cancelled int

	err := row.Scan(
		&totalRequests,
		&pending,
		&approved,
		&rejected,
		&cancelled,
	)
	if err != nil {
		log.Printf("Error fetching leave summary: %v", err)
		return models.LeaveSummary{}, fmt.Errorf("error fetching leave summary: %w", err)
	}

	return models.LeaveSummary{
		TotalRequests: totalRequests,
		Pending:       pending,
		Approved:      approved,
		Rejected:      rejected,
		Cancelled:     cancelled,
	}, nil
}

func GetLeaveByID(db *sql.DB, id string) (models.LeaveRequest, error) {
	row := db.QueryRow(getLeaveByIDQuery, id)
	var r models.LeaveRequest
	var leaveName sql.NullString
	var employeeName sql.NullString
	var approvedBy sql.NullString
	var submittedAt, updatedAt sql.NullTime

	err := row.Scan(
		&r.ID,
		&r.EmployeeID,
		&r.LeaveTypeID,
		&r.StartDate,
		&r.EndDate,
		&r.TotalDays,
		&r.Reason,
		&r.Status,
		&submittedAt,
		&updatedAt,
		&approvedBy,
		&r.Remarks,
		&leaveName,
		&employeeName,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return models.LeaveRequest{}, errors.New("leave request not found")
		}
		log.Printf("Error fetching leave by ID: %v", err)
		return models.LeaveRequest{}, fmt.Errorf("error fetching leave by ID: %w", err)
	}

	if leaveName.Valid {
		r.LeaveName = leaveName.String
	}
	if employeeName.Valid {
		r.EmployeeFullName = employeeName.String
	}
	if approvedBy.Valid {
		r.ApprovedBy = approvedBy.String
	}

	if submittedAt.Valid {
		r.SubmittedAt = submittedAt.Time.Format("2006-01-02 15:04:05")
	}
	if updatedAt.Valid {
		r.UpdatedAt = updatedAt.Time.Format("2006-01-02 15:04:05")
	}

	return r, nil
}

func ApproveLeave(db *sql.DB, id string, hrUserID string, remarks string) error {
	query := `
		UPDATE leave_requests
		SET status = 'APPROVED',
			approved_by = $2,
			remarks = $3,
			updated_at = CURRENT_TIMESTAMP
		WHERE id = $1 AND status = 'PENDING';
	`
	result, err := db.Exec(query, id, hrUserID, remarks)
	if err != nil {
		log.Printf("Error approving leave: %v", err)
		return fmt.Errorf("error approving leave: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		log.Printf("Error checking rows affected: %v", err)
		return fmt.Errorf("error checking rows affected: %w", err)
	}
	if rowsAffected == 0 {
		// Check if the request exists but is not pending
		var exists bool
		err := db.QueryRow("SELECT EXISTS(SELECT 1 FROM leave_requests WHERE id = $1)", id).Scan(&exists)
		if err != nil {
			log.Printf("Error checking leave existence: %v", err)
			return fmt.Errorf("error checking leave existence: %w", err)
		}
		if !exists {
			return errors.New("leave request not found")
		}
		return errors.New("leave request is not PENDING")
	}

	return nil
}

func RejectLeave(db *sql.DB, id string, hrUserID string, remarks string) error {
	query := `
		UPDATE leave_requests
		SET status = 'REJECTED',
			approved_by = $2,
			remarks = $3,
			updated_at = CURRENT_TIMESTAMP
		WHERE id = $1 AND status = 'PENDING';
	`
	result, err := db.Exec(query, id, hrUserID, remarks)
	if err != nil {
		log.Printf("Error rejecting leave: %v", err)
		return fmt.Errorf("error rejecting leave: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		log.Printf("Error checking rows affected: %v", err)
		return fmt.Errorf("error checking rows affected: %w", err)
	}
	if rowsAffected == 0 {
		// Check if the request exists but is not pending
		var exists bool
		err := db.QueryRow("SELECT EXISTS(SELECT 1 FROM leave_requests WHERE id = $1)", id).Scan(&exists)
		if err != nil {
			log.Printf("Error checking leave existence: %v", err)
			return fmt.Errorf("error checking leave existence: %w", err)
		}
		if !exists {
			return errors.New("leave request not found")
		}
		return errors.New("leave request is not PENDING")
	}

	return nil
}

func ApplyLeave(db *sql.DB, employeeID string, leaveTypeID string, startDate string, endDate string, reason string) (models.LeaveRequest, error) {
	// Calculate total_days (inclusive)
	startValid, start := parseDate(startDate)
	endValid, end := parseDate(endDate)
	totalDays := 0
	if startValid && endValid {
		totalDays = int(end.Sub(start).Hours() / 24) + 1
	}

	// Check for overlapping leave requests
	var overlapExists bool
	err := db.QueryRow(checkOverlappingLeaveQuery, employeeID, startDate, endDate).Scan(&overlapExists)
	if err != nil {
		log.Printf("Error checking overlapping leave: %v", err)
		return models.LeaveRequest{}, fmt.Errorf("error checking overlapping leave: %w", err)
	}
	if overlapExists {
		return models.LeaveRequest{}, errors.New("overlapping leave request exists")
	}

	// Validate leave type exists and is active
	var active bool
	err = db.QueryRow(checkLeaveTypeExistsAndActiveQuery, leaveTypeID).Scan(&active)
	if err != nil {
		log.Printf("Error checking leave type: %v", err)
		return models.LeaveRequest{}, fmt.Errorf("error checking leave type: %w", err)
	}
	if !active {
		return models.LeaveRequest{}, errors.New("leave type is not active")
	}

	// Insert the leave request
	row := db.QueryRow(insertLeaveRequestQuery, employeeID, leaveTypeID, startDate, endDate, totalDays, reason)
	var r models.LeaveRequest
	var leaveName sql.NullString
	var employeeName sql.NullString
	var approvedBy sql.NullString
	var submittedAt, updatedAt sql.NullTime

	err = row.Scan(
		&r.ID,
		&r.EmployeeID,
		&r.LeaveTypeID,
		&r.StartDate,
		&r.EndDate,
		&r.TotalDays,
		&r.Reason,
		&r.Status,
		&approvedBy,
		&r.Remarks,
		&submittedAt,
		&updatedAt,
		&leaveName,
		&employeeName,
	)
	if err != nil {
		log.Printf("Error inserting leave request: %v", err)
		return models.LeaveRequest{}, fmt.Errorf("error inserting leave request: %w", err)
	}

	if leaveName.Valid {
		r.LeaveName = leaveName.String
	}
	if employeeName.Valid {
		r.EmployeeFullName = employeeName.String
	}
	if approvedBy.Valid {
		r.ApprovedBy = approvedBy.String
	}

	if submittedAt.Valid {
		r.SubmittedAt = submittedAt.Time.Format("2006-01-02 15:04:05")
	}
	if updatedAt.Valid {
		r.UpdatedAt = updatedAt.Time.Format("2006-01-02 15:04:05")
	}

	return r, nil
}

func GetMyLeaves(db *sql.DB, userID string, status *string) ([]models.LeaveRequest, error) {
	rows, err := db.Query(getMyLeavesQuery, userID, status)
	if err != nil {
		log.Printf("Error fetching my leaves: %v", err)
		return nil, fmt.Errorf("error fetching my leaves: %w", err)
	}
	defer rows.Close()

	requests := make([]models.LeaveRequest, 0)

	for rows.Next() {
		var r models.LeaveRequest
		var submittedAt, updatedAt sql.NullTime

		err := rows.Scan(
			&r.ID,
			&r.EmployeeID,
			&r.LeaveTypeID,
			&r.StartDate,
			&r.EndDate,
			&r.TotalDays,
			&r.Reason,
			&r.Status,
			&submittedAt,
			&updatedAt,
			&r.ApprovedBy,
			&r.Remarks,
			&r.LeaveName,
			&r.EmployeeFullName,
		)
		if err != nil {
			log.Printf("Error scanning leave request: %v", err)
			return nil, fmt.Errorf("error scanning leave request: %w", err)
		}

		if submittedAt.Valid {
			r.SubmittedAt = submittedAt.Time.Format("2006-01-02 15:04:05")
		}
		if updatedAt.Valid {
			r.UpdatedAt = updatedAt.Time.Format("2006-01-02 15:04:05")
		}

		requests = append(requests, r)
	}

	if err = rows.Err(); err != nil {
		log.Printf("Error after iterating my leaves: %v", err)
		return nil, fmt.Errorf("error after iterating my leaves: %w", err)
	}

	return requests, nil
}

func GetMyLeaveByID(db *sql.DB, leaveID string, userID string) (models.LeaveRequest, error) {
	row := db.QueryRow(getMyLeaveByIDQuery, leaveID, userID)
	var r models.LeaveRequest
	var leaveName sql.NullString
	var employeeName sql.NullString
	var approvedBy sql.NullString
	var submittedAt, updatedAt sql.NullTime

	err := row.Scan(
		&r.ID,
		&r.EmployeeID,
		&r.LeaveTypeID,
		&r.StartDate,
		&r.EndDate,
		&r.TotalDays,
		&r.Reason,
		&r.Status,
		&submittedAt,
		&updatedAt,
		&approvedBy,
		&r.Remarks,
		&leaveName,
		&employeeName,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return models.LeaveRequest{}, errors.New("leave request not found")
		}
		log.Printf("Error fetching my leave by ID: %v", err)
		return models.LeaveRequest{}, fmt.Errorf("error fetching my leave by ID: %w", err)
	}

	if leaveName.Valid {
		r.LeaveName = leaveName.String
	}
	if employeeName.Valid {
		r.EmployeeFullName = employeeName.String
	}
	if approvedBy.Valid {
		r.ApprovedBy = approvedBy.String
	}

	if submittedAt.Valid {
		r.SubmittedAt = submittedAt.Time.Format("2006-01-02 15:04:05")
	}
	if updatedAt.Valid {
		r.UpdatedAt = updatedAt.Time.Format("2006-01-02 15:04:05")
	}

	return r, nil
}

func GetEmployeeLeaveTypes(db *sql.DB) ([]models.LeaveType, error) {
	rows, err := db.Query(getEmployeeLeaveTypesQuery)
	if err != nil {
		log.Printf("Error fetching employee leave types: %v", err)
		return nil, fmt.Errorf("error fetching employee leave types: %w", err)
	}
	defer rows.Close()

	types := make([]models.LeaveType, 0)

	for rows.Next() {
		var t models.LeaveType
		var isPaid, isActive sql.NullBool

		err := rows.Scan(
			&t.ID,
			&t.LeaveName,
			&t.AnnualQuota,
			&isPaid,
			&isActive,
		)
		if err != nil {
			log.Printf("Error scanning leave type: %v", err)
			return nil, fmt.Errorf("error scanning leave type: %w", err)
		}

		if isPaid.Valid {
			t.IsPaid = isPaid.Bool
		}
		if isActive.Valid {
			t.IsActive = isActive.Bool
		}

		types = append(types, t)
	}

	if err = rows.Err(); err != nil {
		log.Printf("Error after iterating employee leave types: %v", err)
		return nil, fmt.Errorf("error after iterating employee leave types: %w", err)
	}

	return types, nil
}

func GetMyLeaveBalance(db *sql.DB, userID string, year int) ([]models.LeaveBalance, error) {
	rows, err := db.Query(getMyLeaveBalanceQuery, userID, year)
	if err != nil {
		log.Printf("Error fetching my leave balance: %v", err)
		return nil, fmt.Errorf("error fetching my leave balance: %w", err)
	}
	defer rows.Close()

	balances := make([]models.LeaveBalance, 0)

	for rows.Next() {
		var b models.LeaveBalance
		var annualQuota sql.NullFloat64

		err := rows.Scan(
			&b.LeaveTypeID,
			&b.LeaveName,
			&annualQuota,
			&b.UsedDays,
			&b.RemainingDays,
		)
		if err != nil {
			log.Printf("Error scanning leave balance: %v", err)
			return nil, fmt.Errorf("error scanning leave balance: %w", err)
		}

		if annualQuota.Valid {
			b.AnnualQuota = annualQuota.Float64
		}

		balances = append(balances, b)
	}

	if err = rows.Err(); err != nil {
		log.Printf("Error after iterating my leave balance: %v", err)
		return nil, fmt.Errorf("error after iterating my leave balance: %w", err)
	}

	return balances, nil
}

func CancelLeaveRequest(db *sql.DB, leaveID string, userID string) (models.LeaveRequest, error) {
	row := db.QueryRow(cancelLeaveRequestQuery, leaveID, userID)
	var r models.LeaveRequest
	var leaveName sql.NullString
	var employeeName sql.NullString
	var approvedBy sql.NullString
	var submittedAt, updatedAt sql.NullTime

	err := row.Scan(
		&r.ID,
		&r.EmployeeID,
		&r.LeaveTypeID,
		&r.StartDate,
		&r.EndDate,
		&r.TotalDays,
		&r.Reason,
		&r.Status,
		&approvedBy,
		&r.Remarks,
		&submittedAt,
		&updatedAt,
		&leaveName,
		&employeeName,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return models.LeaveRequest{}, errors.New("leave request not found or cannot be cancelled")
		}
		log.Printf("Error cancelling leave request: %v", err)
		return models.LeaveRequest{}, fmt.Errorf("error cancelling leave request: %w", err)
	}

	if leaveName.Valid {
		r.LeaveName = leaveName.String
	}
	if employeeName.Valid {
		r.EmployeeFullName = employeeName.String
	}
	if approvedBy.Valid {
		r.ApprovedBy = approvedBy.String
	}

	if submittedAt.Valid {
		r.SubmittedAt = submittedAt.Time.Format("2006-01-02 15:04:05")
	}
	if updatedAt.Valid {
		r.UpdatedAt = updatedAt.Time.Format("2006-01-02 15:04:05")
	}

	return r, nil
}

func parseDate(dateString string) (bool, time.Time) {
	// Parse YYYY-MM-DD format
	if len(dateString) != 10 || dateString[4] != '-' || dateString[7] != '-' {
		return false, time.Time{}
	}
	year, _ := strconv.Atoi(dateString[0:4])
	month, _ := strconv.Atoi(dateString[5:7])
	day, _ := strconv.Atoi(dateString[8:10])
	if month < 1 || month > 12 || day < 1 || day > 31 {
		return false, time.Time{}
	}
	// Use time.Date with DST disabled
	t := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
	return true, t
}
