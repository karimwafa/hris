package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/factory-payroll/backend/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/shopspring/decimal"
)

type PayGroupDTO struct {
	ID               uuid.UUID `json:"id"`
	Code             string    `json:"code"`
	Name             string    `json:"name"`
	PayFrequency     string    `json:"pay_frequency"`
	CutoffStartDay   *int      `json:"cutoff_start_day,omitempty"`
	CutoffEndDay     *int      `json:"cutoff_end_day,omitempty"`
	WeeklyCutoffDay  *int      `json:"weekly_cutoff_day,omitempty"`
	PaymentDayOffset int       `json:"payment_day_offset"`
	DefaultPolicyID  uuid.UUID `json:"default_policy_id"`
	IsActive         bool      `json:"is_active"`
}

type PayrollPolicyDTO struct {
	ID                      uuid.UUID       `json:"id"`
	Code                    string          `json:"code"`
	Name                    string          `json:"name"`
	EffectiveFrom           string          `json:"effective_from"`
	OvertimeCalcMethod      string          `json:"overtime_calc_method"`
	OvertimeSalaryBasis     string          `json:"overtime_salary_basis"`
	OvertimeCustomDivisor   decimal.Decimal `json:"overtime_custom_divisor"`
	FixedOvertimeHourlyRate decimal.Decimal `json:"fixed_overtime_hourly_rate"`
	OvertimeRoundingMode    string          `json:"overtime_rounding_mode"`
	OvertimeMinMinutes      int             `json:"overtime_min_minutes"`
	AbsentDeductionMethod   string          `json:"absent_deduction_method"`
	AbsentDeductionDivisor  int             `json:"absent_deduction_divisor"`
	AbsentFixedAmount       decimal.Decimal `json:"absent_fixed_amount"`
	ProrateMethod           string          `json:"prorate_method"`
	BPJSKesEnabled          bool            `json:"bpjs_kes_enabled"`
	BPJSKesEmpRate          decimal.Decimal `json:"bpjs_kes_emp_rate"`
	BPJSKesCompRate         decimal.Decimal `json:"bpjs_kes_comp_rate"`
	BPJSKesSalaryCap        decimal.Decimal `json:"bpjs_kes_salary_cap"`
	BPJSTKEnabled           bool            `json:"bpjs_tk_enabled"`
	BPJSJHTEmpRate          decimal.Decimal `json:"bpjs_jht_emp_rate"`
	BPJSJHTCompRate         decimal.Decimal `json:"bpjs_jht_comp_rate"`
	BPJSJPEmpRate           decimal.Decimal `json:"bpjs_jp_emp_rate"`
	BPJSJPCompRate          decimal.Decimal `json:"bpjs_jp_comp_rate"`
	BPJSJPSalaryCap         decimal.Decimal `json:"bpjs_jp_salary_cap"`
	BPJSJKKCompRate         decimal.Decimal `json:"bpjs_jkk_comp_rate"`
	BPJSJKMCompRate         decimal.Decimal `json:"bpjs_jkm_comp_rate"`
	PPh21Enabled            bool            `json:"pph21_enabled"`
	PPh21Scheme             string          `json:"pph21_scheme"`
	PPh21UseTER             bool            `json:"pph21_use_ter"`
	IsActive                bool            `json:"is_active"`
}

type SalaryComponentDTO struct {
	ID         uuid.UUID `json:"id"`
	Code       string    `json:"code"`
	Name       string    `json:"name"`
	Category   string    `json:"category"`
	CalcType   string    `json:"calc_type"`
	IsTaxable  bool      `json:"is_taxable"`
	IsBPJSBase bool      `json:"is_bpjs_base"`
	IsProrated bool      `json:"is_prorated"`
	SortOrder  int       `json:"sort_order"`
	IsActive   bool      `json:"is_active"`
}

