package models

type Employee struct {
	ID          string `json:"id"`
	UserID      string `json:"user_id"`
	FullName    string `json:"full_name"`
	Email       string `json:"email"`
	Phone       string `json:"phone"`
	Designation string `json:"designation"`
	JoiningDate string `json:"joining_date"`
	CreatedAt   string `json:"created_at"`
}

type CreateEmployeeRequest struct {
	UserID      string `json:"user_id" validate:"required"`
	FullName    string `json:"full_name" validate:"required,min=3,max=150"`
	Phone       string `json:"phone" validate:"max=20"`
	Designation string `json:"designation" validate:"max=100"`
	JoiningDate string `json:"joining_date" validate:"required,datetime=2006-01-02"`
}

type UpdateEmployeeRequest struct {
	FullName    string `json:"full_name" validate:"omitempty,min=3,max=150"`
	Phone       string `json:"phone" validate:"omitempty,max=20"`
	Designation string `json:"designation" validate:"omitempty,max=100"`
	JoiningDate string `json:"joining_date" validate:"omitempty,datetime=2006-01-02"`
}

type EmployeeResponse struct {
	ID          string `json:"id"`
	UserID      string `json:"user_id"`
	FullName    string `json:"full_name"`
	Email       string `json:"email"`
	Phone       string `json:"phone"`
	Designation string `json:"designation"`
	JoiningDate string `json:"joining_date"`
	CreatedAt   string `json:"created_at"`
}

type EmployeeListResponse struct {
	Employees []EmployeeResponse `json:"employees"`
}

type UnlinkedUserResponse struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Role     string `json:"role"`
	IsActive bool   `json:"is_active"`
}
