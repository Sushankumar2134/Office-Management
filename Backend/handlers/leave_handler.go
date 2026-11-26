package handlers

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"Officemanagement/backend/repositories"
)

type LeaveHandler struct {
	DB *sql.DB
}

type LeaveDecisionRequest struct {
	Remarks string `json:"remarks"`
}

func (h *LeaveHandler) GetLeaves(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	status := r.URL.Query().Get("status")

	var statusParam *string
	if status != "" {
		statusUpper := strings.ToUpper(status)
		validStatuses := map[string]bool{
			"PENDING":   true,
			"APPROVED":  true,
			"REJECTED":  true,
			"CANCELLED": true,
		}
		if !validStatuses[statusUpper] {
			http.Error(w, "Invalid status value. Allowed: PENDING, APPROVED, REJECTED, CANCELLED", http.StatusBadRequest)
			return
		}
		statusParam = &statusUpper
	}

	requests, err := repositories.GetLeaveRequests(h.DB, statusParam)
	if err != nil {
		log.Println("Get leaves error:", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(requests)
}

func (h *LeaveHandler) GetLeaveTypes(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	types, err := repositories.GetLeaveTypes(h.DB)
	if err != nil {
		log.Println("Get leave types error:", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(types)
}

func (h *LeaveHandler) GetLeaveBalance(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Extract employee ID from URL path
	path := r.URL.Path
	// Path format: /leaves/balance/{employee_id}
	parts := strings.Split(path, "/")
	if len(parts) < 4 {
		http.Error(w, "Employee ID is required", http.StatusBadRequest)
		return
	}
	employeeID := parts[3]

	// Validate employee ID is not empty
	if employeeID == "" {
		http.Error(w, "Employee ID is required", http.StatusBadRequest)
		return
	}

	// Validate employee exists in employees table
	var exists bool
	err := h.DB.QueryRow("SELECT EXISTS(SELECT 1 FROM employees WHERE id = $1)", employeeID).Scan(&exists)
	if err != nil {
		log.Println("Employee validation error:", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	if !exists {
		http.Error(w, "Employee not found", http.StatusNotFound)
		return
	}

	// Determine year - default to current calendar year
	year := time.Now().Year()

	// Check for optional year query parameter
	yearStr := r.URL.Query().Get("year")
	if yearStr != "" {
		// Parse and validate year
		parsedYear, err := strconv.Atoi(yearStr)
		if err != nil || parsedYear < 1900 || parsedYear > 2100 {
			http.Error(w, "Invalid year parameter, use YYYY format", http.StatusBadRequest)
			return
		}
		year = parsedYear
	}

	// Get leave balance
	balance, err := repositories.GetLeaveBalance(h.DB, employeeID, year)
	if err != nil {
		log.Println("Get leave balance error:", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"employee_id": employeeID,
		"year":        year,
		"balances":    balance,
	})
}

func (h *LeaveHandler) GetLeaveSummary(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	summary, err := repositories.GetLeaveSummary(h.DB)
	if err != nil {
		log.Println("Get leave summary error:", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]int{
		"total_requests": summary.TotalRequests,
		"pending":        summary.Pending,
		"approved":       summary.Approved,
		"rejected":       summary.Rejected,
		"cancelled":      summary.Cancelled,
	})
}

func (h *LeaveHandler) GetLeaveByID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Leave request ID is required", http.StatusBadRequest)
		return
	}

	request, err := repositories.GetLeaveByID(h.DB, id)
	if err != nil {
		if err.Error() == "leave request not found" {
			http.Error(w, "Leave request not found", http.StatusNotFound)
			return
		}
		log.Println("Get leave by ID error:", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(request)
}

func (h *LeaveHandler) ApproveLeave(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Leave request ID is required", http.StatusBadRequest)
		return
	}

	var req LeaveDecisionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	hrUserID := r.Header.Get("X-User-ID")
	err := repositories.ApproveLeave(h.DB, id, hrUserID, req.Remarks)
	if err != nil {
		if err.Error() == "leave request not found" {
			http.Error(w, "Leave request not found", http.StatusNotFound)
			return
		}
		if err.Error() == "leave request is not pending" {
			http.Error(w, "Leave request is not PENDING", http.StatusConflict)
			return
		}
		log.Println("Approve leave error:", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	updated, err := repositories.GetLeaveByID(h.DB, id)
	if err != nil {
		log.Println("Get updated leave error:", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(updated)
}

func (h *LeaveHandler) RejectLeave(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Leave request ID is required", http.StatusBadRequest)
		return
	}

	var req LeaveDecisionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	hrUserID := r.Header.Get("X-User-ID")
	err := repositories.RejectLeave(h.DB, id, hrUserID, req.Remarks)
	if err != nil {
		if err.Error() == "leave request not found" {
			http.Error(w, "Leave request not found", http.StatusNotFound)
			return
		}
		if err.Error() == "leave request is not pending" {
			http.Error(w, "Leave request is not PENDING", http.StatusConflict)
			return
		}
		log.Println("Reject leave error:", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	updated, err := repositories.GetLeaveByID(h.DB, id)
	if err != nil {
		log.Println("Get updated leave error:", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(updated)
}

func (h *LeaveHandler) ApplyLeave(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var req struct {
		LeaveTypeID string `json:"leave_type_id"`
		StartDate   string `json:"start_date"`
		EndDate     string `json:"end_date"`
		Reason      string `json:"reason"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	employeeUserID := r.Header.Get("X-User-ID")

	leaveReq, err := repositories.ApplyLeave(h.DB, employeeUserID, req.LeaveTypeID, req.StartDate, req.EndDate, req.Reason)
	if err != nil {
		if strings.Contains(err.Error(), "overlapping") {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		if strings.Contains(err.Error(), "not active") {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		log.Println("Apply leave error:", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(leaveReq)
}

func (h *LeaveHandler) GetMyLeaves(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	employeeUserID := r.Header.Get("X-User-ID")

	status := r.URL.Query().Get("status")
	var statusParam *string
	if status != "" {
		statusUpper := strings.ToUpper(status)
		validStatuses := map[string]bool{
			"PENDING":   true,
			"APPROVED":  true,
			"REJECTED":  true,
			"CANCELLED": true,
		}
		if !validStatuses[statusUpper] {
			http.Error(w, "Invalid status value. Allowed: PENDING, APPROVED, REJECTED, CANCELLED", http.StatusBadRequest)
			return
		}
		statusParam = &statusUpper
	}

	requests, err := repositories.GetMyLeaves(h.DB, employeeUserID, statusParam)
	if err != nil {
		log.Println("Get my leaves error:", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(requests)
}

func (h *LeaveHandler) GetMyLeaveByID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Leave request ID is required", http.StatusBadRequest)
		return
	}

	employeeUserID := r.Header.Get("X-User-ID")

	leaveReq, err := repositories.GetMyLeaveByID(h.DB, id, employeeUserID)
	if err != nil {
		if err.Error() == "leave request not found" {
			http.Error(w, "Leave request not found", http.StatusNotFound)
			return
		}
		log.Println("Get my leave by ID error:", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(leaveReq)
}

func (h *LeaveHandler) GetEmployeeLeaveTypes(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	types, err := repositories.GetEmployeeLeaveTypes(h.DB)
	if err != nil {
		log.Println("Get employee leave types error:", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(types)
}

func (h *LeaveHandler) GetMyLeaveBalance(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	employeeUserID := r.Header.Get("X-User-ID")

	// Determine year - default to current calendar year
	year := time.Now().Year()
	yearStr := r.URL.Query().Get("year")
	if yearStr != "" {
		parsedYear, err := strconv.Atoi(yearStr)
		if err != nil || parsedYear < 1900 || parsedYear > 2100 {
			http.Error(w, "Invalid year parameter, use YYYY format", http.StatusBadRequest)
			return
		}
		year = parsedYear
	}

	balance, err := repositories.GetMyLeaveBalance(h.DB, employeeUserID, year)
	if err != nil {
		log.Println("Get my leave balance error:", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"employee_id": employeeUserID,
		"year":        year,
		"balances":    balance,
	})
}

func (h *LeaveHandler) CancelMyLeave(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Leave request ID is required", http.StatusBadRequest)
		return
	}

	employeeUserID := r.Header.Get("X-User-ID")

	leaveReq, err := repositories.CancelLeaveRequest(h.DB, id, employeeUserID)
	if err != nil {
		if err.Error() == "leave request not found or cannot be cancelled" {
			http.Error(w, "Leave request not found or cannot be cancelled", http.StatusNotFound)
			return
		}
		if strings.Contains(err.Error(), "cannot be cancelled") {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		log.Println("Cancel my leave error:", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(leaveReq)
}