type LoanDTO struct {
	ID                uuid.UUID       `json:"id"`
	EmployeeID        uuid.UUID       `json:"employee_id"`
	EmployeeNo        string          `json:"employee_no"`
	FullName          string          `json:"full_name"`
	LoanDate          string          `json:"loan_date"`
	PrincipalAmount   decimal.Decimal `json:"principal_amount"`
	TotalInstallments int             `json:"total_installments"`
	InstallmentAmount decimal.Decimal `json:"installment_amount"`
	RemainingBalance  decimal.Decimal `json:"remaining_balance"`
	Status            string          `json:"status"`
	Notes             string          `json:"notes,omitempty"`
}

type PayrollPeriodDTO struct {
	ID                  uuid.UUID `json:"id"`
	PayGroupID          uuid.UUID `json:"pay_group_id"`
	PolicyID            uuid.UUID `json:"policy_id"`
	PeriodCode          string    `json:"period_code"`
	Name                string    `json:"name"`
	PeriodStartDate     string    `json:"period_start_date"`
	PeriodEndDate       string    `json:"period_end_date"`
	AttendanceStartDate string    `json:"attendance_start_date"`
	AttendanceEndDate   string    `json:"attendance_end_date"`
	PaymentDate         *string   `json:"payment_date,omitempty"`
	Status              string    `json:"status"`
}

type PayslipDetailDTO struct {
	ID                   uuid.UUID              `json:"id"`
	PayrollPeriodID      uuid.UUID              `json:"payroll_period_id"`
	PeriodCode           string                 `json:"period_code"`
	PeriodName           string                 `json:"period_name"`
	EmployeeID           uuid.UUID              `json:"employee_id"`
	EmployeeSnapshot     map[string]any         `json:"employee_snapshot"`
	AttendanceSnapshot   map[string]any         `json:"attendance_snapshot"`
	GrossEarnings        decimal.Decimal        `json:"gross_earnings"`
	TotalDeductions      decimal.Decimal        `json:"total_deductions"`
	BPJSEmployeeTotal    decimal.Decimal        `json:"bpjs_employee_total"`
	BPJSCompanyTotal     decimal.Decimal        `json:"bpjs_company_total"`
	PPh21SchemeUsed      string                 `json:"pph21_scheme_used"`
	PPh21AllowanceAmount decimal.Decimal        `json:"pph21_allowance_amount"`
	PPh21Amount          decimal.Decimal        `json:"pph21_amount"`
	NetPay               decimal.Decimal        `json:"net_pay"`
	Status               string                 `json:"status"`
	Items                []GeneratedPayslipItem `json:"items,omitempty"`
}

