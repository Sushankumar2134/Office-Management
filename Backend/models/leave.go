package models

type LeaveRequest struct {
	ID               string `json:"id"`
	EmployeeID       string `json:"employee_id"`
	LeaveTypeID      string `json:"leave_type_id"`
	LeaveName        string `json:"leave_name"`
	StartDate        string `json:"start_date"`
	EndDate          string `json:"end_date"`
	TotalDays        string `json:"total_days"`
	Reason           string `json:"reason"`
	Status           string `json:"status"`
	SubmittedAt      string `json:"submitted_at"`
	UpdatedAt        string `json:"updated_at"`
	ApprovedBy       string `json:"approved_by"`
	Remarks          string `json:"remarks"`
	EmployeeFullName string `json:"employee_name"`
}

type LeaveType struct {
	ID          string `json:"id"`
	LeaveName   string `json:"leave_name"`
	AnnualQuota string `json:"annual_quota"`
	IsPaid      bool   `json:"is_paid"`
	IsActive    bool   `json:"is_active"`
}

type LeaveBalance struct {
	LeaveTypeID   string  `json:"leave_type_id"`
	LeaveName     string  `json:"leave_name"`
	AnnualQuota   float64 `json:"annual_quota"`
	UsedDays      float64 `json:"used_days"`
	RemainingDays float64 `json:"remaining_days"`
}

type LeaveBalanceResponse struct {
	EmployeeID   string         `json:"employee_id"`
	EmployeeName string         `json:"employee_name"`
	Year         int            `json:"year"`
	Balances     []LeaveBalance `json:"balances"`
}

type LeaveSummary struct {
	TotalRequests int `json:"total_requests"`
	Pending       int `json:"pending"`
	Approved      int `json:"approved"`
	Rejected      int `json:"rejected"`
	Cancelled     int `json:"cancelled"`
}

type LeaveListResponse struct {
	LeaveRequests []LeaveRequest `json:"leave_requests"`
}
