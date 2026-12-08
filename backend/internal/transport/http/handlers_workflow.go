package http

import (
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"
)

func defaultDateRange(r *http.Request, tz *time.Location) (string, string) {
	now := time.Now().In(tz)
	from := r.URL.Query().Get("from")
	to := r.URL.Query().Get("to")
	if from == "" {
		from = time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, tz).Format("2006-01-02")
	}
	if to == "" {
		to = now.Format("2006-01-02")
	}
	return from, to
}

func (h *Handlers) MobileDashboard(w http.ResponseWriter, r *http.Request) {
	claims, _ := ClaimsFromContext(r.Context())
	if claims.EmployeeID == nil {
		WriteErr(w, http.StatusForbidden, "NO_EMPLOYEE_PROFILE", "Akun tidak terhubung ke karyawan")
		return
	}
	today := time.Now().In(h.tz).Format("2006-01-02")
	data, err := h.workflowRepo.GetMobileDashboard(r.Context(), *claims.EmployeeID, today)
	if err != nil {
		writeRepoErr(w, err)
		return
	}
	WriteOK(w, "OK", data)
}

func (h *Handlers) MobileSchedules(w http.ResponseWriter, r *http.Request) {
	claims, _ := ClaimsFromContext(r.Context())
	if claims.EmployeeID == nil {
		WriteErr(w, http.StatusForbidden, "NO_EMPLOYEE_PROFILE", "Akun tidak terhubung ke karyawan")
		return
	}
	from, to := defaultDateRange(r, h.tz)
	items, err := h.workflowRepo.ListEmployeeSchedules(r.Context(), *claims.EmployeeID, from, to)
	if err != nil {
		writeRepoErr(w, err)
		return
	}
	WriteOK(w, "OK", items)
}

func (h *Handlers) MobileAttendanceHistory(w http.ResponseWriter, r *http.Request) {
	claims, _ := ClaimsFromContext(r.Context())
	if claims.EmployeeID == nil {
		WriteErr(w, http.StatusForbidden, "NO_EMPLOYEE_PROFILE", "Akun tidak terhubung ke karyawan")
		return
	}
	from, to := defaultDateRange(r, h.tz)
	items, err := h.workflowRepo.ListDailyAttendances(r.Context(), from, to, claims.EmployeeID)
	if err != nil {
		writeRepoErr(w, err)
		return
	}
	WriteOK(w, "OK", items)
}

func (h *Handlers) AdminListDailyAttendance(w http.ResponseWriter, r *http.Request) {
	from, to := defaultDateRange(r, h.tz)
	var empID *uuid.UUID
	if raw := r.URL.Query().Get("employee_id"); raw != "" {
		if parsed, err := uuid.Parse(raw); err == nil {
			empID = &parsed
		}
	}
	items, err := h.workflowRepo.ListDailyAttendances(r.Context(), from, to, empID)
	if err != nil {
		writeRepoErr(w, err)
		return
	}
	WriteOK(w, "OK", items)
}

func (h *Handlers) MobileListLeaveTypes(w http.ResponseWriter, r *http.Request) {
	items, err := h.workflowRepo.ListLeaveTypes(r.Context())
	if err != nil {
		writeRepoErr(w, err)
		return
	}
	WriteOK(w, "OK", items)
}

func (h *Handlers) MobileLeaveBalances(w http.ResponseWriter, r *http.Request) {
	claims, _ := ClaimsFromContext(r.Context())
	if claims.EmployeeID == nil {
		WriteErr(w, http.StatusForbidden, "NO_EMPLOYEE_PROFILE", "Akun tidak terhubung ke karyawan")
		return
	}
	year, _ := strconv.Atoi(r.URL.Query().Get("year"))
	if year == 0 {
		year = time.Now().In(h.tz).Year()
	}
	items, err := h.workflowRepo.GetLeaveBalances(r.Context(), *claims.EmployeeID, year)
	if err != nil {
		writeRepoErr(w, err)
		return
	}
	WriteOK(w, "OK", items)
}

