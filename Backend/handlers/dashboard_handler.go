package handlers

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"Officemanagement/backend/models"
	"Officemanagement/backend/repositories"
)

type DashboardHandler struct {
	DB *sql.DB
}

func (h *DashboardHandler) GetDashboard(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	employeeOverview, err := repositories.GetEmployeeOverview(h.DB)
	if err != nil {
		log.Println("Error fetching employee overview:", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	taskOverview, err := repositories.GetTaskOverview(h.DB)
	if err != nil {
		log.Println("Error fetching task overview:", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	leaveOverview, err := repositories.GetLeaveOverview(h.DB)
	if err != nil {
		log.Println("Error fetching leave overview:", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	recentTasks, err := repositories.GetRecentTasks(h.DB)
	if err != nil {
		log.Println("Error fetching recent tasks:", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	recentLeaveRequests, err := repositories.GetRecentLeaveRequests(h.DB)
	if err != nil {
		log.Println("Error fetching recent leave requests:", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	recentNotifications, err := repositories.GetRecentNotifications(h.DB)
	if err != nil {
		log.Println("Error fetching recent notifications:", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	response := models.DashboardResponse{
		EmployeeOverview:    employeeOverview,
		TaskOverview:        taskOverview,
		LeaveOverview:       leaveOverview,
		RecentTasks:         recentTasks,
		RecentLeaveRequests: recentLeaveRequests,
		RecentNotifications: recentNotifications,
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

func (h *DashboardHandler) GetHRDashboard(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	employeeOverview, err := repositories.GetEmployeeOverview(h.DB)
	if err != nil {
		log.Println("Error fetching employee overview:", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	leaveOverview, err := repositories.GetLeaveOverview(h.DB)
	if err != nil {
		log.Println("Error fetching leave overview:", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	attendanceOverview, err := repositories.GetAttendanceOverview(h.DB)
	if err != nil {
		log.Println("Error fetching attendance overview:", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	response := models.HRDashboardResponse{
		TotalEmployees:       employeeOverview.TotalEmployees,
		PendingLeaveRequests: leaveOverview.Pending,
		AttendanceOverview:   attendanceOverview,
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

func (h *DashboardHandler) GetEmployeeDashboard(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Read verified authenticated user ID
	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		http.Error(w, "Unauthorized: missing user ID", http.StatusUnauthorized)
		return
	}

	// Reject client-supplied identity query parameters
	if r.URL.Query().Has("user_id") || r.URL.Query().Has("employee_id") || r.URL.Query().Has("id") {
		http.Error(w, "Bad Request: user_id, employee_id and id are not allowed as query parameters", http.StatusBadRequest)
		return
	}

	// Resolve the complete dashboard data
	response, err := repositories.GetEmployeeDashboard(h.DB, userID)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			http.Error(w, "Employee profile not found", http.StatusNotFound)
			return
		}
		log.Println("Get employee dashboard error:", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}
