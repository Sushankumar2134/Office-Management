package handlers

import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"regexp"
	"strings"
	"unicode"

	"Officemanagement/backend/models"
	"Officemanagement/backend/repositories"
)

type ProfileHandler struct {
	DB *sql.DB
}

var restrictedFields = map[string]bool{
	"id":            true,
	"user_id":       true,
	"role":          true,
	"is_active":     true,
	"password":      true,
	"password_hash": true,
	"created_at":    true,
	"updated_at":    true,
}

var allowedFields = map[string]bool{
	"username": true,
	"email":    true,
}

type AllowError struct {
	Message    string
	StatusCode int
}

func validateJSONBody(body []byte) *AllowError {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(body, &raw); err != nil {
		return &AllowError{Message: "Invalid JSON", StatusCode: http.StatusBadRequest}
	}

	if len(raw) == 0 {
		return &AllowError{Message: "Empty JSON object", StatusCode: http.StatusBadRequest}
	}

	for key := range raw {
		key = strings.ToLower(strings.TrimSpace(key))
		if restrictedFields[key] {
			return &AllowError{Message: "Restricted field: " + key, StatusCode: http.StatusBadRequest}
		}
		if !allowedFields[key] {
			return &AllowError{Message: "Unknown field: " + key, StatusCode: http.StatusBadRequest}
		}
	}

	for _, rawVal := range raw {
		if rawVal == nil || (len(rawVal) > 0 && string(rawVal) == "null") {
			return &AllowError{Message: "Explicit null values are not allowed", StatusCode: http.StatusBadRequest}
		}
	}

	return nil
}

// validateEmployeeProfileJSONBody validates JSON body for employee profile updates.
// It allows exactly: username, email, phone. Rejects all Admin/HR restricted fields.
func validateEmployeeProfileJSONBody(body []byte) *AllowError {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(body, &raw); err != nil {
		return &AllowError{Message: "Invalid JSON", StatusCode: http.StatusBadRequest}
	}

	if len(raw) == 0 {
		return &AllowError{Message: "Empty JSON object", StatusCode: http.StatusBadRequest}
	}

	// Allow exactly: username, email, phone
	allowedEmployeeFields := map[string]bool{
		"username": true,
		"email":    true,
		"phone":    true,
	}

	for key := range raw {
		key = strings.ToLower(strings.TrimSpace(key))
		if restrictedFields[key] {
			return &AllowError{Message: "Restricted field: " + key, StatusCode: http.StatusBadRequest}
		}
		if !allowedEmployeeFields[key] {
			return &AllowError{Message: "Unknown field: " + key, StatusCode: http.StatusBadRequest}
		}
	}

	for _, rawVal := range raw {
		if rawVal == nil || (len(rawVal) > 0 && string(rawVal) == "null") {
			return &AllowError{Message: "Explicit null values are not allowed", StatusCode: http.StatusBadRequest}
		}
	}

	return nil
}

func (h *ProfileHandler) GetProfile(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		http.Error(w, "User ID not found in authentication context", http.StatusUnauthorized)
		return
	}

	profile, err := repositories.GetProfileByUserID(h.DB, userID)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			http.Error(w, "User not found", http.StatusNotFound)
			return
		}
		log.Println("Get profile error:", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"user_id":    profile.UserID,
		"username":   profile.Username,
		"email":      profile.Email,
		"role":       profile.Role,
		"is_active":  profile.IsActive,
		"created_at": profile.CreatedAt,
		"updated_at": profile.UpdatedAt,
	})
}

