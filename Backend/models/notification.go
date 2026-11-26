package models

type Notification struct {
	ID        string `json:"id"`
	UserID    string `json:"user_id"`
	Title     string `json:"title"`
	Message   string `json:"message"`
	Type      string `json:"notification_type"`
	IsRead    bool   `json:"is_read"`
	CreatedAt string `json:"created_at"`
}

type NotificationRequest struct {
	RecipientType string `json:"recipient_type" validate:"required,oneof=INDIVIDUAL ALL_EMPLOYEES HR ALL"`
	UserID        string `json:"user_id" validate:"omitempty,uuid"`
	Title         string `json:"title" validate:"required,min=1,max=100"`
	Message       string `json:"message" validate:"required,min=1,max=1000"`
	Type          string `json:"notification_type" validate:"required,oneof=GENERAL ANNOUNCEMENT REMINDER ALERT"`
}

type NotificationResponse struct {
	ID        string `json:"id"`
	UserID    string `json:"user_id"`
	Title     string `json:"title"`
	Message   string `json:"message"`
	Type      string `json:"notification_type"`
	IsRead    bool   `json:"is_read"`
	CreatedAt string `json:"created_at"`
}

type RecipientsResponse struct {
	Users []UserSimple `json:"users"`
}

type UserSimple struct {
	UserID   string `json:"user_id"`
	Username string `json:"username"`
	FullName string `json:"full_name"`
	Email    string `json:"email"`
	Role     string `json:"role"`
}
