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
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"
)

type PayrollRepository struct {
	db *pgxpool.Pool
}

func NewPayrollRepository(db *pgxpool.Pool) *PayrollRepository {
	return &PayrollRepository{db: db}
}

type PayrollPeriodBundle struct {
	PeriodID            uuid.UUID
	PayGroupID          uuid.UUID
	Policy              domain.PayrollPolicy
	OvertimeTiers       []domain.OvertimeRuleTier
	LateRules           []domain.LatePenaltyRule
	TERRates            []domain.TERRate
	PeriodStartDate     time.Time
	PeriodEndDate       time.Time
	AttendanceStartDate time.Time
	AttendanceEndDate   time.Time
	Status              string
}

type EmployeePayrollInput struct {
	EmployeeID        uuid.UUID
	EmployeeNo        string
	FullName          string
	DepartmentName    string
	PositionName      string
	PTKPStatus        string
	HireDate          time.Time
	ResignDate        *time.Time
	BPJSKesActive     bool
	BPJSTKActive      bool
	BankName          string
	BankAccountNumber string
	BankAccountHolder string
	BaseSalary        decimal.Decimal
	SalaryBasis       string
	PPh21Override     string
	SalaryItems       []EmployeeSalaryItemRow
}

type EmployeeSalaryItemRow struct {
	ComponentID   uuid.UUID
	ComponentCode string
	ComponentName string
	Category      string
	CalcType      string
	IsTaxable     bool
	IsBPJSBase    bool
	IsProrated    bool
	Amount        decimal.Decimal
}

type DailyAttendanceRow struct {
	WorkDate          time.Time
	Status            string
	HasFlaggedLogs    bool
	LateMinutes       int
	EarlyLeaveMinutes int
	ShiftAllowance    decimal.Decimal
}

type ApprovedOvertimeRow struct {
	DayType         domain.OvertimeDayType
	ApprovedMinutes int
}

type ActiveLoanRow struct {
	LoanID            uuid.UUID
	InstallmentAmount decimal.Decimal
	RemainingBalance  decimal.Decimal
	NextInstallmentNo int
}

type GeneratedPayslip struct {
	EmployeeID           uuid.UUID
	EmployeeSnapshot     json.RawMessage
	AttendanceSnapshot   json.RawMessage
	GrossEarnings        decimal.Decimal
	TotalDeductions      decimal.Decimal
	BPJSEmployeeTotal    decimal.Decimal
	BPJSCompanyTotal     decimal.Decimal
	PPh21SchemeUsed      domain.PPh21Scheme
	PPh21AllowanceAmount decimal.Decimal
	PPh21Amount          decimal.Decimal
	NetPay               decimal.Decimal
	Items                []GeneratedPayslipItem
	LoanID               *uuid.UUID
	LoanInstallmentNo    int
	LoanAmount           decimal.Decimal
}

type GeneratedPayslipItem struct {
	ComponentID   *uuid.UUID
	ComponentCode string
	ComponentName string
	Category      string
	Quantity      decimal.Decimal
	Rate          decimal.Decimal
	Amount        decimal.Decimal
	Notes         string
}

type BankExportRow struct {
	EmployeeNo        string
	FullName          string
	BankName          string
	BankAccountNumber string
	BankAccountHolder string
	NetPay            decimal.Decimal
}

