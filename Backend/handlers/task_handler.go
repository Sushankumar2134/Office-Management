package handlers

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"io/ioutil"
	"log"
	"net/http"
	"strings"
	"time"

	"Officemanagement/backend/models"
	"Officemanagement/backend/repositories"
)

type TaskHandler struct {
	DB *sql.DB
}

func (h *TaskHandler) GetTasks(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	status := r.URL.Query().Get("status")

	tasks, err := repositories.GetTasks(h.DB, status)
	if err != nil {
		log.Println("Get tasks error:", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(tasks)
}

func (h *TaskHandler) CreateTask(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var req models.CreateTaskRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.Title == "" {
		http.Error(w, "Title is required", http.StatusBadRequest)
		return
	}

	if req.AssignedTo == "" {
		http.Error(w, "Assigned to is required", http.StatusBadRequest)
		return
	}

	// Validate priority
	validPriorities := map[string]bool{
		"LOW":    true,
		"MEDIUM": true,
		"HIGH":   true,
		"URGENT": true,
	}
	priorityUpper := strings.ToUpper(req.Priority)
	if !validPriorities[priorityUpper] {
		http.Error(w, "Invalid priority. Allowed: LOW, MEDIUM, HIGH, URGENT", http.StatusBadRequest)
		return
	}

	// Validate assigned_to references an existing employee with active user account
	exists, err := repositories.CheckAssignedToEmployee(h.DB, req.AssignedTo)
	if err != nil {
		log.Println("Check assigned to employee error:", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	if !exists {
		http.Error(w, "Assigned user must be an active employee", http.StatusBadRequest)
		return
	}

	// Get assigned_by from authenticated admin's X-User-ID header
	assignedBy := r.Header.Get("X-User-ID")
	if assignedBy == "" {
		http.Error(w, "User ID not found in authentication context", http.StatusUnauthorized)
		return
	}

	// Set default start date if not provided - use current date
	startDate := req.StartDate
	if startDate == "" {
		// Use today's date in YYYY-MM-DD format
		now := time.Now()
		startDate = now.Format("2006-01-02")
	}

	// Set due date - if not provided, default to same as start date or later
	dueDate := req.DueDate
	if dueDate == "" {
		dueDate = startDate
	}

	// Validate due_date >= start_date
	startDateParsed, err := time.Parse("2006-01-02", startDate)
	if err != nil {
		http.Error(w, "Invalid start date format, use YYYY-MM-DD", http.StatusBadRequest)
		return
	}

	dueDateParsed, err := time.Parse("2006-01-02", dueDate)
	if err != nil {
		http.Error(w, "Invalid due date format, use YYYY-MM-DD", http.StatusBadRequest)
		return
	}

	if dueDateParsed.Before(startDateParsed) {
		http.Error(w, "Due date must not be earlier than start date", http.StatusBadRequest)
		return
	}

	// Create task - assigned_by comes from authenticated admin
	taskID, err := repositories.CreateTask(
		h.DB,
		req.Title,
		req.Description,
		assignedBy,
		req.AssignedTo,
		req.DepartmentID,
		priorityUpper,
		"TODO",
		startDate,
		dueDate,
	)
	if err != nil {
		log.Println("Create task error:", err)
		http.Error(w, "Failed to create task", http.StatusInternalServerError)
		return
	}

	// Fetch the created task
	task, err := repositories.GetTaskByID(h.DB, taskID)
	if err != nil {
		http.Error(w, "Failed to fetch created task", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "Task created successfully",
		"task":    task,
	})
}

func (h *TaskHandler) GetTaskByID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	taskID := r.PathValue("id")
	if taskID == "" {
		http.Error(w, "Task ID is required", http.StatusBadRequest)
		return
	}

	task, err := repositories.GetTaskByID(h.DB, taskID)
	if err != nil {
		if err.Error() == "task not found" {
			http.Error(w, "Task not found", http.StatusNotFound)
			return
		}
		log.Println("Get task by ID error:", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(task)
}

func (h *TaskHandler) GetTasksSummary(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	summary, err := repositories.GetTaskSummary(h.DB)
	if err != nil {
		log.Println("Get tasks summary error:", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]int{
		"total_tasks": summary["pending"] + summary["in_progress"] + summary["review"] + summary["completed"],
		"pending":     summary["pending"],
		"in_progress": summary["in_progress"],
		"review":      summary["review"],
		"completed":   summary["completed"],
	})
}

func (h *TaskHandler) UpdateTask(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	taskID := r.PathValue("id")
	if taskID == "" {
		http.Error(w, "Task ID is required", http.StatusBadRequest)
		return
	}

	// Check if task exists
	_, err := repositories.GetTaskByID(h.DB, taskID)
	if err != nil {
		if err.Error() == "task not found" {
			http.Error(w, "Task not found", http.StatusNotFound)
			return
		}
		log.Println("Get task by ID error:", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	var req models.UpdateTaskRequest
	err = json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Build update values from provided fields only (partial update)
	// Get current task values to preserve omitted fields
	existingTask, err := repositories.GetTaskByID(h.DB, taskID)
	if err != nil {
		http.Error(w, "Task not found", http.StatusNotFound)
		return
	}

	// Start with existing values, override with provided values
	updateTitle := existingTask.Title
	updateDescription := existingTask.Description
	updateAssignedTo := existingTask.AssignedTo
	updateDepartmentID := existingTask.DepartmentID
	updatePriority := existingTask.Priority
	updateStatus := existingTask.Status
	updateStartDate := existingTask.StartDate
	updateDueDate := existingTask.DueDate

	// Override with provided values if not nil
	if req.Title != nil {
		updateTitle = *req.Title
	}
	if req.Description != nil {
		updateDescription = *req.Description
	}
	if req.AssignedTo != nil {
		// Validate assigned_to references an existing employee with active user account
		exists, err := repositories.CheckAssignedToEmployee(h.DB, *req.AssignedTo)
		if err != nil {
			log.Println("Check assigned to employee error:", err)
			http.Error(w, "Database error", http.StatusInternalServerError)
			return
		}
		if !exists {
			http.Error(w, "Assigned user must be an active employee", http.StatusBadRequest)
			return
		}
		updateAssignedTo = *req.AssignedTo
	}
	if req.DepartmentID != nil {
		updateDepartmentID = *req.DepartmentID
	}
	if req.Priority != nil {
		priorityUpper := strings.ToUpper(*req.Priority)
		validPriorities := map[string]bool{
			"LOW":    true,
			"MEDIUM": true,
			"HIGH":   true,
			"URGENT": true,
		}
		if !validPriorities[priorityUpper] {
			http.Error(w, "Invalid priority. Allowed: LOW, MEDIUM, HIGH, URGENT", http.StatusBadRequest)
			return
		}
		updatePriority = priorityUpper
	}
	if req.Status != nil {
		validStatuses := map[string]bool{
			"TODO":        true,
			"IN_PROGRESS": true,
			"REVIEW":      true,
			"COMPLETED":   true,
		}
		if !validStatuses[*req.Status] {
			http.Error(w, "Invalid status. Allowed: TODO, IN_PROGRESS, REVIEW, COMPLETED", http.StatusBadRequest)
			return
		}
		updateStatus = *req.Status
	}
	if req.StartDate != nil {
		// Validate YYYY-MM-DD format
		if len(*req.StartDate) != 10 {
			http.Error(w, "Invalid start date format, use YYYY-MM-DD", http.StatusBadRequest)
			return
		}
		updateStartDate = *req.StartDate
	}
	if req.DueDate != nil {
		// Validate YYYY-MM-DD format
		if len(*req.DueDate) != 10 {
			http.Error(w, "Invalid due date format, use YYYY-MM-DD", http.StatusBadRequest)
			return
		}
		// Validate due_date >= start_date
		startDateParsed, err := time.Parse("2006-01-02", updateStartDate)
		if err != nil {
			http.Error(w, "Invalid start date format", http.StatusBadRequest)
			return
		}
		dueDateParsed, err := time.Parse("2006-01-02", *req.DueDate)
		if err != nil {
			http.Error(w, "Invalid due date format", http.StatusBadRequest)
			return
		}
		if dueDateParsed.Before(startDateParsed) {
			http.Error(w, "Due date must not be earlier than start date", http.StatusBadRequest)
			return
		}
		updateDueDate = *req.DueDate
	}

	// Update task with only the fields that were provided/explicitly set
	err = repositories.UpdateTask(
		h.DB,
		taskID,
		updateTitle,
		updateDescription,
		updateAssignedTo,
		updateDepartmentID,
		updatePriority,
		updateStatus,
		updateStartDate,
		updateDueDate,
	)

	if err != nil {
		if err.Error() == "task not found" {
			http.Error(w, "Task not found", http.StatusNotFound)
			return
		}

		log.Println("Update task error:", err)
		http.Error(w, "Failed to update task", http.StatusInternalServerError)
		return
	}
	// Fetch the updated task
	task, err := repositories.GetTaskByID(h.DB, taskID)
	if err != nil {
		log.Println("Get updated task error:", err)
		http.Error(w, "Failed to fetch updated task", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "Task updated successfully",
		"task":    task,
	})
}

func (h *TaskHandler) DeleteTask(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	taskID := r.PathValue("id")
	if taskID == "" {
		http.Error(w, "Task ID is required", http.StatusBadRequest)
		return
	}

	// Check if task exists
	exists, err := repositories.TaskExists(h.DB, taskID)
	if err != nil {
		log.Println("Task exists check error:", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	if !exists {
		http.Error(w, "Task not found", http.StatusNotFound)
		return
	}

	err = repositories.DeleteTask(h.DB, taskID)
	if err != nil {
		log.Println("Delete task error:", err)
		http.Error(w, "Failed to delete task", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"message": "Task deleted successfully",
	})
}

func (h *TaskHandler) GetMyTasks(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		http.Error(w, "User ID not found in authentication context", http.StatusUnauthorized)
		return
	}

	status := r.URL.Query().Get("status")
	statusUpper := strings.ToUpper(status)

	// Validate status parameter
	statusParam := func() *string {
		if statusUpper == "TODO" || statusUpper == "IN_PROGRESS" || statusUpper == "REVIEW" || statusUpper == "COMPLETED" {
			return &statusUpper
		}
		if statusUpper != "" {
			// Nonempty invalid status -> 400
			http.Error(w, "Invalid status. Allowed: TODO, IN_PROGRESS, REVIEW, COMPLETED", http.StatusBadRequest)
			return nil
		}
		return nil
	}()

	// Check linked employee profile
	var exists bool
	err := h.DB.QueryRow("SELECT EXISTS (SELECT 1 FROM employees WHERE user_id = $1::uuid)", userID).Scan(&exists)
	if err != nil {
		log.Println("Employee profile check error:", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	if !exists {
		http.Error(w, "Employee profile not found", http.StatusNotFound)
		return
	}

	tasks, err := repositories.GetMyTasks(h.DB, userID, statusParam)
	if err != nil {
		log.Println("Get my tasks error:", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(tasks)
}

func (h *TaskHandler) GetMyTaskByID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	taskID := r.PathValue("id")
	if taskID == "" {
		http.Error(w, "Task ID is required", http.StatusBadRequest)
		return
	}

	// Validate UUID format
	if !repositories.ValidateUUID(taskID) {
		http.Error(w, "Invalid task UUID format", http.StatusBadRequest)
		return
	}

	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		http.Error(w, "User ID not found in authentication context", http.StatusUnauthorized)
		return
	}

	// Check linked employee profile
	var exists bool
	err := h.DB.QueryRow("SELECT EXISTS (SELECT 1 FROM employees WHERE user_id = $1::uuid)", userID).Scan(&exists)
	if err != nil {
		log.Println("Employee profile check error:", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	if !exists {
		http.Error(w, "Employee profile not found", http.StatusNotFound)
		return
	}

	task, err := repositories.GetMyTaskByID(h.DB, taskID, userID)
	if err != nil {
		if err.Error() == "task not found" {
			http.Error(w, "Task not found", http.StatusNotFound)
			return
		}
		log.Println("Get my task by ID error:", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(task)
}

func (h *TaskHandler) UpdateMyTaskStatus(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	taskID := r.PathValue("id")
	if taskID == "" {
		http.Error(w, "Task ID is required", http.StatusBadRequest)
		return
	}

	// Validate UUID format
	if !repositories.ValidateUUID(taskID) {
		http.Error(w, "Invalid task UUID format", http.StatusBadRequest)
		return
	}

	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		http.Error(w, "User ID not found in authentication context", http.StatusUnauthorized)
		return
	}

	// Check linked employee profile
	var exists bool
	err := h.DB.QueryRow("SELECT EXISTS (SELECT 1 FROM employees WHERE user_id = $1::uuid)", userID).Scan(&exists)
	if err != nil {
		log.Println("Employee profile check error:", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	if !exists {
		http.Error(w, "Employee profile not found", http.StatusNotFound)
		return
	}

	// Strict JSON decoding: reject unknown fields, multiple objects, trailing junk
	var raw []byte
	var ierr error
	raw, ierr = ioutil.ReadAll(r.Body)
	if ierr != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Decode with DisallowUnknownFields
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var req models.UpdateTaskStatusRequest
	decErr := dec.Decode(&req)
	if decErr != nil {
		if strings.HasSuffix(decErr.Error(), "unknown field") {
			http.Error(w, "Unknown field in request body", http.StatusBadRequest)
		} else if strings.HasSuffix(decErr.Error(), "end of file") || strings.HasSuffix(decErr.Error(), "multiple objects") {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
		} else {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
		}
		return
	}

	// Reject empty status
	if req.Status == "" {
		http.Error(w, "Status is required", http.StatusBadRequest)
		return
	}

	// Validate status
	validStatuses := map[string]bool{
		"TODO":        true,
		"IN_PROGRESS": true,
		"REVIEW":      true,
		"COMPLETED":   true,
	}
	if !validStatuses[req.Status] {
		http.Error(w, "Invalid status. Allowed: TODO, IN_PROGRESS, REVIEW, COMPLETED", http.StatusBadRequest)
		return
	}

	// Verify no restricted/unknown fields were present by checking the raw body
	// If the raw body contains fields other than "status", reject it
	var rawMap map[string]interface{}
	if err := json.Unmarshal(raw, &rawMap); err == nil {
		if len(rawMap) != 1 {
			http.Error(w, "Request body must contain only the 'status' field", http.StatusBadRequest)
			return
		}
		if _, ok := rawMap["status"]; !ok {
			http.Error(w, "Request body must contain only the 'status' field", http.StatusBadRequest)
			return
		}
	}

	task, err := repositories.UpdateMyTaskStatus(h.DB, taskID, userID, req.Status)
	if err != nil {
		if err.Error() == "task not found or does not belong to employee" {
			http.Error(w, "Task not found or does not belong to employee", http.StatusNotFound)
			return
		}
		log.Println("Update my task status error:", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "Task status updated successfully",
		"task":    task,
	})
}
