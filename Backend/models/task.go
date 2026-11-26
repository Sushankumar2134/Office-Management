package models

type Task struct {
	ID           string `json:"id"`
	Title        string `json:"title"`
	Description  string `json:"description"`
	AssignedBy   string `json:"assigned_by"`
	AssignedTo   string `json:"assigned_to"`
	DepartmentID string `json:"department_id"`
	Priority     string `json:"priority"`
	Status       string `json:"status"`
	StartDate    string `json:"start_date"`
	DueDate      string `json:"due_date"`
	CompletedAt  string `json:"completed_at"`
	CreatedAt    string `json:"created_at"`
	UpdatedAt    string `json:"updated_at"`
}

type CreateTaskRequest struct {
	Title        string `json:"title" validate:"required,min=1,max=200"`
	Description  string `json:"description" validate:"max=1000"`
	AssignedTo   string `json:"assigned_to" validate:"required"`
	Priority     string `json:"priority" validate:"required,oneof=LOW MEDIUM HIGH URGENT"`
	StartDate    string `json:"start_date" validate:"datetime=2006-01-02"`
	DueDate      string `json:"due_date" validate:"datetime=2006-01-02"`
	DepartmentID string `json:"department_id" validate:"omitempty,uuid"`
}

type UpdateTaskRequest struct {
	Title        *string `json:"title" validate:"omitempty,min=1,max=200"`
	Description  *string `json:"description" validate:"omitempty,max=1000"`
	AssignedTo   *string `json:"assigned_to" validate:"omitempty"`
	Priority     *string `json:"priority" validate:"omitempty,oneof=LOW MEDIUM HIGH URGENT"`
	Status       *string `json:"status" validate:"omitempty,oneof=TODO IN_PROGRESS REVIEW COMPLETED"`
	StartDate    *string `json:"start_date" validate:"omitempty,datetime=2006-01-02"`
	DueDate      *string `json:"due_date" validate:"omitempty,datetime=2006-01-02"`
	DepartmentID *string `json:"department_id" validate:"omitempty,uuid"`
}

type UpdateTaskStatusRequest struct {
	Status string `json:"status"`
}

type TaskResponse struct {
	ID                 string `json:"id"`
	Title              string `json:"title"`
	Description        string `json:"description"`
	AssignedBy         string `json:"assigned_by"`
	AssignedTo         string `json:"assigned_to"`
	DepartmentID       string `json:"department_id"`
	Priority           string `json:"priority"`
	Status             string `json:"status"`
	StartDate          string `json:"start_date"`
	DueDate            string `json:"due_date"`
	CompletedAt        string `json:"completed_at"`
	CreatedAt          string `json:"created_at"`
	UpdatedAt          string `json:"updated_at"`
	AssignedByUsername string `json:"assigned_by_username"`
	AssignedToFullName string `json:"assigned_to_full_name"`
}

type TaskListResponse struct {
	Tasks []TaskResponse `json:"tasks"`
}