func (r *PayrollRepository) LoadPeriodBundle(ctx context.Context, periodID uuid.UUID) (*PayrollPeriodBundle, error) {
	var b PayrollPeriodBundle
	err := r.db.QueryRow(ctx, `
		SELECT pp.id, pp.pay_group_id, pp.period_start_date, pp.period_end_date,
		       pp.attendance_start_date, pp.attendance_end_date, pp.status,
		       pol.id, pol.code, pol.name, pol.overtime_calc_method, pol.overtime_salary_basis,
		       pol.overtime_custom_divisor, pol.fixed_overtime_hourly_rate, pol.overtime_rounding_mode,
		       pol.overtime_min_minutes, pol.absent_deduction_method, pol.absent_deduction_divisor,
		       pol.absent_fixed_amount,
		       pol.bpjs_kes_enabled, pol.bpjs_kes_emp_rate, pol.bpjs_kes_comp_rate, pol.bpjs_kes_salary_cap,
		       pol.bpjs_tk_enabled, pol.bpjs_jht_emp_rate, pol.bpjs_jht_comp_rate,
		       pol.bpjs_jp_emp_rate, pol.bpjs_jp_comp_rate, pol.bpjs_jp_salary_cap,
		       pol.bpjs_jkk_comp_rate, pol.bpjs_jkm_comp_rate,
		       pol.pph21_enabled, pol.pph21_scheme, pol.pph21_use_ter
		FROM payroll_periods pp
		JOIN payroll_policies pol ON pol.id = pp.policy_id
		WHERE pp.id = $1
	`, periodID).Scan(
		&b.PeriodID, &b.PayGroupID, &b.PeriodStartDate, &b.PeriodEndDate,
		&b.AttendanceStartDate, &b.AttendanceEndDate, &b.Status,
		&b.Policy.ID, &b.Policy.Code, &b.Policy.Name, &b.Policy.OvertimeCalcMethod, &b.Policy.OvertimeSalaryBasis,
		&b.Policy.OvertimeCustomDivisor, &b.Policy.FixedOvertimeHourlyRate, &b.Policy.OvertimeRoundingMode,
		&b.Policy.OvertimeMinMinutes, &b.Policy.AbsentDeductionMethod, &b.Policy.AbsentDeductionDivisor,
		&b.Policy.AbsentFixedAmount,
		&b.Policy.BPJSKesEnabled, &b.Policy.BPJSKesEmpRate, &b.Policy.BPJSKesCompRate, &b.Policy.BPJSKesSalaryCap,
		&b.Policy.BPJSTKEnabled, &b.Policy.BPJSJHTEmpRate, &b.Policy.BPJSJHTCompRate,
		&b.Policy.BPJSJPEmpRate, &b.Policy.BPJSJPCompRate, &b.Policy.BPJSJPSalaryCap,
		&b.Policy.BPJSJKKCompRate, &b.Policy.BPJSJKMCompRate,
		&b.Policy.PPh21Enabled, &b.Policy.PPh21Scheme, &b.Policy.PPh21UseTER,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("load period bundle: %w", err)
	}

	otRows, err := r.db.Query(ctx, `
		SELECT day_type, from_hour, to_hour, multiplier
		FROM overtime_rule_tiers
		WHERE policy_id = $1
		ORDER BY day_type, from_hour
	`, b.Policy.ID)
	if err != nil {
		return nil, err
	}
	defer otRows.Close()
	for otRows.Next() {
		var t domain.OvertimeRuleTier
		if err := otRows.Scan(&t.DayType, &t.FromHour, &t.ToHour, &t.Multiplier); err != nil {
			return nil, err
		}
		b.OvertimeTiers = append(b.OvertimeTiers, t)
	}

	lateRows, err := r.db.Query(ctx, `
		SELECT rule_target, calc_mode, min_minutes, max_minutes, COALESCE(block_minutes, 1),
		       penalty_amount, COALESCE(forfeit_component_code, ''), is_active
		FROM late_penalty_rules
		WHERE policy_id = $1 AND is_active = TRUE
	`, b.Policy.ID)
	if err != nil {
		return nil, err
	}
	defer lateRows.Close()
	for lateRows.Next() {
		var lr domain.LatePenaltyRule
		if err := lateRows.Scan(
			&lr.RuleTarget, &lr.CalcMode, &lr.MinMinutes, &lr.MaxMinutes,
			&lr.BlockMinutes, &lr.PenaltyAmount, &lr.ForfeitComponentCode, &lr.IsActive,
		); err != nil {
			return nil, err
		}
		b.LateRules = append(b.LateRules, lr)
	}

	terRows, err := r.db.Query(ctx, `
		SELECT ter_category, min_gross, max_gross, effective_rate
		FROM pph21_ter_rates
		ORDER BY ter_category, min_gross
	`)
	if err != nil {
		return nil, err
	}
	defer terRows.Close()
	for terRows.Next() {
		var tr domain.TERRate
		if err := terRows.Scan(&tr.Category, &tr.MinGross, &tr.MaxGross, &tr.EffectiveRate); err != nil {
			return nil, err
		}
		b.TERRates = append(b.TERRates, tr)
	}

	return &b, nil
}

