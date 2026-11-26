package models

type EmployeeOverview struct {
	TotalEmployees    int `json:"total_employees"`
	ActiveEmployees   int `json:"active_employees"`
	InactiveEmployees int `json:"inactive_employees"`
}

type TaskOverview struct {
	TotalTasks int `json:"total_tasks"`
	TODo       int `json:"todo"`
	InProgress int `json:"in_progress"`
	Review     int `json:"review"`
	Completed  int `json:"completed"`
}

type LeaveOverview struct {
	TotalLeaves int `json:"total_leaves"`
	Pending     int `json:"pending"`
	Approved    int `json:"approved"`
	Rejected    int `json:"rejected"`
	Cancelled   int `json:"cancelled"`
}

type RecentTask struct {
	TaskID               string `json:"task_id"`
	Title                string `json:"title"`
	AssignedEmployeeName string `json:"assigned_employee_name"`
	Priority             string `json:"priority"`
	Status               string `json:"status"`
	DueDate              string `json:"due_date"`
	CreatedAt            string `json:"created_at"`
}

type RecentLeaveRequest struct {
	LeaveRequestID string `json:"leave_request_id"`
	EmployeeName   string `json:"employee_name"`
	LeaveType      string `json:"leave_type"`
	StartDate      string `json:"start_date"`
	EndDate        string `json:"end_date"`
	TotalDays      string `json:"total_days"`
	Status         string `json:"status"`
	SubmittedAt    string `json:"submitted_at"`
}

type RecentNotification struct {
	NotificationID   string `json:"notification_id"`
	Title            string `json:"title"`
	Message          string `json:"message"`
	NotificationType string `json:"notification_type"`
	RecipientName    string `json:"recipient_name"`
	CreatedAt        string `json:"created_at"`
}

type AttendanceOverview struct {
	Date         string `json:"date"`
	Present      int    `json:"present"`
	Absent       int    `json:"absent"`
	OnLeave      int    `json:"on_leave"`
	HalfDay      int    `json:"half_day"`
	TotalRecords int    `json:"total_records"`
}

type HRDashboardResponse struct {
	TotalEmployees       int                `json:"total_employees"`
	PendingLeaveRequests int                `json:"pending_leave_requests"`
	AttendanceOverview   AttendanceOverview `json:"attendance_overview"`
}

type DashboardResponse struct {
	EmployeeOverview    EmployeeOverview     `json:"employee_overview"`
	TaskOverview        TaskOverview         `json:"task_overview"`
	LeaveOverview       LeaveOverview        `json:"leave_overview"`
	RecentTasks         []RecentTask         `json:"recent_tasks"`
	RecentLeaveRequests []RecentLeaveRequest `json:"recent_leave_requests"`
	RecentNotifications []RecentNotification `json:"recent_notifications"`
}

// Employee dashboard models

type EmployeeDashboardEmployee struct {
	EmployeeID   string `json:"employee_id"`
	FullName     string `json:"full_name"`
	Designation  string `json:"designation"`
}

type EmployeeDashboardResponse struct {
	Employee          EmployeeDashboardEmployee `json:"employee"`
	TaskOverview   TaskOverview            `json:"task_overview"`
	LeaveOverview  LeaveOverview           `json:"leave_overview"`
	LeaveBalance   EmployeeDashboardLeaveBalance `json:"leave_balance"`
	TodayAttendance EmployeeTodayAttendance `json:"today_attendance"`
	MonthlyAttendance EmployeeDashboardMonthlyAttendance `json:"monthly_attendance"`
	UnreadNotificationCount int                  `json:"unread_notification_count"`
	RecentTasks    []EmployeeDashboardRecentTask `json:"recent_tasks"`
	RecentNotifications []EmployeeDashboardRecentNotification `json:"recent_notifications"`
}

type EmployeeDashboardLeaveBalance struct {
	Year         int                                 `json:"year"`
	Balances     []EmployeeDashboardLeaveBalanceItem `json:"balances"`
}

type EmployeeDashboardLeaveBalanceItem struct {
	LeaveTypeID      string  `json:"leave_type_id"`
	LeaveName      string  `json:"leave_name"`
	AnnualQuota    float64 `json:"annual_quota"`
	UsedDays       float64 `json:"used_days"`
	RemainingDays  float64 `json:"remaining_days"`
}

type EmployeeTodayAttendance struct {
	AttendanceDate string `json:"date"`
	Status         string `json:"status"`
	HasRecord      bool   `json:"has_record"`
}

type EmployeeDashboardMonthlyAttendance struct {
	Month          string `json:"month"`
	TotalRecords   int    `json:"total_records"`
	Present        int    `json:"present"`
	Absent         int    `json:"absent"`
	OnLeave        int    `json:"on_leave"`
	HalfDay        int    `json:"half_day"`
}

type EmployeeDashboardRecentTask struct {
	TaskID      string `json:"task_id"`
	Title       string `json:"title"`
	Priority    string `json:"priority"`
	Status      string `json:"status"`
	DueDate     string `json:"due_date"`
	CreatedAt   string `json:"created_at"`
}

type EmployeeDashboardRecentNotification struct {
	NotificationID   string `json:"notification_id"`
	Title          string `json:"title"`
	Message        string `json:"message"`
	NotificationType string `json:"notification_type"`
	IsRead         bool   `json:"is_read"`
	CreatedAt      string `json:"created_at"`
}
