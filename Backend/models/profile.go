package models

type ProfileResponse struct {
	UserID    string `json:"user_id"`
	Username  string `json:"username"`
	Email     string `json:"email"`
	Role      string `json:"role"`
	IsActive  bool   `json:"is_active"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

type UpdateProfileRequest struct {
	Username *string `json:"username" validate:"omitempty,max=30"`
	Email    *string `json:"email" validate:"omitempty,email,max=40"`
}

type UpdateProfileResponse struct {
	Profile ProfileResponse `json:"profile"`
}

type EmployeeProfileResponse struct {
	UserID      string `json:"user_id"`
	EmployeeID  string `json:"employee_id"`
	Username    string `json:"username"`
	Email       string `json:"email"`
	Role        string `json:"role"`
	IsActive    bool   `json:"is_active"`
	FullName    string `json:"full_name"`
	Phone       string `json:"phone"`
	Designation string `json:"designation"`
	JoiningDate string `json:"joining_date"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

type UpdateEmployeeProfileRequest struct {
	Username *string `json:"username"`
	Email    *string `json:"email"`
	Phone    *string `json:"phone"`
}
