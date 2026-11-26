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

type NotificationHandler struct {
	DB *sql.DB
}

func (h *NotificationHandler) GetRecipients(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Read authenticated role from header (set by MakeAuthMiddleware)
	userRole := strings.ToUpper(r.Header.Get("X-User-Role"))

	var users []models.UserSimple
	var err error

	if userRole == "HR" {
		// HR can only see active employee recipients
		users, err = repositories.GetEmployeeRecipients(h.DB)
	} else {
		// Admin sees existing recipients (active employees + active HR, exclude Admin)
		users, err = repositories.GetRecipients(h.DB)
	}

	if err != nil {
		log.Println("Get recipients error:", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(users)
}

func (h *NotificationHandler) SendNotification(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var req models.NotificationRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Normalize recipient_type and notification_type to uppercase
	recipientType := strings.ToUpper(strings.TrimSpace(req.RecipientType))
	notificationType := strings.ToUpper(strings.TrimSpace(req.Type))

	// Read authenticated role from header (set by MakeAuthMiddleware)
	// This does NOT trust role values from the JSON request body
	authenticatedRole := strings.ToUpper(r.Header.Get("X-User-Role"))

	// Validate HR recipient eligibility based on authenticated role
	// HR can only use INDIVIDUAL and ALL_EMPLOYEE recipient types
	// HR cannot use HR or ALL recipient types
	if authenticatedRole == "HR" {
		if recipientType == "HR" || recipientType == "ALL" {
			http.Error(w, "Forbidden: HR users cannot send notifications with recipient_type HR or ALL", http.StatusForbidden)
			return
		}
	}

	// Validate recipient_type
	validRecipientTypes := map[string]bool{
		"INDIVIDUAL":    true,
		"ALL_EMPLOYEES": true,
		"HR":            true,
		"ALL":           true,
	}
	if !validRecipientTypes[recipientType] {
		http.Error(w, "Invalid recipient_type. Allowed: INDIVIDUAL, ALL_EMPLOYEES, HR, ALL", http.StatusBadRequest)
		return
	}

	// Validate notification_type
	validNotificationTypes := map[string]bool{
		"GENERAL":      true,
		"ANNOUNCEMENT": true,
		"REMINDER":     true,
		"ALERT":        true,
	}
	if !validNotificationTypes[notificationType] {
		http.Error(w, "Invalid notification_type. Allowed: GENERAL, ANNOUNCEMENT, REMINDER, ALERT", http.StatusBadRequest)
		return
	}

	// Validate title and message are not empty after trimming
	title := strings.TrimSpace(req.Title)
	message := strings.TrimSpace(req.Message)

	if title == "" {
		http.Error(w, "Title is required and cannot be empty", http.StatusBadRequest)
		return
	}

	if message == "" {
		http.Error(w, "Message is required and cannot be empty", http.StatusBadRequest)
		return
	}

	// Validate title length (VARCHAR column limit)
	if len(title) > 100 {
		http.Error(w, "Title must not exceed 100 characters", http.StatusBadRequest)
		return
	}

	// Validate notification_type length
	if len(notificationType) > 20 {
		http.Error(w, "Notification type must not exceed 20 characters", http.StatusBadRequest)
		return
	}

	// Handle recipient selection based on recipient_type
	var recipientUsers []models.UserSimple
	var notificationRecipientIDs []string

	switch recipientType {
	case "INDIVIDUAL":
		// user_id is required
		userID := req.UserID
		if userID == "" {
			http.Error(w, "user_id is required for INDIVIDUAL recipient type", http.StatusBadRequest)
			return
		}

		// Validate UUID format
		if !repositories.ValidateUUID(userID) {
			http.Error(w, "Invalid user_id format", http.StatusBadRequest)
			return
		}

		// Verify user exists
		exists, err := repositories.UserExists(h.DB, userID)
		if err != nil {
			log.Println("User exists check error:", err)
			http.Error(w, "Database error", http.StatusInternalServerError)
			return
		}
		if !exists {
			http.Error(w, "User not found", http.StatusNotFound)
			return
		}

		// Get user details from database to check role and active status
		// Use case-insensitive role comparison
		var user models.UserSimple
		err = h.DB.QueryRow(`
			SELECT u.id, u.username, COALESCE(e.full_name, ''), u.email, u.role
			FROM users u
			LEFT JOIN employees e ON u.id = e.user_id
			WHERE u.id = $1
		`, userID).Scan(
			&user.UserID,
			&user.Username,
			&user.FullName,
			&user.Email,
			&user.Role,
		)
		if err != nil {
			log.Println("Get user details error:", err)
			http.Error(w, "Database error", http.StatusInternalServerError)
			return
		}

		// Verify role is employee (case-insensitive)
		// Do not trust role values from JSON request body
		if strings.ToUpper(user.Role) != "EMPLOYEE" {
			http.Error(w, "User role must be employee", http.StatusBadRequest)
			return
		}

		// Verify user is active
		// The user query includes the LEFT JOIN with employees, but is_active check
		// We need to ensure the user is active. The existing GetRecipients query filters is_active = true.
		// Check is_active from the users table
		var isActive bool
		err2 := h.DB.QueryRow("SELECT is_active FROM users WHERE id = $1", userID).Scan(&isActive)
		if err2 != nil {
			log.Println("Get is_active error:", err2)
			http.Error(w, "Database error", http.StatusInternalServerError)
			return
		}
		if !isActive {
			http.Error(w, "User is inactive and cannot receive notifications", http.StatusForbidden)
			return
		}

		recipientUsers = []models.UserSimple{user}
		notificationRecipientIDs = []string{userID}

	case "ALL_EMPLOYEES":
		// Fetch all active employees
		// For HR: enforce eligibility server-side at insertion time
		// For Admin: existing behavior
		var err error
		recipientUsers, err = repositories.GetEmployeeRecipients(h.DB)
		if err != nil {
			log.Println("Get employee recipients error:", err)
			http.Error(w, "Database error", http.StatusInternalServerError)
			return
		}
		// notificationRecipientIDs will be built from recipientUsers below
		// The existing GetRecipients already filters to employee role + is_active = true
		// GetEmployeeRecipients does the same but specifically for employees only
		notificationRecipientIDs = make([]string, len(recipientUsers))
		for i, u := range recipientUsers {
			notificationRecipientIDs[i] = u.UserID
		}

	case "HR":
		// Fetch single active HR user (existing behavior)
		hrCount, err := repositories.GetHRCount(h.DB)
		if err != nil {
			log.Println("Get HR count error:", err)
			http.Error(w, "Database error", http.StatusInternalServerError)
			return
		}

		if hrCount == 0 {
			http.Error(w, "No active HR user found", http.StatusNotFound)
			return
		}

		if hrCount > 1 {
			http.Error(w, "Multiple active HR users exist", http.StatusConflict)
			return
		}

		// Get the single HR user
		rows, err := h.DB.Query(`
			SELECT u.id, u.username, COALESCE(e.full_name, ''), u.email, u.role
			FROM users u
			LEFT JOIN employees e ON u.id = e.user_id
			WHERE LOWER(u.role) = 'hr' AND u.is_active = true
		`)
		if err != nil {
			log.Println("Get HR user error:", err)
			http.Error(w, "Database error", http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		if !rows.Next() {
			http.Error(w, "No active HR user found", http.StatusNotFound)
			return
		}

		var hrUser models.UserSimple
		var fullName sql.NullString
		err = rows.Scan(
			&hrUser.UserID,
			&hrUser.Username,
			&fullName,
			&hrUser.Email,
			&hrUser.Role,
		)
		if err != nil {
			log.Println("HR user scan error:", err)
			http.Error(w, "Database error", http.StatusInternalServerError)
			return
		}
		if fullName.Valid {
			hrUser.FullName = fullName.String
		}

		recipientUsers = []models.UserSimple{hrUser}
		notificationRecipientIDs = []string{hrUser.UserID}

	case "ALL":
		// Fetch all active employees and the single active HR user (existing behavior)
		hrCount, err := repositories.GetHRCount(h.DB)
		if err != nil {
			log.Println("Get HR count error:", err)
			http.Error(w, "Database error", http.StatusInternalServerError)
			return
		}

		if hrCount == 0 {
			http.Error(w, "No active HR user found", http.StatusNotFound)
			return
		}

		if hrCount > 1 {
			http.Error(w, "Multiple active HR users exist", http.StatusConflict)
			return
		}

		// Get all active employees
		employeeUsers, err := repositories.GetRecipients(h.DB)
		if err != nil {
			log.Println("Get recipients error:", err)
			http.Error(w, "Database error", http.StatusInternalServerError)
			return
		}

		// Filter to only employee role (exclude HR)
		var allUsers []models.UserSimple
		for _, u := range employeeUsers {
			if strings.ToUpper(u.Role) == "EMPLOYEE" {
				allUsers = append(allUsers, u)
			}
		}

		// Get the single HR user
		rows, err := h.DB.Query(`
			SELECT u.id, u.username, COALESCE(e.full_name, ''), u.email, u.role
			FROM users u
			LEFT JOIN employees e ON u.id = e.user_id
			WHERE LOWER(u.role) = 'hr' AND u.is_active = true
		`)
		if err != nil {
			log.Println("Get HR user error:", err)
			http.Error(w, "Database error", http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		var hrUser models.UserSimple
		var fullName sql.NullString
		if rows.Next() {
			err = rows.Scan(
				&hrUser.UserID,
				&hrUser.Username,
				&fullName,
				&hrUser.Email,
				&hrUser.Role,
			)
			if err != nil {
				log.Println("HR user scan error:", err)
				http.Error(w, "Database error", http.StatusInternalServerError)
				return
			}
			if fullName.Valid {
				hrUser.FullName = fullName.String
			}
		}
		rows.Close()

		allUsers = append(allUsers, hrUser)
		notificationRecipientIDs = make([]string, len(allUsers))
		for i, u := range allUsers {
			notificationRecipientIDs[i] = u.UserID
		}

		recipientUsers = allUsers
	}

	// Check that we have eligible recipients
	if len(notificationRecipientIDs) == 0 {
		http.Error(w, "No eligible recipients found", http.StatusNotFound)
		return
	}

	// Build notification records for each recipient
	var notifications []models.Notification
	for _, userID := range notificationRecipientIDs {
		notifications = append(notifications, models.Notification{
			UserID:    userID,
			Title:     title,
			Message:   message,
			Type:      notificationType,
			IsRead:    false,
			CreatedAt: time.Now().Format("2006-01-02 15:04:05"),
		})
	}

	// Insert notifications using transaction
	inserted, err := repositories.InsertNotifications(h.DB, notifications)
	if err != nil {
		log.Println("Insert notifications error:", err)
		http.Error(w, "Failed to send notifications", http.StatusInternalServerError)
		return
	}

	response := map[string]interface{}{
		"message":            "Notifications sent successfully",
		"recipient_type":     recipientType,
		"notifications_sent": inserted,
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

func (h *NotificationHandler) GetMyNotifications(w http.ResponseWriter, r *http.Request) {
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

	isReadStr := r.URL.Query().Get("is_read")
	var isReadFilter *bool
	if isReadStr != "" {
		if isReadStr == "true" {
			b := true
			isReadFilter = &b
		} else if isReadStr == "false" {
			b := false
			isReadFilter = &b
		}
	}

	typeStr := r.URL.Query().Get("type")
	var typeFilter *string
	if typeStr != "" {
		typeFilter = &typeStr
	}

	notifications, err := repositories.GetMyNotifications(h.DB, userID, isReadFilter, typeFilter)
	if err != nil {
		if strings.Contains(err.Error(), "invalid notification type") {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		log.Println("Get my notifications error:", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(notifications)
}

func (h *NotificationHandler) GetMyNotificationByID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		http.Error(w, "Unauthorized: missing user ID", http.StatusUnauthorized)
		return
	}

	notificationID := r.PathValue("id")
	if notificationID == "" {
		http.Error(w, "notification ID is required", http.StatusBadRequest)
		return
	}

	if !repositories.ValidateUUID(notificationID) {
		http.Error(w, "invalid notification UUID format", http.StatusBadRequest)
		return
	}

	notification, err := repositories.GetMyNotificationByID(h.DB, notificationID, userID)
	if err != nil {
		if err.Error() == "invalid notification UUID format" {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if err.Error() == "notification not found" {
			http.Error(w, "Notification not found", http.StatusNotFound)
			return
		}
		log.Println("Get my notification by ID error:", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(notification)
}

func (h *NotificationHandler) GetMyUnreadCount(w http.ResponseWriter, r *http.Request) {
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

	count, err := repositories.GetMyUnreadCount(h.DB, userID)
	if err != nil {
		log.Println("Get my unread count error:", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]int{
		"unread_count": count,
	})
}

func (h *NotificationHandler) MarkMyNotificationAsRead(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		http.Error(w, "Unauthorized: missing user ID", http.StatusUnauthorized)
		return
	}

	notificationID := r.PathValue("id")
	if notificationID == "" {
		http.Error(w, "notification ID is required", http.StatusBadRequest)
		return
	}

	if !repositories.ValidateUUID(notificationID) {
		http.Error(w, "invalid notification UUID format", http.StatusBadRequest)
		return
	}

	// Reject non-empty request body
	if r.Method == http.MethodPatch && r.Body != nil {
		var dummy models.NotificationRequest
		if err := json.NewDecoder(r.Body).Decode(&dummy); err == nil && dummy.Title != "" || dummy.Message != "" || dummy.Type != "" || dummy.UserID != "" {
			http.Error(w, "Bad Request: request body must be empty", http.StatusBadRequest)
			return
		}
	}

	notification, err := repositories.MarkMyNotificationAsRead(h.DB, notificationID, userID)
	if err != nil {
		if err.Error() == "invalid notification UUID format" {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if err.Error() == "notification not found or does not belong to you" {
			http.Error(w, "Notification not found", http.StatusNotFound)
			return
		}
		log.Println("Mark my notification as read error:", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "Notification marked as read",
		"notification": map[string]interface{}{
			"id":          notification.ID,
			"user_id":     notification.UserID,
			"title":       notification.Title,
			"message":     notification.Message,
			"notification_type": notification.Type,
			"is_read":     notification.IsRead,
			"created_at":  notification.CreatedAt,
		},
	})
}

func (h *NotificationHandler) MarkAllMyNotificationsAsRead(w http.ResponseWriter, r *http.Request) {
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

	// Reject non-empty request body
	if r.Method == http.MethodPatch && r.Body != nil {
		var dummy models.NotificationRequest
		if err := json.NewDecoder(r.Body).Decode(&dummy); err == nil && dummy.Title != "" || dummy.Message != "" || dummy.Type != "" || dummy.UserID != "" {
			http.Error(w, "Bad Request: request body must be empty", http.StatusBadRequest)
			return
		}
	}

	updatedCount, err := repositories.MarkAllMyNotificationsAsRead(h.DB, userID)
	if err != nil {
		log.Println("Mark all my notifications as read error:", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "All notifications marked as read",
		"updated_count": updatedCount,
	})
}