func (r *PayrollRepository) ListPayGroups(ctx context.Context) ([]PayGroupDTO, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, code, name, pay_frequency, cutoff_start_day, cutoff_end_day,
		       weekly_cutoff_day, payment_day_offset, default_policy_id, is_active
		FROM pay_groups ORDER BY code
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []PayGroupDTO
	for rows.Next() {
		var p PayGroupDTO
		if err := rows.Scan(&p.ID, &p.Code, &p.Name, &p.PayFrequency, &p.CutoffStartDay,
			&p.CutoffEndDay, &p.WeeklyCutoffDay, &p.PaymentDayOffset, &p.DefaultPolicyID, &p.IsActive); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, nil
}

func (r *PayrollRepository) CreatePayGroup(ctx context.Context, p PayGroupDTO) (uuid.UUID, error) {
	var id uuid.UUID
	err := r.db.QueryRow(ctx, `
		INSERT INTO pay_groups (code, name, pay_frequency, cutoff_start_day, cutoff_end_day, weekly_cutoff_day, payment_day_offset, default_policy_id)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
		RETURNING id
	`, p.Code, p.Name, p.PayFrequency, p.CutoffStartDay, p.CutoffEndDay, p.WeeklyCutoffDay, p.PaymentDayOffset, p.DefaultPolicyID).Scan(&id)
	return id, err
}

func (r *PayrollRepository) UpdatePayGroup(ctx context.Context, id uuid.UUID, p PayGroupDTO) error {
	ct, err := r.db.Exec(ctx, `
		UPDATE pay_groups
		SET name=$2, pay_frequency=$3, cutoff_start_day=$4, cutoff_end_day=$5,
		    weekly_cutoff_day=$6, payment_day_offset=$7, default_policy_id=$8, is_active=$9
		WHERE id=$1
	`, id, p.Name, p.PayFrequency, p.CutoffStartDay, p.CutoffEndDay, p.WeeklyCutoffDay, p.PaymentDayOffset, p.DefaultPolicyID, p.IsActive)
	if err == nil && ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

func (r *PayrollRepository) ListPolicies(ctx context.Context) ([]PayrollPolicyDTO, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, code, name, to_char(effective_from, 'YYYY-MM-DD'),
		       overtime_calc_method, overtime_salary_basis, overtime_custom_divisor,
		       fixed_overtime_hourly_rate, overtime_rounding_mode, overtime_min_minutes,
		       absent_deduction_method, absent_deduction_divisor, absent_fixed_amount, prorate_method,
		       bpjs_kes_enabled, bpjs_kes_emp_rate, bpjs_kes_comp_rate, bpjs_kes_salary_cap,
		       bpjs_tk_enabled, bpjs_jht_emp_rate, bpjs_jht_comp_rate, bpjs_jp_emp_rate,
		       bpjs_jp_comp_rate, bpjs_jp_salary_cap, bpjs_jkk_comp_rate, bpjs_jkm_comp_rate,
		       pph21_enabled, pph21_scheme, pph21_use_ter, is_active
		FROM payroll_policies ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []PayrollPolicyDTO
	for rows.Next() {
		var p PayrollPolicyDTO
		if err := rows.Scan(
			&p.ID, &p.Code, &p.Name, &p.EffectiveFrom,
			&p.OvertimeCalcMethod, &p.OvertimeSalaryBasis, &p.OvertimeCustomDivisor,
			&p.FixedOvertimeHourlyRate, &p.OvertimeRoundingMode, &p.OvertimeMinMinutes,
			&p.AbsentDeductionMethod, &p.AbsentDeductionDivisor, &p.AbsentFixedAmount, &p.ProrateMethod,
			&p.BPJSKesEnabled, &p.BPJSKesEmpRate, &p.BPJSKesCompRate, &p.BPJSKesSalaryCap,
			&p.BPJSTKEnabled, &p.BPJSJHTEmpRate, &p.BPJSJHTCompRate, &p.BPJSJPEmpRate,
			&p.BPJSJPCompRate, &p.BPJSJPSalaryCap, &p.BPJSJKKCompRate, &p.BPJSJKMCompRate,
			&p.PPh21Enabled, &p.PPh21Scheme, &p.PPh21UseTER, &p.IsActive,
		); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, nil
}

func (r *PayrollRepository) CreatePolicy(ctx context.Context, p PayrollPolicyDTO) (uuid.UUID, error) {
	var id uuid.UUID
	err := r.db.QueryRow(ctx, `
		INSERT INTO payroll_policies (
			code, name, effective_from, overtime_calc_method, overtime_salary_basis,
			overtime_custom_divisor, fixed_overtime_hourly_rate, overtime_rounding_mode, overtime_min_minutes,
			absent_deduction_method, absent_deduction_divisor, absent_fixed_amount, prorate_method,
			bpjs_kes_enabled, bpjs_kes_emp_rate, bpjs_kes_comp_rate, bpjs_kes_salary_cap,
			bpjs_tk_enabled, bpjs_jht_emp_rate, bpjs_jht_comp_rate, bpjs_jp_emp_rate,
			bpjs_jp_comp_rate, bpjs_jp_salary_cap, bpjs_jkk_comp_rate, bpjs_jkm_comp_rate,
			pph21_enabled, pph21_scheme, pph21_use_ter
		) VALUES (
			$1,$2,$3::date,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,
			$14,$15,$16,$17,$18,$19,$20,$21,$22,$23,$24,$25,$26,$27,$28
		) RETURNING id
	`,
		p.Code, p.Name, p.EffectiveFrom, p.OvertimeCalcMethod, p.OvertimeSalaryBasis,
		p.OvertimeCustomDivisor, p.FixedOvertimeHourlyRate, p.OvertimeRoundingMode, p.OvertimeMinMinutes,
		p.AbsentDeductionMethod, p.AbsentDeductionDivisor, p.AbsentFixedAmount, p.ProrateMethod,
		p.BPJSKesEnabled, p.BPJSKesEmpRate, p.BPJSKesCompRate, p.BPJSKesSalaryCap,
		p.BPJSTKEnabled, p.BPJSJHTEmpRate, p.BPJSJHTCompRate, p.BPJSJPEmpRate,
		p.BPJSJPCompRate, p.BPJSJPSalaryCap, p.BPJSJKKCompRate, p.BPJSJKMCompRate,
		p.PPh21Enabled, p.PPh21Scheme, p.PPh21UseTER,
	).Scan(&id)
	return id, err
}

func (r *PayrollRepository) UpdatePolicy(ctx context.Context, id uuid.UUID, p PayrollPolicyDTO) error {
	ct, err := r.db.Exec(ctx, `
		UPDATE payroll_policies SET
			name=$2, effective_from=$3::date, overtime_calc_method=$4, overtime_salary_basis=$5,
			overtime_custom_divisor=$6, fixed_overtime_hourly_rate=$7, overtime_rounding_mode=$8, overtime_min_minutes=$9,
			absent_deduction_method=$10, absent_deduction_divisor=$11, absent_fixed_amount=$12, prorate_method=$13,
			bpjs_kes_enabled=$14, bpjs_kes_emp_rate=$15, bpjs_kes_comp_rate=$16, bpjs_kes_salary_cap=$17,
			bpjs_tk_enabled=$18, bpjs_jht_emp_rate=$19, bpjs_jht_comp_rate=$20, bpjs_jp_emp_rate=$21,
			bpjs_jp_comp_rate=$22, bpjs_jp_salary_cap=$23, bpjs_jkk_comp_rate=$24, bpjs_jkm_comp_rate=$25,
			pph21_enabled=$26, pph21_scheme=$27, pph21_use_ter=$28, is_active=$29, updated_at=NOW()
		WHERE id=$1
	`,
		id, p.Name, p.EffectiveFrom, p.OvertimeCalcMethod, p.OvertimeSalaryBasis,
		p.OvertimeCustomDivisor, p.FixedOvertimeHourlyRate, p.OvertimeRoundingMode, p.OvertimeMinMinutes,
		p.AbsentDeductionMethod, p.AbsentDeductionDivisor, p.AbsentFixedAmount, p.ProrateMethod,
		p.BPJSKesEnabled, p.BPJSKesEmpRate, p.BPJSKesCompRate, p.BPJSKesSalaryCap,
		p.BPJSTKEnabled, p.BPJSJHTEmpRate, p.BPJSJHTCompRate, p.BPJSJPEmpRate,
		p.BPJSJPCompRate, p.BPJSJPSalaryCap, p.BPJSJKKCompRate, p.BPJSJKMCompRate,
		p.PPh21Enabled, p.PPh21Scheme, p.PPh21UseTER, p.IsActive,
	)
	if err == nil && ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

func (r *PayrollRepository) ReplaceOvertimeTiers(ctx context.Context, policyID uuid.UUID, tiers []domain.OvertimeRuleTier) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `DELETE FROM overtime_rule_tiers WHERE policy_id = $1`, policyID); err != nil {
		return err
	}
	for _, t := range tiers {
		if _, err := tx.Exec(ctx, `
			INSERT INTO overtime_rule_tiers (policy_id, day_type, from_hour, to_hour, multiplier)
			VALUES ($1, $2, $3, $4, $5)
		`, policyID, string(t.DayType), t.FromHour, t.ToHour, t.Multiplier); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (r *PayrollRepository) ReplaceLateRules(ctx context.Context, policyID uuid.UUID, rules []domain.LatePenaltyRule) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `DELETE FROM late_penalty_rules WHERE policy_id = $1`, policyID); err != nil {
		return err
	}
	for _, lr := range rules {
		if _, err := tx.Exec(ctx, `
			INSERT INTO late_penalty_rules (policy_id, rule_target, calc_mode, min_minutes, max_minutes, block_minutes, penalty_amount, forfeit_component_code, is_active)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
		`, policyID, lr.RuleTarget, string(lr.CalcMode), lr.MinMinutes, lr.MaxMinutes, lr.BlockMinutes, lr.PenaltyAmount, lr.ForfeitComponentCode, lr.IsActive); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (r *PayrollRepository) ListSalaryComponents(ctx context.Context) ([]SalaryComponentDTO, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, code, name, category, calc_type, is_taxable, is_bpjs_base, is_prorated, sort_order, is_active
		FROM salary_components ORDER BY sort_order, code
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []SalaryComponentDTO
	for rows.Next() {
		var c SalaryComponentDTO
		if err := rows.Scan(&c.ID, &c.Code, &c.Name, &c.Category, &c.CalcType,
			&c.IsTaxable, &c.IsBPJSBase, &c.IsProrated, &c.SortOrder, &c.IsActive); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, nil
}

func (r *PayrollRepository) CreateSalaryComponent(ctx context.Context, c SalaryComponentDTO) (uuid.UUID, error) {
	var id uuid.UUID
	err := r.db.QueryRow(ctx, `
		INSERT INTO salary_components (code, name, category, calc_type, is_taxable, is_bpjs_base, is_prorated, sort_order)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8) RETURNING id
	`, c.Code, c.Name, c.Category, c.CalcType, c.IsTaxable, c.IsBPJSBase, c.IsProrated, c.SortOrder).Scan(&id)
	return id, err
}

func (r *PayrollRepository) UpdateSalaryComponent(ctx context.Context, id uuid.UUID, c SalaryComponentDTO) error {
	ct, err := r.db.Exec(ctx, `
		UPDATE salary_components
		SET name=$2, category=$3, calc_type=$4, is_taxable=$5, is_bpjs_base=$6, is_prorated=$7, sort_order=$8, is_active=$9
		WHERE id=$1
	`, id, c.Name, c.Category, c.CalcType, c.IsTaxable, c.IsBPJSBase, c.IsProrated, c.SortOrder, c.IsActive)
	if err == nil && ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

func (r *PayrollRepository) ListLoans(ctx context.Context) ([]LoanDTO, error) {
	rows, err := r.db.Query(ctx, `
		SELECT l.id, l.employee_id, e.employee_no, e.full_name, to_char(l.loan_date, 'YYYY-MM-DD'),
		       l.principal_amount, l.total_installments, l.installment_amount, l.remaining_balance,
		       l.status, COALESCE(l.notes, '')
		FROM employee_loans l
		JOIN employees e ON e.id = l.employee_id
		ORDER BY l.created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []LoanDTO
	for rows.Next() {
		var l LoanDTO
		if err := rows.Scan(&l.ID, &l.EmployeeID, &l.EmployeeNo, &l.FullName, &l.LoanDate,
			&l.PrincipalAmount, &l.TotalInstallments, &l.InstallmentAmount, &l.RemainingBalance,
			&l.Status, &l.Notes); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, nil
}

func (r *PayrollRepository) CreateLoan(ctx context.Context, empID uuid.UUID, loanDate string, principal decimal.Decimal, installments int, notes string, actorID uuid.UUID) (uuid.UUID, error) {
	if installments <= 0 || principal.LessThanOrEqual(decimal.Zero) {
		return uuid.Nil, fmt.Errorf("principal and installments must be positive")
	}
	instAmt := principal.Div(decimal.NewFromInt(int64(installments))).Round(2)
	var id uuid.UUID
	err := r.db.QueryRow(ctx, `
		INSERT INTO employee_loans (employee_id, loan_date, principal_amount, total_installments, installment_amount, remaining_balance, notes, approved_by)
		VALUES ($1, $2::date, $3, $4, $5, $3, $6, $7)
		RETURNING id
	`, empID, loanDate, principal, installments, instAmt, notes, actorID).Scan(&id)
	return id, err
}

func (r *PayrollRepository) ListPayrollPeriods(ctx context.Context) ([]PayrollPeriodDTO, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, pay_group_id, policy_id, period_code, name,
		       to_char(period_start_date, 'YYYY-MM-DD'), to_char(period_end_date, 'YYYY-MM-DD'),
		       to_char(attendance_start_date, 'YYYY-MM-DD'), to_char(attendance_end_date, 'YYYY-MM-DD'),
		       to_char(payment_date, 'YYYY-MM-DD'), status
		FROM payroll_periods
		ORDER BY period_start_date DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []PayrollPeriodDTO
	for rows.Next() {
		var p PayrollPeriodDTO
		if err := rows.Scan(
			&p.ID, &p.PayGroupID, &p.PolicyID, &p.PeriodCode, &p.Name,
			&p.PeriodStartDate, &p.PeriodEndDate, &p.AttendanceStartDate, &p.AttendanceEndDate,
			&p.PaymentDate, &p.Status,
		); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, nil
}

func (r *PayrollRepository) CreatePayrollPeriod(ctx context.Context, p PayrollPeriodDTO) (uuid.UUID, error) {
	var id uuid.UUID
	err := r.db.QueryRow(ctx, `
		INSERT INTO payroll_periods (
			pay_group_id, policy_id, period_code, name,
			period_start_date, period_end_date, attendance_start_date, attendance_end_date, payment_date
		) VALUES ($1,$2,$3,$4,$5::date,$6::date,$7::date,$8::date,$9::date)
		RETURNING id
	`, p.PayGroupID, p.PolicyID, p.PeriodCode, p.Name,
		p.PeriodStartDate, p.PeriodEndDate, p.AttendanceStartDate, p.AttendanceEndDate, p.PaymentDate,
	).Scan(&id)
	return id, err
}

func (r *PayrollRepository) ListPeriodPayslips(ctx context.Context, periodID uuid.UUID) ([]PayslipDetailDTO, error) {
	rows, err := r.db.Query(ctx, `
		SELECT ps.id, ps.payroll_period_id, pp.period_code, pp.name, ps.employee_id,
		       ps.employee_snapshot, ps.attendance_snapshot,
		       ps.gross_earnings, ps.total_deductions, ps.bpjs_employee_total, ps.bpjs_company_total,
		       ps.pph21_scheme_used, ps.pph21_allowance_amount, ps.pph21_amount, ps.net_pay, ps.status
		FROM payslips ps
		JOIN payroll_periods pp ON pp.id = ps.payroll_period_id
		WHERE ps.payroll_period_id = $1
		ORDER BY ps.employee_snapshot->>'employee_no'
	`, periodID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []PayslipDetailDTO
	for rows.Next() {
		var d PayslipDetailDTO
		var empRaw, attRaw []byte
		if err := rows.Scan(
			&d.ID, &d.PayrollPeriodID, &d.PeriodCode, &d.PeriodName, &d.EmployeeID,
			&empRaw, &attRaw, &d.GrossEarnings, &d.TotalDeductions,
			&d.BPJSEmployeeTotal, &d.BPJSCompanyTotal, &d.PPh21SchemeUsed,
			&d.PPh21AllowanceAmount, &d.PPh21Amount, &d.NetPay, &d.Status,
		); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(empRaw, &d.EmployeeSnapshot)
		_ = json.Unmarshal(attRaw, &d.AttendanceSnapshot)
		out = append(out, d)
	}
	return out, nil
}

func (r *PayrollRepository) AdjustPayslipItem(ctx context.Context, payslipID uuid.UUID, code, name, category string, amount decimal.Decimal, notes string) error {
	if category != "EARNING" && category != "DEDUCTION" {
		return fmt.Errorf("category must be EARNING or DEDUCTION")
	}
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var status string
	err = tx.QueryRow(ctx, `SELECT status FROM payslips WHERE id = $1 FOR UPDATE`, payslipID).Scan(&status)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if status != "DRAFT" {
		return ErrPayrollLocked
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO payslip_items (payslip_id, component_code, component_name, category, quantity, rate, amount, notes)
		VALUES ($1, $2, $3, $4, 1, $5, $5, $6)
	`, payslipID, code, name, category, amount, notes); err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, `
		UPDATE payslips p
		SET gross_earnings = COALESCE((SELECT SUM(amount) FROM payslip_items WHERE payslip_id = p.id AND category = 'EARNING'), 0),
		    total_deductions = COALESCE((SELECT SUM(amount) FROM payslip_items WHERE payslip_id = p.id AND category = 'DEDUCTION'), 0),
		    net_pay = COALESCE((SELECT SUM(amount) FROM payslip_items WHERE payslip_id = p.id AND category = 'EARNING'), 0)
		            - COALESCE((SELECT SUM(amount) FROM payslip_items WHERE payslip_id = p.id AND category = 'DEDUCTION'), 0)
		WHERE p.id = $1
	`, payslipID); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *PayrollRepository) MarkPeriodPaid(ctx context.Context, periodID, actorUserID uuid.UUID) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var status string
	err = tx.QueryRow(ctx, `SELECT status FROM payroll_periods WHERE id = $1 FOR UPDATE`, periodID).Scan(&status)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if status != "APPROVED" {
		return fmt.Errorf("period must be APPROVED before marking paid (current: %s)", status)
	}

	// Record loan installments for employees who had LOAN_INSTALLMENT on this period's payslips.
	loanRows, err := tx.Query(ctx, `
		SELECT l.id, ps.id, pi.amount, l.remaining_balance,
		       COALESCE((SELECT MAX(li.installment_number) FROM loan_installments li WHERE li.loan_id = l.id), 0) + 1
		FROM payslips ps
		JOIN payslip_items pi ON pi.payslip_id = ps.id AND pi.component_code = 'LOAN_INSTALLMENT'
		JOIN employee_loans l ON l.employee_id = ps.employee_id AND l.status = 'ACTIVE' AND l.remaining_balance > 0
		WHERE ps.payroll_period_id = $1
	`, periodID)
	if err != nil {
		return err
	}
	type loanUpdate struct {
		loanID, payslipID uuid.UUID
		paid, rem         decimal.Decimal
		instNo            int
	}
	var updates []loanUpdate
	for loanRows.Next() {
		var u loanUpdate
		if err := loanRows.Scan(&u.loanID, &u.payslipID, &u.paid, &u.rem, &u.instNo); err != nil {
			loanRows.Close()
			return err
		}
		updates = append(updates, u)
	}
	loanRows.Close()

	for _, u := range updates {
		if _, err := tx.Exec(ctx, `
			INSERT INTO loan_installments (loan_id, payslip_id, installment_number, amount_paid)
			VALUES ($1, $2, $3, $4)
		`, u.loanID, u.payslipID, u.instNo, u.paid); err != nil {
			return err
		}
		newRem := u.rem.Sub(u.paid)
		newStatus := "ACTIVE"
		if newRem.LessThanOrEqual(decimal.Zero) {
			newRem = decimal.Zero
			newStatus = "PAID_OFF"
		}
		if _, err := tx.Exec(ctx, `
			UPDATE employee_loans SET remaining_balance = $2, status = $3 WHERE id = $1
		`, u.loanID, newRem, newStatus); err != nil {
			return err
		}
	}

	if _, err := tx.Exec(ctx, `UPDATE payroll_periods SET status = 'PAID' WHERE id = $1`, periodID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE payslips SET status = 'PAID' WHERE payroll_period_id = $1`, periodID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO audit_logs (actor_user_id, action, entity_type, entity_id, new_values)
		VALUES ($1, 'MARK_PAYROLL_PAID', 'payroll_periods', $2, '{"status":"PAID"}'::jsonb)
	`, actorUserID, periodID); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *PayrollRepository) ListEmployeePayslips(ctx context.Context, empID uuid.UUID) ([]PayslipDetailDTO, error) {
	rows, err := r.db.Query(ctx, `
		SELECT ps.id, ps.payroll_period_id, pp.period_code, pp.name, ps.employee_id,
		       ps.employee_snapshot, ps.attendance_snapshot,
		       ps.gross_earnings, ps.total_deductions, ps.bpjs_employee_total, ps.bpjs_company_total,
		       ps.pph21_scheme_used, ps.pph21_allowance_amount, ps.pph21_amount, ps.net_pay, ps.status
		FROM payslips ps
		JOIN payroll_periods pp ON pp.id = ps.payroll_period_id
		WHERE ps.employee_id = $1 AND ps.status IN ('FINAL', 'PAID')
		ORDER BY pp.period_start_date DESC
	`, empID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []PayslipDetailDTO
	for rows.Next() {
		var d PayslipDetailDTO
		var empRaw, attRaw []byte
		if err := rows.Scan(
			&d.ID, &d.PayrollPeriodID, &d.PeriodCode, &d.PeriodName, &d.EmployeeID,
			&empRaw, &attRaw, &d.GrossEarnings, &d.TotalDeductions,
			&d.BPJSEmployeeTotal, &d.BPJSCompanyTotal, &d.PPh21SchemeUsed,
			&d.PPh21AllowanceAmount, &d.PPh21Amount, &d.NetPay, &d.Status,
		); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(empRaw, &d.EmployeeSnapshot)
		_ = json.Unmarshal(attRaw, &d.AttendanceSnapshot)
		out = append(out, d)
	}
	return out, nil
}

func (r *PayrollRepository) GetPayslipDetail(ctx context.Context, payslipID uuid.UUID, empIDFilter *uuid.UUID) (*PayslipDetailDTO, error) {
	var d PayslipDetailDTO
	var empRaw, attRaw []byte
	err := r.db.QueryRow(ctx, `
		SELECT ps.id, ps.payroll_period_id, pp.period_code, pp.name, ps.employee_id,
		       ps.employee_snapshot, ps.attendance_snapshot,
		       ps.gross_earnings, ps.total_deductions, ps.bpjs_employee_total, ps.bpjs_company_total,
		       ps.pph21_scheme_used, ps.pph21_allowance_amount, ps.pph21_amount, ps.net_pay, ps.status
		FROM payslips ps
		JOIN payroll_periods pp ON pp.id = ps.payroll_period_id
		WHERE ps.id = $1 AND ($2::uuid IS NULL OR ps.employee_id = $2)
	`, payslipID, empIDFilter).Scan(
		&d.ID, &d.PayrollPeriodID, &d.PeriodCode, &d.PeriodName, &d.EmployeeID,
		&empRaw, &attRaw, &d.GrossEarnings, &d.TotalDeductions,
		&d.BPJSEmployeeTotal, &d.BPJSCompanyTotal, &d.PPh21SchemeUsed,
		&d.PPh21AllowanceAmount, &d.PPh21Amount, &d.NetPay, &d.Status,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	_ = json.Unmarshal(empRaw, &d.EmployeeSnapshot)
	_ = json.Unmarshal(attRaw, &d.AttendanceSnapshot)

	itemRows, err := r.db.Query(ctx, `
		SELECT component_id, component_code, component_name, category, quantity, rate, amount, COALESCE(notes, '')
		FROM payslip_items
		WHERE payslip_id = $1
		ORDER BY CASE category WHEN 'EARNING' THEN 1 WHEN 'DEDUCTION' THEN 2 ELSE 3 END, component_code
	`, payslipID)
	if err != nil {
		return nil, err
	}
	defer itemRows.Close()
	for itemRows.Next() {
		var it GeneratedPayslipItem
		if err := itemRows.Scan(&it.ComponentID, &it.ComponentCode, &it.ComponentName, &it.Category,
			&it.Quantity, &it.Rate, &it.Amount, &it.Notes); err != nil {
			return nil, err
		}
		d.Items = append(d.Items, it)
	}
	return &d, nil
}

// Keep unused time import guarded by referencing time.Time if needed.
var _ = time.Time{}
