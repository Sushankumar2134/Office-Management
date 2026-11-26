package handlers

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"

	"Officemanagement/backend/models"
	"Officemanagement/backend/repositories"
)

type AttendanceHandler struct {
	DB *sql.DB
}

func (h *AttendanceHandler) GetAttendance(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	dateStr := r.URL.Query().Get("date")
	statusStr := r.URL.Query().Get("status")
	employeeID := r.URL.Query().Get("employee_id")

	// Optional filter pointers
	var dateFilter *string
	var employeeFilter *string
	var statusFilter *string

	if dateStr != "" {
		dateFilter = &dateStr
	}

	if employeeID != "" {
		employeeFilter = &employeeID
	}

	if statusStr != "" {
		statusFilter = &statusStr
	}

	records, err := repositories.GetAttendanceRecords(
		h.DB,
		dateFilter,
		employeeFilter,
		statusFilter,
	)

	if err != nil {
		if err.Error() == "invalid date format, use YYYY-MM-DD" {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		if err.Error() == "invalid employee UUID format" {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		if err.Error() == "invalid status value, must be one of: PRESENT, ABSENT, ON_LEAVE, HALF_DAY" {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		if err.Error() == "employee not found" {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}

		log.Println("Get attendance error:", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(records)
}

func (h *AttendanceHandler) GetMyAttendance(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		http.Error(w, "Unauthorized: missing user ID", http.StatusUnauthorized)
		return
	}

	dateStr := r.URL.Query().Get("date")
	statusStr := r.URL.Query().Get("status")
	monthStr := r.URL.Query().Get("month")

	// Reject client-supplied employee_id or user_id
	// Use Has() to also reject empty-string parameter values
	if r.URL.Query().Has("employee_id") || r.URL.Query().Has("user_id") {
		http.Error(w, "Bad Request: employee_id and user_id are not allowed as query parameters", http.StatusBadRequest)
		return
	}

	dateFilter := &dateStr
	statusFilter := &statusStr
	monthFilter := &monthStr

	records, err := repositories.GetMyAttendanceRecords(h.DB, userID, dateFilter, statusFilter, monthFilter)
	if err != nil {
		if strings.Contains(err.Error(), "invalid date format") {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if strings.Contains(err.Error(), "invalid status") {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if strings.Contains(err.Error(), "invalid month format") {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if strings.Contains(err.Error(), "invalid month year") {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if strings.Contains(err.Error(), "invalid month") {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		log.Println("Get my attendance error:", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(records)
}

func (h *AttendanceHandler) GetMyTodayAttendance(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		http.Error(w, "Unauthorized: missing user ID", http.StatusUnauthorized)
		return
	}

	// Reject client-supplied employee_id or user_id
	// Use Has() to also reject empty-string parameter values
	if r.URL.Query().Has("employee_id") || r.URL.Query().Has("user_id") {
		http.Error(w, "Bad Request: employee_id and user_id are not allowed as query parameters", http.StatusBadRequest)
		return
	}

	// Fetch employee profile to get actual employee ID and name
	var employeeID string
	var employeeName string
	err := h.DB.QueryRow("SELECT id, full_name FROM employees WHERE user_id = $1::uuid", userID).Scan(&employeeID, &employeeName)
	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "Employee profile not found", http.StatusNotFound)
			return
		}
		log.Println("Employee profile fetch error:", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	attendance, err := repositories.GetMyTodayAttendance(h.DB, userID)
	if err != nil {
		if err == sql.ErrNoRows {
			// No attendance record for today - this is normal, not an error
			today := time.Now().Format("2006-01-02")
			json.NewEncoder(w).Encode(map[string]interface{}{
				"employee_id":   employeeID,
				"employee_name": employeeName,
				"date":          today,
				"has_record":    false,
				"status":        "NOT_RECORDED",
				"attendance":    nil,
			})
			return
		}
		log.Println("Get my today attendance error:", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	today := attendance.AttendanceDate
	if today == "" {
		today = time.Now().Format("2006-01-02")
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"employee_id":   employeeID,
		"employee_name": employeeName,
		"date":          today,
		"has_record":    true,
		"status":        attendance.Status,
		"attendance": map[string]interface{}{
			"id":          attendance.ID,
			"employee_id": employeeID,
			"employee_name": employeeName,
			"attendance_date": attendance.AttendanceDate,
			"status":      attendance.Status,
			"created_at":  attendance.CreatedAt,
		},
	})
}

func (h *AttendanceHandler) GetMyAttendanceSummary(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		http.Error(w, "Unauthorized: missing user ID", http.StatusUnauthorized)
		return
	}

	monthStr := r.URL.Query().Get("month")

	// Reject client-supplied employee_id or user_id
	if r.URL.Query().Get("employee_id") != "" || r.URL.Query().Get("user_id") != "" {
		http.Error(w, "Bad Request: employee_id and user_id are not allowed as query parameters", http.StatusBadRequest)
		return
	}

	var monthFilter *string
	if monthStr != "" {
		monthFilter = &monthStr
	}

	summary, err := repositories.GetMyAttendanceSummary(h.DB, userID, monthFilter)
	if err != nil {
		if strings.Contains(err.Error(), "invalid month format") {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if strings.Contains(err.Error(), "invalid month year") {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if strings.Contains(err.Error(), "invalid month") {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		log.Println("Get my attendance summary error:", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	// Fetch employee profile for actual employee ID and name
	var employeeID string
	var employeeName string
	err = h.DB.QueryRow("SELECT id, full_name FROM employees WHERE user_id = $1::uuid", userID).Scan(&employeeID, &employeeName)
	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "Employee profile not found", http.StatusNotFound)
			return
		}
		log.Println("Employee profile fetch error:", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	// Ensure month field is set - default to current month if not already
	if summary.Month == "" {
		today := time.Now()
		summary.Month = today.Format("2006-01")
	}

	response := models.AttendanceSummaryResponse{
		EmployeeID:    employeeID,
		EmployeeName:  employeeName,
		Month:         summary.Month,
		TotalRecords:  summary.TotalRecords,
		Present:       summary.Present,
		Absent:        summary.Absent,
		OnLeave:       summary.OnLeave,
		HalfDay:       summary.HalfDay,
	}

	json.NewEncoder(w).Encode(response)
}

func (h *AttendanceHandler) GetEmployeeAttendance(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	employeeID := r.PathValue("id")
	if employeeID == "" {
		http.Error(w, "employee ID is required", http.StatusBadRequest)
		return
	}

	// Validate employee ID format
	if !repositories.ValidateUUID(employeeID) {
		http.Error(w, "invalid employee UUID format", http.StatusBadRequest)
		return
	}

	// Check employee exists
	var exists bool
	err := h.DB.QueryRow("SELECT EXISTS(SELECT 1 FROM employees WHERE id = $1)", employeeID).Scan(&exists)
	if err != nil {
		log.Println("Employee existence check error:", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	if !exists {
		http.Error(w, "employee not found", http.StatusNotFound)
		return
	}

	records, err := repositories.GetAttendanceRecords(h.DB, nil, &employeeID, nil)
	if err != nil {
		if err.Error() == "employee not found" {
			http.Error(w, "employee not found", http.StatusNotFound)
			return
		}
		log.Println("Get employee attendance error:", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(records)
}