func (h *Handlers) MobileCreateLeave(w http.ResponseWriter, r *http.Request) {
	claims, _ := ClaimsFromContext(r.Context())
	if claims.EmployeeID == nil {
		WriteErr(w, http.StatusForbidden, "NO_EMPLOYEE_PROFILE", "Akun tidak terhubung ke karyawan")
		return
	}
	var req struct {
		LeaveTypeID   uuid.UUID `json:"leave_type_id"`
		StartDate     string    `json:"start_date"`
		EndDate       string    `json:"end_date"`
		Reason        string    `json:"reason"`
		AttachmentURL string    `json:"attachment_url"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	id, err := h.workflowRepo.CreateLeaveRequest(r.Context(), *claims.EmployeeID, req.LeaveTypeID, req.StartDate, req.EndDate, req.Reason, req.AttachmentURL)
	if err != nil {
		writeRepoErr(w, err)
		return
	}
	WriteJSON(w, http.StatusCreated, APIResponse{Success: true, Message: "Pengajuan ketidakhadiran dibuat", Data: map[string]any{"id": id}})
}

func (h *Handlers) MobileListLeaves(w http.ResponseWriter, r *http.Request) {
	claims, _ := ClaimsFromContext(r.Context())
	if claims.EmployeeID == nil {
		WriteErr(w, http.StatusForbidden, "NO_EMPLOYEE_PROFILE", "Akun tidak terhubung ke karyawan")
		return
	}
	items, err := h.workflowRepo.ListLeaveRequests(r.Context(), claims.EmployeeID, r.URL.Query().Get("status"))
	if err != nil {
		writeRepoErr(w, err)
		return
	}
	WriteOK(w, "OK", items)
}

func (h *Handlers) MobileCancelLeave(w http.ResponseWriter, r *http.Request) {
	claims, _ := ClaimsFromContext(r.Context())
	if claims.EmployeeID == nil {
		WriteErr(w, http.StatusForbidden, "NO_EMPLOYEE_PROFILE", "Akun tidak terhubung ke karyawan")
		return
	}
	id, ok := parseUUIDParam(w, r, "id")
	if !ok {
		return
	}
	if err := h.workflowRepo.CancelLeaveRequest(r.Context(), id, *claims.EmployeeID); err != nil {
		writeRepoErr(w, err)
		return
	}
	WriteOK(w, "Pengajuan dibatalkan", nil)
}

func (h *Handlers) AdminListLeaves(w http.ResponseWriter, r *http.Request) {
	items, err := h.workflowRepo.ListLeaveRequests(r.Context(), nil, r.URL.Query().Get("status"))
	if err != nil {
		writeRepoErr(w, err)
		return
	}
	WriteOK(w, "OK", items)
}

func (h *Handlers) AdminDecideLeave(w http.ResponseWriter, r *http.Request) {
	claims, _ := ClaimsFromContext(r.Context())
	id, ok := parseUUIDParam(w, r, "id")
	if !ok {
		return
	}
	var req struct {
		Decision string `json:"decision"`
		Reason   string `json:"reason"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	if err := h.workflowRepo.DecideLeaveRequest(r.Context(), id, claims.UserID, req.Decision, req.Reason); err != nil {
		writeRepoErr(w, err)
		return
	}
	WriteOK(w, "Keputusan cuti/izin disimpan", nil)
}

func (h *Handlers) MobileCreateOvertime(w http.ResponseWriter, r *http.Request) {
	claims, _ := ClaimsFromContext(r.Context())
	if claims.EmployeeID == nil {
		WriteErr(w, http.StatusForbidden, "NO_EMPLOYEE_PROFILE", "Akun tidak terhubung ke karyawan")
		return
	}
	var req struct {
		WorkDate string     `json:"work_date"`
		ShiftID  *uuid.UUID `json:"shift_id"`
		StartAt  time.Time  `json:"start_at"`
		EndAt    time.Time  `json:"end_at"`
		DayType  string     `json:"overtime_day_type"`
		Reason   string     `json:"reason"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	if req.DayType == "" {
		req.DayType = "WORKDAY"
	}
	id, err := h.workflowRepo.CreateOvertimeRequest(r.Context(), *claims.EmployeeID, req.WorkDate, req.ShiftID, req.StartAt, req.EndAt, req.DayType, req.Reason)
	if err != nil {
		WriteErr(w, http.StatusBadRequest, "OVERTIME_FAILED", err.Error())
		return
	}
	WriteJSON(w, http.StatusCreated, APIResponse{Success: true, Message: "Pengajuan lembur dibuat", Data: map[string]any{"id": id}})
}

func (h *Handlers) MobileListOvertimes(w http.ResponseWriter, r *http.Request) {
	claims, _ := ClaimsFromContext(r.Context())
	if claims.EmployeeID == nil {
		WriteErr(w, http.StatusForbidden, "NO_EMPLOYEE_PROFILE", "Akun tidak terhubung ke karyawan")
		return
	}
	items, err := h.workflowRepo.ListOvertimeRequests(r.Context(), claims.EmployeeID, r.URL.Query().Get("status"))
	if err != nil {
		writeRepoErr(w, err)
		return
	}
	WriteOK(w, "OK", items)
}

func (h *Handlers) AdminListOvertimes(w http.ResponseWriter, r *http.Request) {
	items, err := h.workflowRepo.ListOvertimeRequests(r.Context(), nil, r.URL.Query().Get("status"))
	if err != nil {
		writeRepoErr(w, err)
		return
	}
	WriteOK(w, "OK", items)
}

func (h *Handlers) AdminDecideOvertime(w http.ResponseWriter, r *http.Request) {
	claims, _ := ClaimsFromContext(r.Context())
	id, ok := parseUUIDParam(w, r, "id")
	if !ok {
		return
	}
	var req struct {
		Decision        string `json:"decision"`
		ApprovedMinutes *int   `json:"approved_minutes"`
		Reason          string `json:"reason"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	if err := h.workflowRepo.DecideOvertimeRequest(r.Context(), id, claims.UserID, req.Decision, req.ApprovedMinutes, req.Reason); err != nil {
		writeRepoErr(w, err)
		return
	}
	WriteOK(w, "Keputusan lembur disimpan", nil)
}

func (h *Handlers) MobileCreateCorrection(w http.ResponseWriter, r *http.Request) {
	claims, _ := ClaimsFromContext(r.Context())
	if claims.EmployeeID == nil {
		WriteErr(w, http.StatusForbidden, "NO_EMPLOYEE_PROFILE", "Akun tidak terhubung ke karyawan")
		return
	}
	var req struct {
		WorkDate          string     `json:"work_date"`
		RequestedClockIn  *time.Time `json:"requested_clock_in"`
		RequestedClockOut *time.Time `json:"requested_clock_out"`
		Reason            string     `json:"reason"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	id, err := h.workflowRepo.CreateCorrection(r.Context(), *claims.EmployeeID, req.WorkDate, req.RequestedClockIn, req.RequestedClockOut, req.Reason)
	if err != nil {
		WriteErr(w, http.StatusBadRequest, "CORRECTION_FAILED", err.Error())
		return
	}
	WriteJSON(w, http.StatusCreated, APIResponse{Success: true, Message: "Koreksi absensi diajukan", Data: map[string]any{"id": id}})
}

func (h *Handlers) MobileListCorrections(w http.ResponseWriter, r *http.Request) {
	claims, _ := ClaimsFromContext(r.Context())
	if claims.EmployeeID == nil {
		WriteErr(w, http.StatusForbidden, "NO_EMPLOYEE_PROFILE", "Akun tidak terhubung ke karyawan")
		return
	}
	items, err := h.workflowRepo.ListCorrections(r.Context(), claims.EmployeeID, r.URL.Query().Get("status"))
	if err != nil {
		writeRepoErr(w, err)
		return
	}
	WriteOK(w, "OK", items)
}

func (h *Handlers) AdminListCorrections(w http.ResponseWriter, r *http.Request) {
	items, err := h.workflowRepo.ListCorrections(r.Context(), nil, r.URL.Query().Get("status"))
	if err != nil {
		writeRepoErr(w, err)
		return
	}
	WriteOK(w, "OK", items)
}

func (h *Handlers) AdminDecideCorrection(w http.ResponseWriter, r *http.Request) {
	claims, _ := ClaimsFromContext(r.Context())
	id, ok := parseUUIDParam(w, r, "id")
	if !ok {
		return
	}
	var req struct {
		Decision string `json:"decision"`
		Reason   string `json:"reason"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	if err := h.workflowRepo.DecideCorrection(r.Context(), id, claims.UserID, req.Decision, req.Reason, h.tz); err != nil {
		writeRepoErr(w, err)
		return
	}
	WriteOK(w, "Keputusan koreksi absensi disimpan", nil)
}

func (h *Handlers) MobileCreateShiftSwap(w http.ResponseWriter, r *http.Request) {
	claims, _ := ClaimsFromContext(r.Context())
	if claims.EmployeeID == nil {
		WriteErr(w, http.StatusForbidden, "NO_EMPLOYEE_PROFILE", "Akun tidak terhubung ke karyawan")
		return
	}
	var req struct {
		TargetEmployeeID uuid.UUID `json:"target_employee_id"`
		WorkDate         string    `json:"work_date"`
		RequesterShiftID uuid.UUID `json:"requester_shift_id"`
		TargetShiftID    uuid.UUID `json:"target_shift_id"`
		Reason           string    `json:"reason"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	id, err := h.workflowRepo.CreateShiftSwap(r.Context(), *claims.EmployeeID, req.TargetEmployeeID, req.WorkDate, req.RequesterShiftID, req.TargetShiftID, req.Reason)
	if err != nil {
		WriteErr(w, http.StatusBadRequest, "SWAP_FAILED", err.Error())
		return
	}
	WriteJSON(w, http.StatusCreated, APIResponse{Success: true, Message: "Pengajuan tukar shift dibuat", Data: map[string]any{"id": id}})
}
