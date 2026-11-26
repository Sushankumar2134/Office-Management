package repositories

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"regexp"
	"strings"

	"Officemanagement/backend/models"
)

var getRecipientsQuery = `
SELECT
    u.id AS user_id,
    u.username,
    COALESCE(e.full_name, '') AS full_name,
    u.email,
    u.role
FROM users u
LEFT JOIN employees e ON u.id = e.user_id
WHERE LOWER(u.role) IN ('employee', 'hr')
  AND u.is_active = true
  AND LOWER(u.role) != 'admin';
`

var insertNotificationQuery = `
INSERT INTO notifications (id, user_id, title, message, notification_type, is_read, created_at)
VALUES (gen_random_uuid(), $1, $2, $3, $4, false, CURRENT_TIMESTAMP)
RETURNING id;
`

var checkUserExistsQuery = `
SELECT EXISTS(SELECT 1 FROM users WHERE id = $1);
`

var checkHRCountQuery = `
SELECT COUNT(*) FROM users WHERE LOWER(role) = 'hr' AND is_active = true;
`

var getEmployeeRecipientsQuery = `
SELECT
    u.id AS user_id,
    u.username,
    COALESCE(e.full_name, '') AS full_name,
    u.email,
    u.role
FROM users u
LEFT JOIN employees e ON u.id = e.user_id
WHERE LOWER(u.role) = 'employee'
AND u.is_active = true;
`

var validateUUIDPattern = `^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`

func GetRecipients(db *sql.DB) ([]models.UserSimple, error) {
	rows, err := db.Query(getRecipientsQuery)
	if err != nil {
		log.Printf("Error fetching recipients: %v", err)
		return nil, fmt.Errorf("error fetching recipients: %w", err)
	}
	defer rows.Close()

	users := make([]models.UserSimple, 0)

	for rows.Next() {
		var u models.UserSimple
		var fullName sql.NullString

		err := rows.Scan(
			&u.UserID,
			&u.Username,
			&fullName,
			&u.Email,
			&u.Role,
		)
		if err != nil {
			log.Printf("Error scanning recipient: %v", err)
			return nil, fmt.Errorf("error scanning recipient: %w", err)
		}

		if fullName.Valid {
			u.FullName = fullName.String
		}

		users = append(users, u)
	}

	if err = rows.Err(); err != nil {
		log.Printf("Error after iterating recipients: %v", err)
		return nil, fmt.Errorf("error after iterating recipients: %w", err)
	}

	return users, nil
}

func ValidateUUID(uuid string) bool {
	matched, _ := regexp.MatchString(validateUUIDPattern, uuid)
	return matched
}

func GetHRCount(db *sql.DB) (int, error) {
	var count int
	row := db.QueryRow(checkHRCountQuery)
	err := row.Scan(&count)
	if err != nil {
		log.Printf("Error checking HR count: %v", err)
		return 0, fmt.Errorf("error checking HR count: %w", err)
	}
	return count, nil
}

func UserExists(db *sql.DB, userID string) (bool, error) {
	var exists bool
	row := db.QueryRow(checkUserExistsQuery, userID)
	err := row.Scan(&exists)
	if err != nil {
		log.Printf("Error checking user exists: %v", err)
		return false, fmt.Errorf("error checking user exists: %w", err)
	}
	return exists, nil
}

func GetEmployeeRecipients(db *sql.DB) ([]models.UserSimple, error) {
	rows, err := db.Query(getEmployeeRecipientsQuery)
	if err != nil {
		log.Printf("Error fetching employee recipients: %v", err)
		return nil, fmt.Errorf("error fetching employee recipients: %w", err)
	}
	defer rows.Close()

	users := make([]models.UserSimple, 0)

	for rows.Next() {
		var u models.UserSimple
		var fullName sql.NullString

		err := rows.Scan(
			&u.UserID,
			&u.Username,
			&fullName,
			&u.Email,
			&u.Role,
		)
		if err != nil {
			log.Printf("Error scanning employee recipient: %v", err)
			return nil, fmt.Errorf("error scanning employee recipient: %w", err)
		}

		if fullName.Valid {
			u.FullName = fullName.String
		}

		users = append(users, u)
	}

	if err = rows.Err(); err != nil {
		log.Printf("Error after iterating employee recipients: %v", err)
		return nil, fmt.Errorf("error after iterating employee recipients: %w", err)
	}

	return users, nil
}

func InsertNotifications(db *sql.DB, notifications []models.Notification) (int, error) {
	tx, err := db.Begin()
	if err != nil {
		log.Printf("Error beginning transaction: %v", err)
		return 0, fmt.Errorf("error beginning transaction: %w", err)
	}

	var inserted int = 0
	for _, n := range notifications {
		var id string
		err := tx.QueryRow(
			insertNotificationQuery,
			n.UserID,
			n.Title,
			n.Message,
			n.Type,
		).Scan(&id)
		if err != nil {
			tx.Rollback()
			log.Printf("Error inserting notification: %v", err)
			return inserted, fmt.Errorf("error inserting notification: %w", err)
		}
		inserted++
	}

	if err := tx.Commit(); err != nil {
		log.Printf("Error committing transaction: %v", err)
		return inserted, fmt.Errorf("error committing transaction: %w", err)
	}

	return inserted, nil
}