func (r *PayrollRepository) ListEmployeesForPayroll(ctx context.Context, payGroupID uuid.UUID, periodEnd time.Time) ([]EmployeePayrollInput, error) {
	const q = `
		SELECT e.id, e.employee_no, e.full_name,
		       COALESCE(d.name, ''), COALESCE(p.name, ''),
		       e.ptkp_status, e.hire_date, e.resign_date,
		       e.bpjs_kes_active, e.bpjs_tk_active,
		       COALESCE(e.bank_name, ''), COALESCE(e.bank_account_number, ''), COALESCE(e.bank_account_holder, ''),
		       ess.id, ess.base_salary, ess.salary_basis, COALESCE(ess.pph21_override, '')
		FROM employees e
		LEFT JOIN departments d ON d.id = e.department_id
		LEFT JOIN positions p ON p.id = e.position_id
		JOIN LATERAL (
			SELECT id, base_salary, salary_basis, pph21_override
			FROM employee_salary_structures s
			WHERE s.employee_id = e.id
			  AND s.is_active = TRUE
			  AND s.effective_from <= $2
			  AND (s.effective_to IS NULL OR s.effective_to >= $2)
			ORDER BY s.effective_from DESC
			LIMIT 1
		) ess ON TRUE
		WHERE e.pay_group_id = $1
		  AND e.employment_status = 'ACTIVE'
	`
	rows, err := r.db.Query(ctx, q, payGroupID, periodEnd.Format("2006-01-02"))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []EmployeePayrollInput
	var structureIDs []uuid.UUID
	idxByStruct := make(map[uuid.UUID]int)

	for rows.Next() {
		var emp EmployeePayrollInput
		var structID uuid.UUID
		if err := rows.Scan(
			&emp.EmployeeID, &emp.EmployeeNo, &emp.FullName,
			&emp.DepartmentName, &emp.PositionName,
			&emp.PTKPStatus, &emp.HireDate, &emp.ResignDate,
			&emp.BPJSKesActive, &emp.BPJSTKActive,
			&emp.BankName, &emp.BankAccountNumber, &emp.BankAccountHolder,
			&structID, &emp.BaseSalary, &emp.SalaryBasis, &emp.PPh21Override,
		); err != nil {
			return nil, err
		}
		idxByStruct[structID] = len(result)
		structureIDs = append(structureIDs, structID)
		result = append(result, emp)
	}

	if len(structureIDs) == 0 {
		return result, nil
	}

	itemRows, err := r.db.Query(ctx, `
		SELECT esi.structure_id, sc.id, sc.code, sc.name, sc.category, sc.calc_type,
		       sc.is_taxable, sc.is_bpjs_base, sc.is_prorated, esi.amount
		FROM employee_salary_items esi
		JOIN salary_components sc ON sc.id = esi.component_id
		WHERE esi.structure_id = ANY($1)
		  AND sc.is_active = TRUE
		ORDER BY sc.sort_order
	`, structureIDs)
	if err != nil {
		return nil, err
	}
	defer itemRows.Close()

	for itemRows.Next() {
		var structID uuid.UUID
		var item EmployeeSalaryItemRow
		if err := itemRows.Scan(
			&structID, &item.ComponentID, &item.ComponentCode, &item.ComponentName,
			&item.Category, &item.CalcType, &item.IsTaxable, &item.IsBPJSBase,
			&item.IsProrated, &item.Amount,
		); err != nil {
			return nil, err
		}
		idx := idxByStruct[structID]
		result[idx].SalaryItems = append(result[idx].SalaryItems, item)
	}
	return result, nil
}