func (h *ProfileHandler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		http.Error(w, "User ID not found in authentication context", http.StatusUnauthorized)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Failed to read request body", http.StatusBadRequest)
		return
	}
	r.Body.Close()

	if len(body) == 0 {
		http.Error(w, "Request body is empty", http.StatusBadRequest)
		return
	}

	validateErr := validateJSONBody(body)
	if validateErr != nil {
		http.Error(w, validateErr.Message, validateErr.StatusCode)
		return
	}

	var req models.UpdateProfileRequest
	if err := json.Unmarshal(body, &req); err != nil {
		http.Error(w, "Invalid request format", http.StatusBadRequest)
		return
	}

	// Ensure at least one valid editable field is provided
	if req.Username == nil && req.Email == nil {
		http.Error(w, "At least one of username or email must be provided", http.StatusBadRequest)
		return
	}

	tx, err := h.DB.Begin()
	if err != nil {
		log.Println("Begin transaction error:", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()

	// Validate and check duplicates only for provided fields, within transaction
	if req.Username != nil {
		trimmedUsername := strings.TrimSpace(*req.Username)
		if trimmedUsername == "" {
			http.Error(w, "Username cannot be empty", http.StatusBadRequest)
			return
		}
		if len(trimmedUsername) > 30 {
			http.Error(w, "Username must not exceed 30 characters", http.StatusBadRequest)
			return
		}

		exists, err := repositories.CheckDuplicateUsername(h.DB, trimmedUsername, userID)
		if err != nil {
			log.Println("Check duplicate username error:", err)
			http.Error(w, "Database error", http.StatusInternalServerError)
			return
		}
		if exists {
			http.Error(w, "Username already taken by another user", http.StatusConflict)
			return
		}
		req.Username = &trimmedUsername
	}

	if req.Email != nil {
		trimmedEmail := strings.TrimSpace(*req.Email)
		if trimmedEmail == "" {
			http.Error(w, "Email cannot be empty", http.StatusBadRequest)
			return
		}
		if len(trimmedEmail) > 40 {
			http.Error(w, "Email must not exceed 40 characters", http.StatusBadRequest)
			return
		}
		emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
		if !emailRegex.MatchString(trimmedEmail) {
			http.Error(w, "Invalid email format", http.StatusBadRequest)
			return
		}

		exists, err := repositories.CheckDuplicateEmail(h.DB, trimmedEmail, userID)
		if err != nil {
			log.Println("Check duplicate email error:", err)
			http.Error(w, "Database error", http.StatusInternalServerError)
			return
		}
		if exists {
			http.Error(w, "Email already taken by another user", http.StatusConflict)
			return
		}
		req.Email = &trimmedEmail
	}

	updateErr := repositories.UpdateProfile(tx, userID, req.Username, req.Email)
	if updateErr != nil {
		// Check for unique constraint violation (e.g. duplicate username/email)
		if strings.Contains(updateErr.Error(), "unique constraint") || strings.Contains(updateErr.Error(), "duplicate key") {
			http.Error(w, "Username or email already taken by another user", http.StatusConflict)
			return
		}
		log.Println("Update profile error:", updateErr)
		http.Error(w, "Failed to update profile", http.StatusInternalServerError)
		return
	}

	if commitErr := tx.Commit(); commitErr != nil {
		log.Println("Commit transaction error:", commitErr)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	updatedProfile, err := repositories.GetProfileByUserID(h.DB, userID)
	if err != nil {
		log.Println("Get updated profile error:", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"user_id":    updatedProfile.UserID,
		"username":   updatedProfile.Username,
		"email":      updatedProfile.Email,
		"role":       updatedProfile.Role,
		"is_active":  updatedProfile.IsActive,
		"created_at": updatedProfile.CreatedAt,
		"updated_at": updatedProfile.UpdatedAt,
	})
}

func (h *ProfileHandler) GetMyEmployeeProfile(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		http.Error(w, "Unauthorized: missing user ID", http.StatusUnauthorized)
		return
	}

	// Reject client-supplied user_id or employee_id
	if r.URL.Query().Has("user_id") || r.URL.Query().Has("employee_id") {
		http.Error(w, "Bad Request: user_id and employee_id are not allowed as query parameters", http.StatusBadRequest)
		return
	}

	profile, err := repositories.GetMyEmployeeProfileByUserID(h.DB, userID)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			http.Error(w, "Employee profile not found", http.StatusNotFound)
			return
		}
		log.Println("Get my employee profile error:", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"user_id":      profile.UserID,
		"employee_id":  profile.EmployeeID,
		"username":     profile.Username,
		"email":        profile.Email,
		"role":         profile.Role,
		"is_active":    profile.IsActive,
		"full_name":    profile.FullName,
		"phone":        profile.Phone,
		"designation":  profile.Designation,
		"joining_date": profile.JoiningDate,
		"created_at":   profile.CreatedAt,
		"updated_at":   profile.UpdatedAt,
	})
}

