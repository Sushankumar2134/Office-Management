package handlers

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"

	"Officemanagement/backend/models"
	"Officemanagement/backend/repositories"
)

type EmployeeHandler struct {
	DB *sql.DB
}

func (h *EmployeeHandler) GetUnlinkedUsers(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	users, err := repositories.GetUnlinkedUsers(h.DB)
	if err != nil {
		log.Println("Get unlinked users error:", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(users)
}

func (h *EmployeeHandler) CreateEmployee(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var req models.CreateEmployeeRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.FullName == "" {
		http.Error(w, "Full name is required", http.StatusBadRequest)
		return
	}

	if req.JoiningDate == "" {
		http.Error(w, "Joining date is required", http.StatusBadRequest)
		return
	}

	// Check if user exists
	_, err = repositories.GetByID(h.DB, req.UserID)
	if err != nil {
		if err.Error() == "user not found" {
			http.Error(w, "User not found", http.StatusBadRequest)
			return
		}
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	// Get user details to check role
	user, err := repositories.GetByID(h.DB, req.UserID)
	if err != nil {
		http.Error(w, "User not found", http.StatusBadRequest)
		return
	}

	// Check role case-insensitively
	if user.Role != "employee" && user.Role != "Employee" {
		http.Error(w, "User role must be employee", http.StatusBadRequest)
		return
	}

	// Check if employee profile already exists
	exists, err := repositories.CheckEmployeeByUserID(h.DB, req.UserID)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	if exists {
		http.Error(w, "Employee profile already exists for this user", http.StatusConflict)
		return
	}

	// Create employee profile
	employeeID, err := repositories.CreateEmployee(
		h.DB,
		req.UserID,
		req.FullName,
		user.Email,
		req.Phone,
		req.Designation,
		req.JoiningDate,
	)

	if err != nil {
		log.Println("Create employee error:", err)
		http.Error(w, "Failed to create employee profile", http.StatusInternalServerError)
		return
	}

	// Fetch the created employee
	employee, err := repositories.GetEmployeeByID(h.DB, employeeID)
	if err != nil {
		http.Error(w, "Failed to fetch created employee", http.StatusInternalServerError)
		return
	}

	response := map[string]interface{}{
		"message":  "Employee created successfully",
		"employee": employee,
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

func (h *EmployeeHandler) GetEmployees(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	employees, err := repositories.GetEmployees(h.DB)
	if err != nil {
		log.Println("Get employees error:", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(employees)
}

func (h *EmployeeHandler) GetEmployeeByID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	employeeID := r.PathValue("id")
	if employeeID == "" {
		http.Error(w, "Employee ID is required", http.StatusBadRequest)
		return
	}

	employee, err := repositories.GetEmployeeByID(h.DB, employeeID)
	if err != nil {
		if err.Error() == "employee not found" {
			http.Error(w, "Employee not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(employee)
}

func (h *EmployeeHandler) UpdateEmployee(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	employeeID := r.PathValue("id")
	if employeeID == "" {
		http.Error(w, "Employee ID is required", http.StatusBadRequest)
		return
	}

	// Check if employee exists
	_, err := repositories.GetEmployeeByID(h.DB, employeeID)
	if err != nil {
		if err.Error() == "employee not found" {
			http.Error(w, "Employee not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	var req models.UpdateEmployeeRequest
	err = json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	err = repositories.UpdateEmployee(h.DB, employeeID, req.FullName, req.Phone, req.Designation, req.JoiningDate)
	if err != nil {
		if err.Error() == "employee not found" {
			http.Error(w, "Employee not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to update employee", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"message": "Employee updated successfully",
	})
}

func (h *EmployeeHandler) DeleteEmployee(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	employeeID := r.PathValue("id")
	if employeeID == "" {
		http.Error(w, "Employee ID is required", http.StatusBadRequest)
		return
	}

	// Check if employee exists
	_, err := repositories.GetEmployeeByID(h.DB, employeeID)
	if err != nil {
		if err.Error() == "employee not found" {
			http.Error(w, "Employee not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	// TODO: Check for foreign key dependencies before deletion
	// For now, we'll just delete and hope no cascading deletes
	err = repositories.DeleteEmployee(h.DB, employeeID)
	if err != nil {
		if err.Error() == "employee not found" {
			http.Error(w, "Employee not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to delete employee", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"message":     "Employee deleted successfully",
		"employee_id": employeeID,
	})
}