func (r *PayrollRepository) LoadEmployeePeriodInputs(ctx context.Context, empID uuid.UUID, startDate, endDate time.Time) ([]DailyAttendanceRow, []ApprovedOvertimeRow, []ActiveLoanRow, error) {
	sStr := startDate.Format("2006-01-02")
	eStr := endDate.Format("2006-01-02")

	attRows, err := r.db.Query(ctx, `
		SELECT da.work_date, da.attendance_status, da.has_flagged_logs,
		       da.late_minutes, da.early_leave_minutes, COALESCE(s.shift_allowance_amount, 0)
		FROM daily_attendances da
		LEFT JOIN shifts s ON s.id = da.shift_id
		WHERE da.employee_id = $1 AND da.work_date BETWEEN $2 AND $3
	`, empID, sStr, eStr)
	if err != nil {
		return nil, nil, nil, err
	}
	defer attRows.Close()

	var daily []DailyAttendanceRow
	for attRows.Next() {
		var row DailyAttendanceRow
		if err := attRows.Scan(
			&row.WorkDate, &row.Status, &row.HasFlaggedLogs,
			&row.LateMinutes, &row.EarlyLeaveMinutes, &row.ShiftAllowance,
		); err != nil {
			return nil, nil, nil, err
		}
		daily = append(daily, row)
	}

	otRows, err := r.db.Query(ctx, `
		SELECT overtime_day_type, COALESCE(approved_minutes, actual_minutes, planned_minutes)
		FROM overtime_requests
		WHERE employee_id = $1
		  AND work_date BETWEEN $2 AND $3
		  AND status = 'APPROVED'
	`, empID, sStr, eStr)
	if err != nil {
		return nil, nil, nil, err
	}
	defer otRows.Close()

	var ots []ApprovedOvertimeRow
	for otRows.Next() {
		var o ApprovedOvertimeRow
		if err := otRows.Scan(&o.DayType, &o.ApprovedMinutes); err != nil {
			return nil, nil, nil, err
		}
		ots = append(ots, o)
	}

	loanRows, err := r.db.Query(ctx, `
		SELECT l.id, l.installment_amount, l.remaining_balance,
		       COALESCE((SELECT MAX(li.installment_number) FROM loan_installments li WHERE li.loan_id = l.id), 0) + 1
		FROM employee_loans l
		WHERE l.employee_id = $1 AND l.status = 'ACTIVE' AND l.remaining_balance > 0
	`, empID)
	if err != nil {
		return nil, nil, nil, err
	}
	defer loanRows.Close()

	var loans []ActiveLoanRow
	for loanRows.Next() {
		var l ActiveLoanRow
		if err := loanRows.Scan(&l.LoanID, &l.InstallmentAmount, &l.RemainingBalance, &l.NextInstallmentNo); err != nil {
			return nil, nil, nil, err
		}
		loans = append(loans, l)
	}

	return daily, ots, loans, nil
}

