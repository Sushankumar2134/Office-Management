package repositories

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"strings"

	"Officemanagement/backend/models"
)

var ErrNotFound = errors.New("user not found")

var getProfileByUserIDQuery = `
SELECT id, username, email, is_active, role, created_at, updated_at
FROM users
WHERE id = $1;
`

var profileCheckDuplicateUsernameQuery = `
SELECT EXISTS(
    SELECT 1 FROM users WHERE username = $1
);
`

var profileCheckDuplicateEmailQuery = `
SELECT EXISTS(
    SELECT 1 FROM users WHERE email = $1
);
`

var updateProfileQuery = `
UPDATE users
SET username = COALESCE($2, username),
    email = COALESCE($3, email),
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1;
`

func GetProfileByUserID(db *sql.DB, userID string) (models.ProfileResponse, error) {
	row := db.QueryRow(getProfileByUserIDQuery, userID)

	var profile models.ProfileResponse
	var isActive sql.NullBool
	var createdAt sql.NullString
	var updatedAt sql.NullString

	err := row.Scan(
		&profile.UserID,
		&profile.Username,
		&profile.Email,
		&isActive,
		&profile.Role,
		&createdAt,
		&updatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.ProfileResponse{}, errors.New("user not found")
		}
		log.Printf("Error fetching profile: %v", err)
		return models.ProfileResponse{}, fmt.Errorf("error fetching profile: %w", err)
	}

	profile.IsActive = bool(isActive.Bool)
	profile.CreatedAt = createdAt.String
	profile.UpdatedAt = updatedAt.String

	return profile, nil
}
func CheckDuplicateUsername(db *sql.DB, username string, userID string) (bool, error) {
	var exists bool

	query := `
        SELECT EXISTS (
            SELECT 1 FROM users
            WHERE username = $1
            AND id IS DISTINCT FROM NULLIF($2, '')::uuid
        );
    `

	err := db.QueryRow(query, username, userID).Scan(&exists)
	if err != nil {
		log.Printf("Error checking duplicate username: %v", err)
		return false, fmt.Errorf("error checking duplicate username: %w", err)
	}

	return exists, nil
}
func CheckDuplicateEmail(db *sql.DB, email string, userID string) (bool, error) {
	var exists bool

	query := `
        SELECT EXISTS (
            SELECT 1 FROM users
            WHERE email = $1
            AND id IS DISTINCT FROM NULLIF($2, '')::uuid
        );
    `

	err := db.QueryRow(query, email, userID).Scan(&exists)
	if err != nil {
		log.Printf("Error checking duplicate email: %v", err)
		return false, fmt.Errorf("error checking duplicate email: %w", err)
	}

	return exists, nil
}
func UpdateProfile(tx *sql.Tx, userID string, username *string, email *string) error {
	result, err := tx.Exec(updateProfileQuery, userID, username, email)
	if err != nil {
		log.Printf("Error updating profile: %v", err)
		return fmt.Errorf("error updating profile: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		log.Printf("Error checking rows affected: %v", err)
		return fmt.Errorf("error checking rows affected: %w", err)
	}
	if rowsAffected == 0 {
		return errors.New("user not found or no changes made")
	}

	return nil
}

func GetMyEmployeeProfileByUserID(db *sql.DB, userID string) (models.EmployeeProfileResponse, error) {
	query := `
		SELECT
			u.id,
			e.id,
			COALESCE(u.username, ''),
			u.email,
			u.role,
			COALESCE(u.is_active, false),
			e.full_name,
			COALESCE(e.phone, ''),
			COALESCE(e.designation, ''),
			e.joining_date,
			u.created_at,
			u.updated_at
		FROM users u
		JOIN employees e ON e.user_id = u.id
		WHERE u.id = $1::uuid`
	row := db.QueryRow(query, userID)

	var profile models.EmployeeProfileResponse
	var isActive sql.NullBool
	var createdAt, updatedAt, joiningDate sql.NullString

	err := row.Scan(
		&profile.UserID,
		&profile.EmployeeID,
		&profile.Username,
		&profile.Email,
		&profile.Role,
		&isActive,
		&profile.FullName,
		&profile.Phone,
		&profile.Designation,
		&joiningDate,
		&createdAt,
		&updatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.EmployeeProfileResponse{}, errors.New("employee profile not found")
		}
		log.Printf("Error fetching employee profile: %v", err)
		return models.EmployeeProfileResponse{}, fmt.Errorf("error fetching employee profile: %w", err)
	}

	profile.IsActive = bool(isActive.Bool)
	if joiningDate.Valid {
		profile.JoiningDate = joiningDate.String
	}
	if createdAt.Valid {
		profile.CreatedAt = createdAt.String
	}
	if updatedAt.Valid {
		profile.UpdatedAt = updatedAt.String
	}

	return profile, nil
}

func CheckDuplicateUsernameForEmployee(db *sql.DB, username string, userID string) (bool, error) {
	var exists bool

	query := `
        SELECT EXISTS (
            SELECT 1 FROM users
            WHERE username = $1
            AND id IS DISTINCT FROM NULLIF($2, '')::uuid
        )`
	err := db.QueryRow(query, username, userID).Scan(&exists)
	if err != nil {
		log.Printf("Error checking duplicate username: %v", err)
		return false, fmt.Errorf("error checking duplicate username: %w", err)
	}

	return exists, nil
}

func CheckDuplicateEmailForEmployee(db *sql.DB, email string, userID string) (bool, error) {
	var exists bool

	query := `
        SELECT EXISTS (
            SELECT 1 FROM users
            WHERE email = $1
            AND id IS DISTINCT FROM NULLIF($2, '')::uuid
        )`
	err := db.QueryRow(query, email, userID).Scan(&exists)
	if err != nil {
		log.Printf("Error checking duplicate email: %v", err)
		return false, fmt.Errorf("error checking duplicate email: %w", err)
	}

	return exists, nil
}

func UpdateMyEmployeeProfile(tx *sql.Tx, userID string, username *string, email *string, phone *string) error {
	// Update users table (username and email)
	_, err := tx.Exec(updateProfileQuery, userID, username, email)
	if err != nil {
		log.Printf("Error updating user profile: %v", err)
		return fmt.Errorf("error updating user profile: %w", err)
	}

	// Update employees table (phone only if supplied)
	if phone != nil {
		phoneTrimmed := strings.TrimSpace(*phone)
		if phoneTrimmed == "" {
			// Allow empty string to clear phone if schema permits
			_, err2 := tx.Exec(`UPDATE employees SET phone = $2 WHERE user_id = $1`, userID, phoneTrimmed)
			if err2 != nil {
				log.Printf("Error updating employee phone: %v", err2)
				return fmt.Errorf("error updating employee phone: %w", err2)
			}
		} else {
			_, err2 := tx.Exec(`UPDATE employees SET phone = $2::varchar WHERE user_id = $1`, userID, phoneTrimmed)
			if err2 != nil {
				log.Printf("Error updating employee phone: %v", err2)
				return fmt.Errorf("error updating employee phone: %w", err2)
			}
		}
	}

	return nil
}