func GetMyNotifications(db *sql.DB, userID string, isRead *bool, notificationType *string) ([]models.Notification, error) {
	query := `
		SELECT
			n.id,
			n.user_id,
			n.title,
			n.message,
			n.notification_type,
			COALESCE(n.is_read, false),
			n.created_at
		FROM notifications n
		WHERE n.user_id = $1::uuid`
	var queryArgs []interface{}
	queryArgs = append(queryArgs, userID)

	// is_read filter
	if isRead != nil {
		query += ` AND COALESCE(n.is_read, false) = $2::boolean`
		queryArgs = append(queryArgs, *isRead)
	} else {
		// Default: include both read and unread (no filter)
	}

	// notification_type filter
	if notificationType != nil {
		normalizedType := strings.ToUpper(strings.TrimSpace(*notificationType))
		validTypes := map[string]bool{
			"GENERAL":      true,
			"ANNOUNCEMENT": true,
			"REMINDER":     true,
			"ALERT":        true,
		}
		if !validTypes[normalizedType] {
			return nil, errors.New(
				"invalid notification type. Allowed: GENERAL, ANNOUNCEMENT, REMINDER, ALERT",
			)
		}
		query += ` AND n.notification_type = $` + fmt.Sprintf("%d", len(queryArgs)+1) + `:varchar`
		queryArgs = append(queryArgs, normalizedType)
	}

	query += ` ORDER BY n.created_at DESC NULLS LAST, n.id DESC`

	rows, err := db.Query(query, queryArgs...)
	if err != nil {
		log.Printf("Error fetching my notifications: %v", err)
		return nil, fmt.Errorf("error fetching my notifications: %w", err)
	}
	defer rows.Close()

	notifications := make([]models.Notification, 0)

	for rows.Next() {
		var n models.Notification
		var createdAt sql.NullTime

		err := rows.Scan(
			&n.ID,
			&n.UserID,
			&n.Title,
			&n.Message,
			&n.Type,
			&n.IsRead,
			&createdAt,
		)
		if err != nil {
			log.Printf("Error scanning notification: %v", err)
			return nil, fmt.Errorf("error scanning notification: %w", err)
		}

		if createdAt.Valid {
			n.CreatedAt = createdAt.Time.Format("2006-01-02 15:04:05")
		}

		notifications = append(notifications, n)
	}

	if err = rows.Err(); err != nil {
		log.Printf("Error after iterating my notifications: %v", err)
		return nil, fmt.Errorf("error after iterating my notifications: %w", err)
	}

	return notifications, nil
}

func GetMyNotificationByID(db *sql.DB, notificationID string, userID string) (models.Notification, error) {
	if !ValidateUUID(notificationID) {
		return models.Notification{}, errors.New("invalid notification UUID format")
	}

	query := `
		SELECT
			n.id,
			n.user_id,
			n.title,
			n.message,
			n.notification_type,
			COALESCE(n.is_read, false),
			n.created_at
		FROM notifications n
		WHERE n.id = $1::uuid
		AND n.user_id = $2::uuid`
	row := db.QueryRow(query, notificationID, userID)

	var n models.Notification
	var createdAt sql.NullTime

	err := row.Scan(
		&n.ID,
		&n.UserID,
		&n.Title,
		&n.Message,
		&n.Type,
		&n.IsRead,
		&createdAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return models.Notification{}, errors.New("notification not found")
		}
		log.Printf("Error fetching notification by ID: %v", err)
		return models.Notification{}, fmt.Errorf("error fetching notification: %w", err)
	}

	if createdAt.Valid {
		n.CreatedAt = createdAt.Time.Format("2006-01-02 15:04:05")
	}

	return n, nil
}

func GetMyUnreadCount(db *sql.DB, userID string) (int, error) {
	query := `
		SELECT COUNT(*)
		FROM notifications
		WHERE user_id = $1::uuid
		AND COALESCE(is_read, false) = false`
	row := db.QueryRow(query, userID)

	var count int
	err := row.Scan(&count)
	if err != nil {
		log.Printf("Error fetching unread count: %v", err)
		return 0, fmt.Errorf("error fetching unread count: %w", err)
	}

	return count, nil
}

func MarkMyNotificationAsRead(db *sql.DB, notificationID string, userID string) (models.Notification, error) {
	if !ValidateUUID(notificationID) {
		return models.Notification{}, errors.New("invalid notification UUID format")
	}

	query := `
		UPDATE notifications
		SET is_read = true
		WHERE id = $1::uuid
		AND user_id = $2::uuid
		RETURNING
			id,
			user_id,
			title,
			message,
			notification_type,
			is_read,
			created_at`
	row := db.QueryRow(query, notificationID, userID)

	var n models.Notification
	var createdAt sql.NullTime

	err := row.Scan(
		&n.ID,
		&n.UserID,
		&n.Title,
		&n.Message,
		&n.Type,
		&n.IsRead,
		&createdAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return models.Notification{}, errors.New("notification not found or does not belong to you")
		}
		log.Printf("Error marking notification as read: %v", err)
		return models.Notification{}, fmt.Errorf("error marking notification as read: %w", err)
	}

	if createdAt.Valid {
		n.CreatedAt = createdAt.Time.Format("2006-01-02 15:04:05")
	}

	return n, nil
}

func MarkAllMyNotificationsAsRead(db *sql.DB, userID string) (int, error) {
	query := `
		UPDATE notifications
		SET is_read = true
		WHERE user_id = $1::uuid
		AND COALESCE(is_read, false) = false`
	result, err := db.Exec(query, userID)
	if err != nil {
		log.Printf("Error marking all notifications as read: %v", err)
		return 0, fmt.Errorf("error marking all notifications as read: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		log.Printf("Error checking rows affected: %v", err)
		return 0, fmt.Errorf("error checking rows affected: %w", err)
	}

	return int(rowsAffected), nil
}