func (h *ProfileHandler) UpdateMyEmployeeProfile(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		http.Error(w, "Unauthorized: missing user ID", http.StatusUnauthorized)
		return
	}

	// Reject client-supplied user_id, employee_id or id
	if r.URL.Query().Has("user_id") || r.URL.Query().Has("employee_id") || r.URL.Query().Has("id") {
		http.Error(w, "Bad Request: user_id, employee_id and id are not allowed as query parameters", http.StatusBadRequest)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Failed to read request body", http.StatusBadRequest)
		return
	}
	r.Body.Close()

	if len(body) == 0 {
		http.Error(w, "Request body is empty", http.StatusBadRequest)
		return
	}

	// Validate JSON body for employee profile (allows username, email, phone)
	validateErr := validateEmployeeProfileJSONBody(body)
	if validateErr != nil {
		http.Error(w, validateErr.Message, validateErr.StatusCode)
		return
	}

	var req models.UpdateEmployeeProfileRequest
	if err := json.Unmarshal(body, &req); err != nil {
		http.Error(w, "Invalid request format", http.StatusBadRequest)
		return
	}

	// Ensure at least one field is provided
	if req.Username == nil && req.Email == nil && req.Phone == nil {
		http.Error(w, "At least one of username, email or phone must be provided", http.StatusBadRequest)
		return
	}

	// Validate username if provided
	if req.Username != nil {
		trimmedUsername := strings.TrimSpace(*req.Username)
		if trimmedUsername == "" {
			http.Error(w, "Username cannot be empty", http.StatusBadRequest)
			return
		}
		if len(trimmedUsername) > 30 {
			http.Error(w, "Username must not exceed 30 characters", http.StatusBadRequest)
			return
		}
	}

	// Validate email if provided
	if req.Email != nil {
		trimmedEmail := strings.TrimSpace(*req.Email)
		if trimmedEmail == "" {
			http.Error(w, "Email cannot be empty", http.StatusBadRequest)
			return
		}
		if len(trimmedEmail) > 40 {
			http.Error(w, "Email must not exceed 40 characters", http.StatusBadRequest)
			return
		}
		emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
		if !emailRegex.MatchString(trimmedEmail) {
			http.Error(w, "Invalid email format", http.StatusBadRequest)
			return
		}
	}

	// Validate phone if provided
	if req.Phone != nil {
		trimmedPhone := strings.TrimSpace(*req.Phone)
		if trimmedPhone == "" {
			// Allow empty string to clear phone
		} else {
			// Reject alphabetic characters and invalid formats
			valid := true
			for _, r := range trimmedPhone {
				if !unicode.IsDigit(r) && r != '+' {
					valid = false
					break
				}
			}
			if !valid {
				http.Error(w, "Invalid phone format", http.StatusBadRequest)
				return
			}
		}
	}

	// Perform updates in a transaction
	tx, err := h.DB.Begin()
	if err != nil {
		log.Println("Begin transaction error:", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()

	// Validate duplicates only for provided fields within transaction
	if req.Username != nil {
		trimmedUsername := strings.TrimSpace(*req.Username)
		exists, err := repositories.CheckDuplicateUsernameForEmployee(h.DB, trimmedUsername, userID)
		if err != nil {
			log.Println("Check duplicate username error:", err)
			http.Error(w, "Database error", http.StatusInternalServerError)
			return
		}
		if exists {
			http.Error(w, "Username already taken by another user", http.StatusConflict)
			return
		}
	}

	if req.Email != nil {
		trimmedEmail := strings.TrimSpace(*req.Email)
		exists, err := repositories.CheckDuplicateEmailForEmployee(h.DB, trimmedEmail, userID)
		if err != nil {
			log.Println("Check duplicate email error:", err)
			http.Error(w, "Database error", http.StatusInternalServerError)
			return
		}
		if exists {
			http.Error(w, "Email already taken by another user", http.StatusConflict)
			return
		}
	}

	updateErr := repositories.UpdateMyEmployeeProfile(tx, userID, req.Username, req.Email, req.Phone)
	if updateErr != nil {
		log.Println("Update employee profile error:", updateErr)
		http.Error(w, "Failed to update employee profile", http.StatusInternalServerError)
		return
	}

	if commitErr := tx.Commit(); commitErr != nil {
		log.Println("Commit transaction error:", commitErr)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	// Fetch the complete updated profile
	updatedProfile, err := repositories.GetMyEmployeeProfileByUserID(h.DB, userID)
	if err != nil {
		log.Println("Get updated employee profile error:", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"user_id":      updatedProfile.UserID,
		"employee_id":  updatedProfile.EmployeeID,
		"username":     updatedProfile.Username,
		"email":        updatedProfile.Email,
		"role":         updatedProfile.Role,
		"is_active":    updatedProfile.IsActive,
		"full_name":    updatedProfile.FullName,
		"phone":        updatedProfile.Phone,
		"designation":  updatedProfile.Designation,
		"joining_date": updatedProfile.JoiningDate,
		"created_at":   updatedProfile.CreatedAt,
		"updated_at":   updatedProfile.UpdatedAt,
	})
}
