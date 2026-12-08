package http

import (
	"net/http"
	"time"

	"github.com/factory-payroll/backend/internal/auth"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// NewRouter builds the v1 REST API router with JWT, RBAC, and device binding middleware.
func NewRouter(h *Handlers, tm *auth.TokenManager) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(CORSMiddleware)
	r.Use(middleware.Timeout(30 * time.Second))

	r.Get("/healthz", h.Health)
	r.Handle("/uploads/*", http.StripPrefix("/uploads/", http.FileServer(http.Dir("./uploads"))))

	r.Route("/api/v1", func(r chi.Router) {
		r.Route("/auth", func(r chi.Router) {
			r.Post("/login", h.Login)
			r.Post("/refresh", h.RefreshToken)
			r.Group(func(r chi.Router) {
				r.Use(AuthMiddleware(tm))
				r.Post("/logout", h.Logout)
				r.Get("/me", h.Me)
				r.Put("/password", h.UpdatePassword)
			})
		})

		r.Route("/mobile", func(r chi.Router) {
			r.Use(AuthMiddleware(tm))
			r.Use(RequireMobileDevice())

			r.Get("/dashboard", h.MobileDashboard)
			r.Get("/schedules", h.MobileSchedules)

			r.Post("/attendance/clock-in", h.MobileClockIn)
			r.Post("/attendance/clock-out", h.MobileClockOut)
			r.Get("/attendance/history", h.MobileAttendanceHistory)
			r.Post("/attendance/corrections", h.MobileCreateCorrection)
			r.Get("/attendance/corrections", h.MobileListCorrections)

			r.Get("/leaves/types", h.MobileListLeaveTypes)
			r.Get("/leaves/balances", h.MobileLeaveBalances)
			r.Post("/leaves/requests", h.MobileCreateLeave)
			r.Get("/leaves/requests", h.MobileListLeaves)
			r.Delete("/leaves/requests/{id}", h.MobileCancelLeave)

			r.Post("/overtime/requests", h.MobileCreateOvertime)
			r.Get("/overtime/requests", h.MobileListOvertimes)
			r.Post("/shift-swaps", h.MobileCreateShiftSwap)

			r.Get("/payslips", h.MobileListPayslips)
			r.Get("/payslips/{id}", h.MobileGetPayslip)
			r.Get("/payslips/{id}/pdf", h.MobileGetPayslipPDF)
		})

		r.Route("/admin", func(r chi.Router) {
			r.Use(AuthMiddleware(tm))
			r.Use(RequireRoles("SUPERVISOR", "HR_ADMIN", "PAYROLL_ADMIN", "SUPER_ADMIN"))

			r.Get("/factory-location", h.GetFactoryLocation)
			r.Put("/factory-location", h.UpdateFactoryLocation)

			r.Get("/departments", h.ListDepartments)
			r.Post("/departments", h.CreateDepartment)
			r.Put("/departments/{id}", h.UpdateDepartment)

			r.Get("/positions", h.ListPositions)
			r.Post("/positions", h.CreatePosition)
			r.Put("/positions/{id}", h.UpdatePosition)

			r.Get("/employees", h.ListEmployees)
			r.Post("/employees", h.CreateEmployee)
			r.Put("/employees/{id}", h.UpdateEmployee)
			r.Post("/employees/{id}/reset-device", h.ResetEmployeeDevice)
			r.Put("/employees/{id}/salary-structure", h.UpsertSalaryStructure)

			r.Get("/shifts", h.ListShifts)
			r.Post("/shifts", h.CreateShift)
			r.Put("/shifts/{id}", h.UpdateShift)

			r.Get("/work-calendars", h.ListWorkCalendars)
			r.Post("/work-calendars", h.UpsertWorkCalendar)

			r.Get("/schedules", h.ListSchedules)
			r.Post("/schedules/bulk-assign", h.BulkAssignSchedules)

			r.Get("/attendance/logs", h.AdminListAttendanceLogs)
			r.Post("/attendance/logs/{id}/review", h.AdminReviewAttendanceLog)
			r.Get("/attendance/daily", h.AdminListDailyAttendance)

			r.Get("/approvals/leaves", h.AdminListLeaves)
			r.Post("/approvals/leaves/{id}/decide", h.AdminDecideLeave)
			r.Get("/approvals/overtimes", h.AdminListOvertimes)
			r.Post("/approvals/overtimes/{id}/decide", h.AdminDecideOvertime)
			r.Get("/approvals/corrections", h.AdminListCorrections)
			r.Post("/approvals/corrections/{id}/decide", h.AdminDecideCorrection)

			r.Group(func(r chi.Router) {
				r.Use(RequireRoles("HR_ADMIN", "PAYROLL_ADMIN", "SUPER_ADMIN"))

				r.Get("/pay-groups", h.ListPayGroups)
				r.Post("/pay-groups", h.CreatePayGroup)
				r.Put("/pay-groups/{id}", h.UpdatePayGroup)

				r.Get("/payroll-policies", h.ListPolicies)
				r.Post("/payroll-policies", h.CreatePolicy)
				r.Put("/payroll-policies/{id}", h.UpdatePolicy)
				r.Put("/payroll-policies/{id}/overtime-tiers", h.ReplaceOvertimeTiers)
				r.Put("/payroll-policies/{id}/late-rules", h.ReplaceLateRules)

				r.Get("/salary-components", h.ListSalaryComponents)
				r.Post("/salary-components", h.CreateSalaryComponent)
				r.Put("/salary-components/{id}", h.UpdateSalaryComponent)

				r.Get("/loans", h.ListLoans)
				r.Post("/loans", h.CreateLoan)

				r.Get("/payroll/periods", h.ListPayrollPeriods)
				r.Post("/payroll/periods", h.CreatePayrollPeriod)
				r.Post("/payroll/periods/{id}/calculate", h.AdminCalculatePayroll)
				r.Get("/payroll/periods/{id}/payslips", h.ListPeriodPayslips)
				r.Put("/payroll/payslips/{id}/adjust", h.AdjustPayslipItem)
				r.Post("/payroll/periods/{id}/approve", h.AdminApprovePayroll)
				r.Post("/payroll/periods/{id}/mark-paid", h.AdminMarkPeriodPaid)
				r.Get("/payroll/periods/{id}/export/bank-csv", h.AdminExportBankCSV)
				r.Get("/payroll/periods/{id}/export/rekap-xlsx", h.AdminExportRekapXLSX)
			})
		})
	})

	return r
}
