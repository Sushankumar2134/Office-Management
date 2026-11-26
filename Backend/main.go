package main

import (
	"log"
	"net/http"

	"Officemanagement/backend/handlers"
	"Officemanagement/backend/middleware"
)

func main() {
	InitDB()

	log.Println("Application started successfully!")

	authHandler := &handlers.AuthHandler{DB: db}
	taskHandler := &handlers.TaskHandler{DB: db}
	leaveHandler := &handlers.LeaveHandler{DB: db}
	notificationHandler := &handlers.NotificationHandler{DB: db}
	profileHandler := &handlers.ProfileHandler{DB: db}
	dashboardHandler := &handlers.DashboardHandler{DB: db}
	employeeHandler := &handlers.EmployeeHandler{DB: db}
	attendanceHandler := &handlers.AttendanceHandler{DB: db}

	http.HandleFunc("/register", middleware.MakeAuthMiddleware(db, middleware.MakeRBACMiddleware("admin", authHandler.Register)))
	http.HandleFunc("/login", authHandler.Login)

	http.HandleFunc("GET /users/{id}", middleware.MakeAuthMiddleware(db, middleware.MakeRBACMiddleware("admin", authHandler.GetUserByID)))
	http.HandleFunc("PUT /users/{id}", middleware.MakeAuthMiddleware(db, middleware.MakeRBACMiddleware("admin", authHandler.UpdateUser)))
	http.HandleFunc("DELETE /users/{id}", middleware.MakeAuthMiddleware(db, middleware.MakeRBACMiddleware("admin", authHandler.DeleteUser)))

	http.HandleFunc("/users", middleware.MakeAuthMiddleware(db, middleware.MakeRBACMiddleware("admin", authHandler.GetUsers)))

	http.HandleFunc("/admin/dashboard", middleware.MakeAuthMiddleware(db, middleware.MakeRBACMiddleware("admin", dashboardHandler.GetDashboard)))
	http.HandleFunc("/hr/dashboard", middleware.MakeAuthMiddleware(db, middleware.MakeRBACMiddleware("HR", dashboardHandler.GetHRDashboard)))
	http.HandleFunc("GET /employee/dashboard", middleware.MakeAuthMiddleware(db, middleware.MakeRBACMiddleware("employee", dashboardHandler.GetEmployeeDashboard)))

	// Task management endpoints
	http.HandleFunc("POST /tasks", middleware.MakeAuthMiddleware(db, middleware.MakeRBACMiddleware("admin", taskHandler.CreateTask)))
	http.HandleFunc("GET /tasks", middleware.MakeAuthMiddleware(db, middleware.MakeRBACMiddleware("admin", taskHandler.GetTasks)))
	http.HandleFunc("GET /tasks/{id}", middleware.MakeAuthMiddleware(db, middleware.MakeRBACMiddleware("admin", taskHandler.GetTaskByID)))
	http.HandleFunc("PUT /tasks/{id}", middleware.MakeAuthMiddleware(db, middleware.MakeRBACMiddleware("admin", taskHandler.UpdateTask)))
	http.HandleFunc("DELETE /tasks/{id}", middleware.MakeAuthMiddleware(db, middleware.MakeRBACMiddleware("admin", taskHandler.DeleteTask)))
	http.HandleFunc("GET /tasks/summary", middleware.MakeAuthMiddleware(db, middleware.MakeRBACMiddleware("admin", taskHandler.GetTasksSummary)))

	// Employee my tasks endpoints
	http.HandleFunc("GET /employee/tasks", middleware.MakeAuthMiddleware(db, middleware.MakeRBACMiddleware("employee", taskHandler.GetMyTasks)))
	http.HandleFunc("GET /employee/tasks/{id}", middleware.MakeAuthMiddleware(db, middleware.MakeRBACMiddleware("employee", taskHandler.GetMyTaskByID)))
	http.HandleFunc("PATCH /employee/tasks/{id}/status", middleware.MakeAuthMiddleware(db, middleware.MakeRBACMiddleware("employee", taskHandler.UpdateMyTaskStatus)))

	// Employee management endpoints
	// Employee management endpoints

	http.HandleFunc("GET /employees", middleware.MakeAuthMiddleware(db, middleware.MakeMultiRoleMiddleware([]string{"admin", "HR"}, employeeHandler.GetEmployees)))
	http.HandleFunc("GET /employees/{id}", middleware.MakeAuthMiddleware(db, middleware.MakeMultiRoleMiddleware([]string{"admin", "HR"}, employeeHandler.GetEmployeeByID)))
	http.HandleFunc("GET /employees/unlinked-users", middleware.MakeAuthMiddleware(db, middleware.MakeRBACMiddleware("admin", employeeHandler.GetUnlinkedUsers)))
	http.HandleFunc("POST /employees", middleware.MakeAuthMiddleware(db, middleware.MakeRBACMiddleware("admin", employeeHandler.CreateEmployee)))
	http.HandleFunc("PUT /employees/{id}", middleware.MakeAuthMiddleware(db, middleware.MakeRBACMiddleware("admin", employeeHandler.UpdateEmployee)))
	http.HandleFunc("DELETE /employees/{id}", middleware.MakeAuthMiddleware(db, middleware.MakeRBACMiddleware("admin", employeeHandler.DeleteEmployee)))

	// Leave overview endpoints
	http.HandleFunc("GET /leaves", middleware.MakeAuthMiddleware(db, middleware.MakeMultiRoleMiddleware(
		[]string{"admin", "HR"}, leaveHandler.GetLeaves)))
	http.HandleFunc("GET /leaves/summary", middleware.MakeAuthMiddleware(db, middleware.MakeRBACMiddleware("admin", leaveHandler.GetLeaveSummary)))
	http.HandleFunc("GET /leaves/types", middleware.MakeAuthMiddleware(db, middleware.MakeRBACMiddleware("admin", leaveHandler.GetLeaveTypes)))
	http.HandleFunc("GET /leaves/balance/{employee_id}", middleware.MakeAuthMiddleware(db, middleware.MakeRBACMiddleware("admin", leaveHandler.GetLeaveBalance)))

	// Employee leave endpoints
	http.HandleFunc("POST /employee/leaves", middleware.MakeAuthMiddleware(db, middleware.MakeRBACMiddleware("employee", leaveHandler.ApplyLeave)))
	http.HandleFunc("GET /employee/leaves", middleware.MakeAuthMiddleware(db, middleware.MakeRBACMiddleware("employee", leaveHandler.GetMyLeaves)))
	http.HandleFunc("GET /employee/leaves/{id}", middleware.MakeAuthMiddleware(db, middleware.MakeRBACMiddleware("employee", leaveHandler.GetMyLeaveByID)))
	http.HandleFunc("GET /employee/leaves/types", middleware.MakeAuthMiddleware(db, middleware.MakeRBACMiddleware("employee", leaveHandler.GetEmployeeLeaveTypes)))
	http.HandleFunc("GET /employee/leaves/balance", middleware.MakeAuthMiddleware(db, middleware.MakeRBACMiddleware("employee", leaveHandler.GetMyLeaveBalance)))
	http.HandleFunc("PATCH /employee/leaves/{id}/cancel", middleware.MakeAuthMiddleware(db, middleware.MakeRBACMiddleware("employee", leaveHandler.CancelMyLeave)))

	// HR leave decision endpoints
	http.HandleFunc("GET /leaves/{id}", middleware.MakeAuthMiddleware(db, middleware.MakeMultiRoleMiddleware(
		[]string{"admin", "HR"}, leaveHandler.GetLeaveByID)))
	http.HandleFunc("PUT /leaves/{id}/approve", middleware.MakeAuthMiddleware(db, middleware.MakeRBACMiddleware("HR", leaveHandler.ApproveLeave)))
	http.HandleFunc("PUT /leaves/{id}/reject", middleware.MakeAuthMiddleware(db, middleware.MakeRBACMiddleware("HR", leaveHandler.RejectLeave)))

	// Notification endpoints
	http.HandleFunc("GET /notifications/recipients", middleware.MakeAuthMiddleware(db, middleware.MakeMultiRoleMiddleware(
		[]string{"admin", "HR"}, notificationHandler.GetRecipients)))
	http.HandleFunc("POST /notifications", middleware.MakeAuthMiddleware(db, middleware.MakeMultiRoleMiddleware(
		[]string{"admin", "HR"}, notificationHandler.SendNotification)))

	// Attendance endpoints
	http.HandleFunc("GET /attendance", middleware.MakeAuthMiddleware(db, middleware.MakeRBACMiddleware("HR", attendanceHandler.GetAttendance)))
	http.HandleFunc("GET /attendance/employee/{id}", middleware.MakeAuthMiddleware(db, middleware.MakeRBACMiddleware("HR", attendanceHandler.GetEmployeeAttendance)))

	// Employee my attendance endpoints
	http.HandleFunc("GET /employee/attendance", middleware.MakeAuthMiddleware(db, middleware.MakeRBACMiddleware("employee", attendanceHandler.GetMyAttendance)))
	http.HandleFunc("GET /employee/attendance/today", middleware.MakeAuthMiddleware(db, middleware.MakeRBACMiddleware("employee", attendanceHandler.GetMyTodayAttendance)))
	http.HandleFunc("GET /employee/attendance/summary", middleware.MakeAuthMiddleware(db, middleware.MakeRBACMiddleware("employee", attendanceHandler.GetMyAttendanceSummary)))

	// Employee notification endpoints
	http.HandleFunc("GET /employee/notifications", middleware.MakeAuthMiddleware(db, middleware.MakeRBACMiddleware("employee", notificationHandler.GetMyNotifications)))
	http.HandleFunc("GET /employee/notifications/{id}", middleware.MakeAuthMiddleware(db, middleware.MakeRBACMiddleware("employee", notificationHandler.GetMyNotificationByID)))
	http.HandleFunc("GET /employee/notifications/unread-count", middleware.MakeAuthMiddleware(db, middleware.MakeRBACMiddleware("employee", notificationHandler.GetMyUnreadCount)))
	http.HandleFunc("PATCH /employee/notifications/{id}/read", middleware.MakeAuthMiddleware(db, middleware.MakeRBACMiddleware("employee", notificationHandler.MarkMyNotificationAsRead)))
	http.HandleFunc("PATCH /employee/notifications/read-all", middleware.MakeAuthMiddleware(db, middleware.MakeRBACMiddleware("employee", notificationHandler.MarkAllMyNotificationsAsRead)))

	// Profile endpoints
	http.HandleFunc("GET /profile", middleware.MakeAuthMiddleware(db, middleware.MakeMultiRoleMiddleware(
		[]string{"admin", "HR"}, profileHandler.GetProfile)))
	http.HandleFunc("PUT /profile", middleware.MakeAuthMiddleware(db, middleware.MakeMultiRoleMiddleware(
		[]string{"admin", "HR"}, profileHandler.UpdateProfile)))

	// Employee my profile endpoints
	http.HandleFunc("GET /employee/profile", middleware.MakeAuthMiddleware(db, middleware.MakeRBACMiddleware("employee", profileHandler.GetMyEmployeeProfile)))
	http.HandleFunc("PUT /employee/profile", middleware.MakeAuthMiddleware(db, middleware.MakeRBACMiddleware("employee", profileHandler.UpdateMyEmployeeProfile)))

	log.Println("Server is listening on http://localhost:8080...")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
