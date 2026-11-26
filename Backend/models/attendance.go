package models

type Attendance struct {
	ID             string `json:"id"`
	EmployeeID     string `json:"employee_id"`
	EmployeeName   string `json:"employee_name"`
	AttendanceDate string `json:"attendance_date"`
	Status         string `json:"status"`
	CreatedAt      string `json:"created_at"`
}

type AttendanceSummary struct {
	EmployeeID     string `json:"employee_id"`
	Month          string `json:"month"`
	TotalRecords   int    `json:"total_records"`
	Present        int    `json:"present"`
	Absent         int    `json:"absent"`
	OnLeave        int    `json:"on_leave"`
	HalfDay        int    `json:"half_day"`
}

type AttendanceTodayResponse struct {
	EmployeeID    string `json:"employee_id"`
	EmployeeName  string `json:"employee_name"`
	Date          string `json:"date"`
	HasRecord     bool   `json:"has_record"`
	Status        string `json:"status"`
	Attendance    *Attendance `json:"attendance"`
}

type AttendanceSummaryResponse struct {
	EmployeeID    string `json:"employee_id"`
	EmployeeName  string `json:"employee_name"`
	Month         string `json:"month"`
	TotalRecords  int    `json:"total_records"`
	Present       int    `json:"present"`
	Absent        int    `json:"absent"`
	OnLeave       int    `json:"on_leave"`
	HalfDay       int    `json:"half_day"`
}
