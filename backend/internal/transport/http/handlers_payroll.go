package http

import (
	"net/http"

	"github.com/factory-payroll/backend/internal/domain"
	"github.com/factory-payroll/backend/internal/repository"
	"github.com/factory-payroll/backend/internal/service"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

func (h *Handlers) ListPayGroups(w http.ResponseWriter, r *http.Request) {
	items, err := h.payrollRepo.ListPayGroups(r.Context())
	if err != nil {
		writeRepoErr(w, err)
		return
	}
	WriteOK(w, "OK", items)
}

func (h *Handlers) CreatePayGroup(w http.ResponseWriter, r *http.Request) {
	var req repository.PayGroupDTO
	if !decodeJSON(w, r, &req) {
		return
	}
	id, err := h.payrollRepo.CreatePayGroup(r.Context(), req)
	if err != nil {
		WriteErr(w, http.StatusBadRequest, "CREATE_FAILED", err.Error())
		return
	}
	WriteJSON(w, http.StatusCreated, APIResponse{Success: true, Message: "Pay group dibuat", Data: map[string]any{"id": id}})
}

func (h *Handlers) UpdatePayGroup(w http.ResponseWriter, r *http.Request) {
	id, ok := parseUUIDParam(w, r, "id")
	if !ok {
		return
	}
	var req repository.PayGroupDTO
	if !decodeJSON(w, r, &req) {
		return
	}
	if err := h.payrollRepo.UpdatePayGroup(r.Context(), id, req); err != nil {
		writeRepoErr(w, err)
		return
	}
	WriteOK(w, "Pay group diperbarui", nil)
}

func (h *Handlers) ListPolicies(w http.ResponseWriter, r *http.Request) {
	items, err := h.payrollRepo.ListPolicies(r.Context())
	if err != nil {
		writeRepoErr(w, err)
		return
	}
	WriteOK(w, "OK", items)
}

func (h *Handlers) CreatePolicy(w http.ResponseWriter, r *http.Request) {
	var req repository.PayrollPolicyDTO
	if !decodeJSON(w, r, &req) {
		return
	}
	id, err := h.payrollRepo.CreatePolicy(r.Context(), req)
	if err != nil {
		WriteErr(w, http.StatusBadRequest, "CREATE_FAILED", err.Error())
		return
	}
	WriteJSON(w, http.StatusCreated, APIResponse{Success: true, Message: "Payroll policy dibuat", Data: map[string]any{"id": id}})
}

func (h *Handlers) UpdatePolicy(w http.ResponseWriter, r *http.Request) {
	id, ok := parseUUIDParam(w, r, "id")
	if !ok {
		return
	}
	var req repository.PayrollPolicyDTO
	if !decodeJSON(w, r, &req) {
		return
	}
	if err := h.payrollRepo.UpdatePolicy(r.Context(), id, req); err != nil {
		writeRepoErr(w, err)
		return
	}
	WriteOK(w, "Payroll policy diperbarui", nil)
}

func (h *Handlers) ReplaceOvertimeTiers(w http.ResponseWriter, r *http.Request) {
	id, ok := parseUUIDParam(w, r, "id")
	if !ok {
		return
	}
	var req struct {
		Tiers []domain.OvertimeRuleTier `json:"tiers"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	if err := h.payrollRepo.ReplaceOvertimeTiers(r.Context(), id, req.Tiers); err != nil {
		WriteErr(w, http.StatusBadRequest, "UPDATE_FAILED", err.Error())
		return
	}
	WriteOK(w, "Tier lembur diperbarui", nil)
}

func (h *Handlers) ReplaceLateRules(w http.ResponseWriter, r *http.Request) {
	id, ok := parseUUIDParam(w, r, "id")
	if !ok {
		return
	}
	var req struct {
		Rules []domain.LatePenaltyRule `json:"rules"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	if err := h.payrollRepo.ReplaceLateRules(r.Context(), id, req.Rules); err != nil {
		WriteErr(w, http.StatusBadRequest, "UPDATE_FAILED", err.Error())
		return
	}
	WriteOK(w, "Aturan telat diperbarui", nil)
}

func (h *Handlers) ListSalaryComponents(w http.ResponseWriter, r *http.Request) {
	items, err := h.payrollRepo.ListSalaryComponents(r.Context())
	if err != nil {
		writeRepoErr(w, err)
		return
	}
	WriteOK(w, "OK", items)
}

func (h *Handlers) CreateSalaryComponent(w http.ResponseWriter, r *http.Request) {
	var req repository.SalaryComponentDTO
	if !decodeJSON(w, r, &req) {
		return
	}
	id, err := h.payrollRepo.CreateSalaryComponent(r.Context(), req)
	if err != nil {
		WriteErr(w, http.StatusBadRequest, "CREATE_FAILED", err.Error())
		return
	}
	WriteJSON(w, http.StatusCreated, APIResponse{Success: true, Message: "Komponen gaji dibuat", Data: map[string]any{"id": id}})
}

func (h *Handlers) UpdateSalaryComponent(w http.ResponseWriter, r *http.Request) {
	id, ok := parseUUIDParam(w, r, "id")
	if !ok {
		return
	}
	var req repository.SalaryComponentDTO
	if !decodeJSON(w, r, &req) {
		return
	}
	if err := h.payrollRepo.UpdateSalaryComponent(r.Context(), id, req); err != nil {
		writeRepoErr(w, err)
		return
	}
	WriteOK(w, "Komponen gaji diperbarui", nil)
}

func (h *Handlers) ListLoans(w http.ResponseWriter, r *http.Request) {
	items, err := h.payrollRepo.ListLoans(r.Context())
	if err != nil {
		writeRepoErr(w, err)
		return
	}
	WriteOK(w, "OK", items)
}

func (h *Handlers) CreateLoan(w http.ResponseWriter, r *http.Request) {
	claims, _ := ClaimsFromContext(r.Context())
	var req struct {
		EmployeeID        uuid.UUID       `json:"employee_id"`
		LoanDate          string          `json:"loan_date"`
		PrincipalAmount   decimal.Decimal `json:"principal_amount"`
		TotalInstallments int             `json:"total_installments"`
		Notes             string          `json:"notes"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	id, err := h.payrollRepo.CreateLoan(r.Context(), req.EmployeeID, req.LoanDate, req.PrincipalAmount, req.TotalInstallments, req.Notes, claims.UserID)
	if err != nil {
		WriteErr(w, http.StatusBadRequest, "CREATE_FAILED", err.Error())
		return
	}
	WriteJSON(w, http.StatusCreated, APIResponse{Success: true, Message: "Kasbon dicatat", Data: map[string]any{"id": id}})
}

func (h *Handlers) ListPayrollPeriods(w http.ResponseWriter, r *http.Request) {
	items, err := h.payrollRepo.ListPayrollPeriods(r.Context())
	if err != nil {
		writeRepoErr(w, err)
		return
	}
	WriteOK(w, "OK", items)
}

func (h *Handlers) CreatePayrollPeriod(w http.ResponseWriter, r *http.Request) {
	var req repository.PayrollPeriodDTO
	if !decodeJSON(w, r, &req) {
		return
	}
	id, err := h.payrollRepo.CreatePayrollPeriod(r.Context(), req)
	if err != nil {
		WriteErr(w, http.StatusBadRequest, "CREATE_FAILED", err.Error())
		return
	}
	WriteJSON(w, http.StatusCreated, APIResponse{Success: true, Message: "Periode payroll dibuat", Data: map[string]any{"id": id}})
}

func (h *Handlers) AdminCalculatePayroll(w http.ResponseWriter, r *http.Request) {
	periodID, ok := parseUUIDParam(w, r, "id")
	if !ok {
		return
	}
	summary, err := h.payrollRunner.CalculatePeriod(r.Context(), periodID)
	if err != nil {
		writeRepoErr(w, err)
		return
	}
	WriteOK(w, "Perhitungan payroll selesai", summary)
}

func (h *Handlers) ListPeriodPayslips(w http.ResponseWriter, r *http.Request) {
	periodID, ok := parseUUIDParam(w, r, "id")
	if !ok {
		return
	}
	items, err := h.payrollRepo.ListPeriodPayslips(r.Context(), periodID)
	if err != nil {
		writeRepoErr(w, err)
		return
	}
	WriteOK(w, "OK", items)
}

func (h *Handlers) AdjustPayslipItem(w http.ResponseWriter, r *http.Request) {
	payslipID, ok := parseUUIDParam(w, r, "id")
	if !ok {
		return
	}
	var req struct {
		ComponentCode string          `json:"component_code"`
		ComponentName string          `json:"component_name"`
		Category      string          `json:"category"`
		Amount        decimal.Decimal `json:"amount"`
		Notes         string          `json:"notes"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	if err := h.payrollRepo.AdjustPayslipItem(r.Context(), payslipID, req.ComponentCode, req.ComponentName, req.Category, req.Amount, req.Notes); err != nil {
		writeRepoErr(w, err)
		return
	}
	WriteOK(w, "Penyesuaian slip gaji disimpan", nil)
}

func (h *Handlers) AdminApprovePayroll(w http.ResponseWriter, r *http.Request) {
	claims, _ := ClaimsFromContext(r.Context())
	periodID, ok := parseUUIDParam(w, r, "id")
	if !ok {
		return
	}
	if err := h.payrollRepo.ApprovePeriod(r.Context(), periodID, claims.UserID); err != nil {
		writeRepoErr(w, err)
		return
	}
	WriteOK(w, "Periode payroll disetujui dan absensi dikunci", nil)
}

func (h *Handlers) AdminMarkPeriodPaid(w http.ResponseWriter, r *http.Request) {
	claims, _ := ClaimsFromContext(r.Context())
	periodID, ok := parseUUIDParam(w, r, "id")
	if !ok {
		return
	}
	if err := h.payrollRepo.MarkPeriodPaid(r.Context(), periodID, claims.UserID); err != nil {
		writeRepoErr(w, err)
		return
	}
	WriteOK(w, "Periode payroll ditandai PAID dan cicilan kasbon diperbarui", nil)
}

func (h *Handlers) AdminExportBankCSV(w http.ResponseWriter, r *http.Request) {
	periodID, ok := parseUUIDParam(w, r, "id")
	if !ok {
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", "attachment; filename=\"payroll-transfer-"+periodID.String()+".csv\"")
	if err := h.payrollRunner.ExportBankCSV(r.Context(), periodID, w); err != nil {
		WriteErr(w, http.StatusInternalServerError, "EXPORT_FAILED", err.Error())
	}
}

func (h *Handlers) AdminExportRekapXLSX(w http.ResponseWriter, r *http.Request) {
	periodID, ok := parseUUIDParam(w, r, "id")
	if !ok {
		return
	}
	slips, err := h.payrollRepo.ListPeriodPayslips(r.Context(), periodID)
	if err != nil {
		writeRepoErr(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", "attachment; filename=\"rekap-payroll-"+periodID.String()+".xlsx\"")
	if err := service.GeneratePayrollXLSX(slips, w); err != nil {
		WriteErr(w, http.StatusInternalServerError, "EXPORT_FAILED", err.Error())
	}
}

func (h *Handlers) MobileListPayslips(w http.ResponseWriter, r *http.Request) {
	claims, _ := ClaimsFromContext(r.Context())
	if claims.EmployeeID == nil {
		WriteErr(w, http.StatusForbidden, "NO_EMPLOYEE_PROFILE", "Akun tidak terhubung ke karyawan")
		return
	}
	items, err := h.payrollRepo.ListEmployeePayslips(r.Context(), *claims.EmployeeID)
	if err != nil {
		writeRepoErr(w, err)
		return
	}
	WriteOK(w, "OK", items)
}

func (h *Handlers) MobileGetPayslip(w http.ResponseWriter, r *http.Request) {
	claims, _ := ClaimsFromContext(r.Context())
	if claims.EmployeeID == nil {
		WriteErr(w, http.StatusForbidden, "NO_EMPLOYEE_PROFILE", "Akun tidak terhubung ke karyawan")
		return
	}
	id, ok := parseUUIDParam(w, r, "id")
	if !ok {
		return
	}
	slip, err := h.payrollRepo.GetPayslipDetail(r.Context(), id, claims.EmployeeID)
	if err != nil {
		writeRepoErr(w, err)
		return
	}
	WriteOK(w, "OK", slip)
}

func (h *Handlers) MobileGetPayslipPDF(w http.ResponseWriter, r *http.Request) {
	claims, _ := ClaimsFromContext(r.Context())
	if claims.EmployeeID == nil {
		WriteErr(w, http.StatusForbidden, "NO_EMPLOYEE_PROFILE", "Akun tidak terhubung ke karyawan")
		return
	}
	id, ok := parseUUIDParam(w, r, "id")
	if !ok {
		return
	}
	slip, err := h.payrollRepo.GetPayslipDetail(r.Context(), id, claims.EmployeeID)
	if err != nil {
		writeRepoErr(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", "attachment; filename=\"payslip-"+slip.PeriodCode+".pdf\"")
	if err := service.GeneratePayslipPDF(slip, w); err != nil {
		WriteErr(w, http.StatusInternalServerError, "PDF_FAILED", err.Error())
	}
}