func (r *PayrollRepository) SaveCalculatedPayslips(ctx context.Context, periodID uuid.UUID, policySnap json.RawMessage, slips []GeneratedPayslip) error {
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
	if status == "APPROVED" || status == "PAID" || status == "CLOSED" {
		return ErrPayrollLocked
	}

	if _, err := tx.Exec(ctx, `DELETE FROM payslips WHERE payroll_period_id = $1`, periodID); err != nil {
		return err
	}

	for _, s := range slips {
		var slipID uuid.UUID
		err := tx.QueryRow(ctx, `
			INSERT INTO payslips (
				payroll_period_id, employee_id, employee_snapshot, attendance_snapshot,
				gross_earnings, total_deductions, bpjs_employee_total, bpjs_company_total,
				pph21_scheme_used, pph21_allowance_amount, pph21_amount, net_pay, status
			) VALUES ($1, $2, $3::jsonb, $4::jsonb, $5, $6, $7, $8, $9, $10, $11, $12, 'DRAFT')
			RETURNING id
		`,
			periodID, s.EmployeeID, string(s.EmployeeSnapshot), string(s.AttendanceSnapshot),
			s.GrossEarnings, s.TotalDeductions, s.BPJSEmployeeTotal, s.BPJSCompanyTotal,
			string(s.PPh21SchemeUsed), s.PPh21AllowanceAmount, s.PPh21Amount, s.NetPay,
		).Scan(&slipID)
		if err != nil {
			return fmt.Errorf("insert payslip: %w", err)
		}

		for _, it := range s.Items {
			if _, err := tx.Exec(ctx, `
				INSERT INTO payslip_items (
					payslip_id, component_id, component_code, component_name,
					category, quantity, rate, amount, notes
				) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
			`,
				slipID, it.ComponentID, it.ComponentCode, it.ComponentName,
				it.Category, it.Quantity, it.Rate, it.Amount, it.Notes,
			); err != nil {
				return fmt.Errorf("insert payslip item: %w", err)
			}
		}
	}

	if _, err := tx.Exec(ctx, `
		UPDATE payroll_periods
		SET status = 'CALCULATED', policy_snapshot = $2::jsonb, calculated_at = NOW()
		WHERE id = $1
	`, periodID, string(policySnap)); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *PayrollRepository) ApprovePeriod(ctx context.Context, periodID, actorUserID uuid.UUID) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var payGroupID uuid.UUID
	var attStart, attEnd time.Time
	var status string
	err = tx.QueryRow(ctx, `
		SELECT pay_group_id, attendance_start_date, attendance_end_date, status
		FROM payroll_periods
		WHERE id = $1 FOR UPDATE
	`, periodID).Scan(&payGroupID, &attStart, &attEnd, &status)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if status != "CALCULATED" {
		return fmt.Errorf("period must be CALCULATED before approval (current: %s)", status)
	}

	if _, err := tx.Exec(ctx, `
		UPDATE payroll_periods
		SET status = 'APPROVED', approved_by = $2, approved_at = NOW()
		WHERE id = $1
	`, periodID, actorUserID); err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, `UPDATE payslips SET status = 'FINAL' WHERE payroll_period_id = $1`, periodID); err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, `
		UPDATE daily_attendances da
		SET is_locked_for_payroll = TRUE, updated_at = NOW()
		FROM employees e
		WHERE da.employee_id = e.id
		  AND e.pay_group_id = $1
		  AND da.work_date BETWEEN $2 AND $3
	`, payGroupID, attStart.Format("2006-01-02"), attEnd.Format("2006-01-02")); err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO audit_logs (actor_user_id, action, entity_type, entity_id, new_values)
		VALUES ($1, 'APPROVE_PAYROLL_PERIOD', 'payroll_periods', $2, '{"status":"APPROVED"}'::jsonb)
	`, actorUserID, periodID); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *PayrollRepository) ListBankExportRows(ctx context.Context, periodID uuid.UUID) ([]BankExportRow, error) {
	rows, err := r.db.Query(ctx, `
		SELECT COALESCE(employee_snapshot->>'employee_no', ''),
		       COALESCE(employee_snapshot->>'full_name', ''),
		       COALESCE(employee_snapshot->>'bank_name', ''),
		       COALESCE(employee_snapshot->>'bank_account_number', ''),
		       COALESCE(employee_snapshot->>'bank_account_holder', ''),
		       net_pay
		FROM payslips
		WHERE payroll_period_id = $1
		ORDER BY employee_snapshot->>'employee_no'
	`, periodID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []BankExportRow
	for rows.Next() {
		var row BankExportRow
		if err := rows.Scan(
			&row.EmployeeNo, &row.FullName, &row.BankName,
			&row.BankAccountNumber, &row.BankAccountHolder, &row.NetPay,
		); err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, nil
}
