package http

import (
	"net/http"
	"strings"

	"github.com/factory-payroll/backend/internal/auth"
	"github.com/factory-payroll/backend/internal/repository"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

func (h *Handlers) GetFactoryLocation(w http.ResponseWriter, r *http.Request) {
	loc, err := h.masterRepo.GetFactoryLocation(r.Context())
	if err != nil {
		writeRepoErr(w, err)
		return
	}
	WriteOK(w, "OK", loc)
}

func (h *Handlers) UpdateFactoryLocation(w http.ResponseWriter, r *http.Request) {
	var req repository.FactoryLocationDTO
	if !decodeJSON(w, r, &req) {
		return
	}
	if req.ID == uuid.Nil {
		cur, err := h.masterRepo.GetFactoryLocation(r.Context())
		if err != nil {
			writeRepoErr(w, err)
			return
		}
		req.ID = cur.ID
	}
	if err := h.masterRepo.UpdateFactoryLocation(r.Context(), req); err != nil {
		writeRepoErr(w, err)
		return
	}
	WriteOK(w, "Lokasi pabrik berhasil diperbarui", nil)
}

func (h *Handlers) ListDepartments(w http.ResponseWriter, r *http.Request) {
	items, err := h.masterRepo.ListDepartments(r.Context())
	if err != nil {
		writeRepoErr(w, err)
		return
	}
	WriteOK(w, "OK", items)
}

func (h *Handlers) CreateDepartment(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Code string `json:"code"`
		Name string `json:"name"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	id, err := h.masterRepo.CreateDepartment(r.Context(), strings.TrimSpace(req.Code), strings.TrimSpace(req.Name))
	if err != nil {
		WriteErr(w, http.StatusBadRequest, "CREATE_FAILED", err.Error())
		return
	}
	WriteJSON(w, http.StatusCreated, APIResponse{Success: true, Message: "Departemen dibuat", Data: map[string]any{"id": id}})
}

func (h *Handlers) UpdateDepartment(w http.ResponseWriter, r *http.Request) {
	id, ok := parseUUIDParam(w, r, "id")
	if !ok {
		return
	}
	var req struct {
		Name     string `json:"name"`
		IsActive bool   `json:"is_active"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	if err := h.masterRepo.UpdateDepartment(r.Context(), id, req.Name, req.IsActive); err != nil {
		writeRepoErr(w, err)
		return
	}
	WriteOK(w, "Departemen diperbarui", nil)
}

func (h *Handlers) ListPositions(w http.ResponseWriter, r *http.Request) {
	items, err := h.masterRepo.ListPositions(r.Context())
	if err != nil {
		writeRepoErr(w, err)
		return
	}
	WriteOK(w, "OK", items)
}

func (h *Handlers) CreatePosition(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Code  string `json:"code"`
		Name  string `json:"name"`
		Level int    `json:"level"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	id, err := h.masterRepo.CreatePosition(r.Context(), strings.TrimSpace(req.Code), strings.TrimSpace(req.Name), req.Level)
	if err != nil {
		WriteErr(w, http.StatusBadRequest, "CREATE_FAILED", err.Error())
		return
	}
	WriteJSON(w, http.StatusCreated, APIResponse{Success: true, Message: "Jabatan dibuat", Data: map[string]any{"id": id}})
}

func (h *Handlers) UpdatePosition(w http.ResponseWriter, r *http.Request) {
	id, ok := parseUUIDParam(w, r, "id")
	if !ok {
		return
	}
	var req struct {
		Name     string `json:"name"`
		Level    int    `json:"level"`
		IsActive bool   `json:"is_active"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	if err := h.masterRepo.UpdatePosition(r.Context(), id, req.Name, req.Level, req.IsActive); err != nil {
		writeRepoErr(w, err)
		return
	}
	WriteOK(w, "Jabatan diperbarui", nil)
}

func (h *Handlers) ListEmployees(w http.ResponseWriter, r *http.Request) {
	items, err := h.masterRepo.ListEmployees(r.Context())
	if err != nil {
		writeRepoErr(w, err)
		return
	}
	WriteOK(w, "OK", items)
}

func (h *Handlers) CreateEmployee(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Username          string     `json:"username"`
		Password          string     `json:"password"`
		Role              string     `json:"role"`
		EmployeeNo        string     `json:"employee_no"`
		FullName          string     `json:"full_name"`
		NationalIDNumber  string     `json:"national_id_number"`
		NPWP              string     `json:"npwp"`
		PTKPStatus        string     `json:"ptkp_status"`
		Phone             string     `json:"phone"`
		DepartmentID      *uuid.UUID `json:"department_id"`
		PositionID        *uuid.UUID `json:"position_id"`
		SupervisorID      *uuid.UUID `json:"supervisor_id"`
		DefaultLocationID *uuid.UUID `json:"default_location_id"`
		PayGroupID        uuid.UUID  `json:"pay_group_id"`
		EmploymentType    string     `json:"employment_type"`
		HireDate          string     `json:"hire_date"`
		BPJSKesActive     bool       `json:"bpjs_kes_active"`
		BPJSTKActive      bool       `json:"bpjs_tk_active"`
		BankName          string     `json:"bank_name"`
		BankAccountNumber string     `json:"bank_account_number"`
		BankAccountHolder string     `json:"bank_account_holder"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	if req.Password == "" {
		req.Password = req.EmployeeNo
	}
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		WriteErr(w, http.StatusInternalServerError, "HASH_ERROR", err.Error())
		return
	}
	var locID uuid.UUID
	if req.DefaultLocationID != nil {
		locID = *req.DefaultLocationID
	} else {
		loc, err := h.masterRepo.GetFactoryLocation(r.Context())
		if err != nil {
			writeRepoErr(w, err)
			return
		}
		locID = loc.ID
	}
	if req.PTKPStatus == "" {
		req.PTKPStatus = "TK/0"
	}
	if req.EmploymentType == "" {
		req.EmploymentType = "PKWTT"
	}

	id, err := h.masterRepo.CreateEmployeeWithUser(r.Context(), repository.CreateEmployeeInput{
		Username: req.Username, PasswordHash: hash, Role: req.Role,
		EmployeeNo: req.EmployeeNo, FullName: req.FullName, NationalIDNumber: req.NationalIDNumber,
		NPWP: req.NPWP, PTKPStatus: req.PTKPStatus, Phone: req.Phone,
		DepartmentID: req.DepartmentID, PositionID: req.PositionID, SupervisorID: req.SupervisorID,
		DefaultLocationID: locID, PayGroupID: req.PayGroupID, EmploymentType: req.EmploymentType,
		HireDate: req.HireDate, BPJSKesActive: req.BPJSKesActive, BPJSTKActive: req.BPJSTKActive,
		BankName: req.BankName, BankAccountNumber: req.BankAccountNumber, BankAccountHolder: req.BankAccountHolder,
	})
	if err != nil {
		WriteErr(w, http.StatusBadRequest, "CREATE_FAILED", err.Error())
		return
	}
	WriteJSON(w, http.StatusCreated, APIResponse{Success: true, Message: "Karyawan dibuat", Data: map[string]any{"id": id}})
}

func (h *Handlers) UpdateEmployee(w http.ResponseWriter, r *http.Request) {
	id, ok := parseUUIDParam(w, r, "id")
	if !ok {
		return
	}
	var req repository.EmployeeDTO
	if !decodeJSON(w, r, &req) {
		return
	}
	if err := h.masterRepo.UpdateEmployee(r.Context(), id, req); err != nil {
		writeRepoErr(w, err)
		return
	}
	WriteOK(w, "Data karyawan diperbarui", nil)
}

func (h *Handlers) UpsertSalaryStructure(w http.ResponseWriter, r *http.Request) {
	claims, _ := ClaimsFromContext(r.Context())
	empID, ok := parseUUIDParam(w, r, "id")
	if !ok {
		return
	}
	var req struct {
		EffectiveFrom string                                `json:"effective_from"`
		BaseSalary    decimal.Decimal                       `json:"base_salary"`
		SalaryBasis   string                                `json:"salary_basis"`
		PPh21Override *string                               `json:"pph21_override"`
		Items         []repository.SalaryStructureItemInput `json:"items"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	if req.SalaryBasis == "" {
		req.SalaryBasis = "MONTHLY"
	}
	structID, err := h.masterRepo.UpsertEmployeeSalaryStructure(
		r.Context(), empID, req.EffectiveFrom, req.BaseSalary, req.SalaryBasis, req.PPh21Override, req.Items, claims.UserID,
	)
	if err != nil {
		WriteErr(w, http.StatusBadRequest, "SALARY_FAILED", err.Error())
		return
	}
	WriteOK(w, "Struktur gaji diperbarui", map[string]any{"structure_id": structID})
}

func (h *Handlers) ListShifts(w http.ResponseWriter, r *http.Request) {
	items, err := h.masterRepo.ListShifts(r.Context())
	if err != nil {
		writeRepoErr(w, err)
		return
	}
	WriteOK(w, "OK", items)
}

func (h *Handlers) CreateShift(w http.ResponseWriter, r *http.Request) {
	var req repository.ShiftDTO
	if !decodeJSON(w, r, &req) {
		return
	}
	id, err := h.masterRepo.CreateShift(r.Context(), req)
	if err != nil {
		WriteErr(w, http.StatusBadRequest, "CREATE_FAILED", err.Error())
		return
	}
	WriteJSON(w, http.StatusCreated, APIResponse{Success: true, Message: "Shift dibuat", Data: map[string]any{"id": id}})
}

func (h *Handlers) UpdateShift(w http.ResponseWriter, r *http.Request) {
	id, ok := parseUUIDParam(w, r, "id")
	if !ok {
		return
	}
	var req repository.ShiftDTO
	if !decodeJSON(w, r, &req) {
		return
	}
	req.ID = id
	if err := h.masterRepo.UpdateShift(r.Context(), req); err != nil {
		writeRepoErr(w, err)
		return
	}
	WriteOK(w, "Shift diperbarui", nil)
}

func (h *Handlers) ListWorkCalendars(w http.ResponseWriter, r *http.Request) {
	items, err := h.masterRepo.ListWorkCalendars(r.Context(), r.URL.Query().Get("from"), r.URL.Query().Get("to"))
	if err != nil {
		writeRepoErr(w, err)
		return
	}
	WriteOK(w, "OK", items)
}

func (h *Handlers) UpsertWorkCalendar(w http.ResponseWriter, r *http.Request) {
	var req []repository.WorkCalendarDTO
	if !decodeJSON(w, r, &req) {
		return
	}
	if err := h.masterRepo.UpsertWorkCalendar(r.Context(), req); err != nil {
		WriteErr(w, http.StatusBadRequest, "UPSERT_FAILED", err.Error())
		return
	}
	WriteOK(w, "Kalender kerja diperbarui", nil)
}

func (h *Handlers) ListSchedules(w http.ResponseWriter, r *http.Request) {
	from := r.URL.Query().Get("from")
	to := r.URL.Query().Get("to")
	var deptID *uuid.UUID
	if raw := r.URL.Query().Get("department_id"); raw != "" {
		if parsed, err := uuid.Parse(raw); err == nil {
			deptID = &parsed
		}
	}
	items, err := h.masterRepo.ListSchedules(r.Context(), from, to, deptID)
	if err != nil {
		writeRepoErr(w, err)
		return
	}
	WriteOK(w, "OK", items)
}

func (h *Handlers) BulkAssignSchedules(w http.ResponseWriter, r *http.Request) {
	claims, _ := ClaimsFromContext(r.Context())
	var req struct {
		Items []repository.BulkScheduleItem `json:"items"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	n, err := h.masterRepo.BulkAssignSchedules(r.Context(), req.Items, claims.UserID)
	if err != nil {
		WriteErr(w, http.StatusBadRequest, "ASSIGN_FAILED", err.Error())
		return
	}
	WriteOK(w, "Jadwal shift berhasil disimpan", map[string]any{"assigned_count": n})
}
