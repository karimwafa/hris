package service

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"

	"github.com/factory-payroll/backend/internal/domain"
	"github.com/factory-payroll/backend/internal/repository"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type PayrollRunner struct {
	repo *repository.PayrollRepository
}

func NewPayrollRunner(repo *repository.PayrollRepository) *PayrollRunner {
	return &PayrollRunner{repo: repo}
}

type CalculationSummary struct {
	PeriodID             uuid.UUID `json:"period_id"`
	EmployeeCount        int       `json:"employee_count"`
	FlaggedWarningCount  int       `json:"flagged_warning_count"`
	TotalNetPay          string    `json:"total_net_pay"`
}

// CalculatePeriod computes payslips for all active employees in the period's pay group.
func (r *PayrollRunner) CalculatePeriod(ctx context.Context, periodID uuid.UUID) (*CalculationSummary, error) {
	bundle, err := r.repo.LoadPeriodBundle(ctx, periodID)
	if err != nil {
		return nil, err
	}
	if bundle.Status == "APPROVED" || bundle.Status == "PAID" || bundle.Status == "CLOSED" {
		return nil, repository.ErrPayrollLocked
	}

	employees, err := r.repo.ListEmployeesForPayroll(ctx, bundle.PayGroupID, bundle.PeriodEndDate)
	if err != nil {
		return nil, err
	}

	var slips []repository.GeneratedPayslip
	flaggedWarnings := 0
	totalNet := decimal.Zero

	for _, emp := range employees {
		daily, ots, loans, err := r.repo.LoadEmployeePeriodInputs(ctx, emp.EmployeeID, bundle.AttendanceStartDate, bundle.AttendanceEndDate)
		if err != nil {
			return nil, fmt.Errorf("load inputs for %s: %w", emp.EmployeeNo, err)
		}

		slip, hasFlag, err := r.calculateSingleEmployee(bundle, emp, daily, ots, loans)
		if err != nil {
			return nil, fmt.Errorf("calculate %s: %w", emp.EmployeeNo, err)
		}
		if hasFlag {
			flaggedWarnings++
		}
		totalNet = totalNet.Add(slip.NetPay)
		slips = append(slips, slip)
	}

	policySnap, _ := json.Marshal(bundle.Policy)
	if err := r.repo.SaveCalculatedPayslips(ctx, periodID, policySnap, slips); err != nil {
		return nil, err
	}

	return &CalculationSummary{
		PeriodID:            periodID,
		EmployeeCount:       len(slips),
		FlaggedWarningCount: flaggedWarnings,
		TotalNetPay:         totalNet.StringFixed(2),
	}, nil
}

func (r *PayrollRunner) calculateSingleEmployee(
	bundle *repository.PayrollPeriodBundle,
	emp repository.EmployeePayrollInput,
	daily []repository.DailyAttendanceRow,
	ots []repository.ApprovedOvertimeRow,
	loans []repository.ActiveLoanRow,
) (repository.GeneratedPayslip, bool, error) {
	var items []repository.GeneratedPayslipItem
	gross := decimal.Zero
	deductions := decimal.Zero
	taxableGross := decimal.Zero
	bpjsBase := emp.BaseSalary
	overtimeBasis := emp.BaseSalary

	// 1. Base Salary
	gross = gross.Add(emp.BaseSalary)
	taxableGross = taxableGross.Add(emp.BaseSalary)
	items = append(items, repository.GeneratedPayslipItem{
		ComponentCode: "BASIC_SALARY",
		ComponentName: "Gaji Pokok",
		Category:      "EARNING",
		Quantity:      decimal.NewFromInt(1),
		Rate:          emp.BaseSalary,
		Amount:        emp.BaseSalary,
	})

	// 2. Attendance counters + Late / Early leave evaluation
	presentDays := 0
	lateCount := 0
	lateMinutes := 0
	absentDays := 0
	hasFlag := false
	shiftAllowTotal := decimal.Zero
	totalLatePenalty := decimal.Zero
	forfeitedByCode := make(map[string]int)

	hourlyBase := emp.BaseSalary.Div(decimal.NewFromInt(173))

	for _, d := range daily {
		if d.HasFlaggedLogs {
			hasFlag = true
		}
		switch d.Status {
		case "PRESENT", "LATE":
			presentDays++
			shiftAllowTotal = shiftAllowTotal.Add(d.ShiftAllowance)
			if d.LateMinutes > 0 {
				lateCount++
				lateMinutes += d.LateMinutes
				res := EvaluateDailyLatePenalty(bundle.LateRules, "LATE", d.LateMinutes, hourlyBase)
				totalLatePenalty = totalLatePenalty.Add(res.DeductionAmount)
				for code := range res.ForfeitComponents {
					forfeitedByCode[code]++
				}
			}
			if d.EarlyLeaveMinutes > 0 {
				res := EvaluateDailyLatePenalty(bundle.LateRules, "EARLY_LEAVE", d.EarlyLeaveMinutes, hourlyBase)
				totalLatePenalty = totalLatePenalty.Add(res.DeductionAmount)
			}
		case "ABSENT":
			absentDays++
		}
	}

	// 3. Fixed & Daily-Attendance Master Salary Items
	for _, si := range emp.SalaryItems {
		if si.ComponentCode == "BASIC_SALARY" {
			continue
		}
		amt := si.Amount
		qty := decimal.NewFromInt(1)
		if si.CalcType == "DAILY_ATTENDANCE" {
			eligibleDays := presentDays - forfeitedByCode[si.ComponentCode]
			if eligibleDays < 0 {
				eligibleDays = 0
			}
			qty = decimal.NewFromInt(int64(eligibleDays))
			amt = si.Amount.Mul(qty).Round(2)
		}
		if amt.LessThanOrEqual(decimal.Zero) {
			continue
		}
		if si.IsBPJSBase {
			bpjsBase = bpjsBase.Add(amt)
		}
		if bundle.Policy.OvertimeSalaryBasis == "BASE_PLUS_FIXED" && si.CalcType == "FIXED" {
			overtimeBasis = overtimeBasis.Add(amt)
		}
		if si.Category == "EARNING" {
			gross = gross.Add(amt)
			if si.IsTaxable {
				taxableGross = taxableGross.Add(amt)
			}
		} else if si.Category == "DEDUCTION" {
			deductions = deductions.Add(amt)
		}
		idCopy := si.ComponentID
		items = append(items, repository.GeneratedPayslipItem{
			ComponentID:   &idCopy,
			ComponentCode: si.ComponentCode,
			ComponentName: si.ComponentName,
			Category:      si.Category,
			Quantity:      qty,
			Rate:          si.Amount,
			Amount:        amt,
		})
	}

	// 4. Shift Allowance
	if shiftAllowTotal.GreaterThan(decimal.Zero) {
		gross = gross.Add(shiftAllowTotal)
		taxableGross = taxableGross.Add(shiftAllowTotal)
		items = append(items, repository.GeneratedPayslipItem{
			ComponentCode: "SHIFT_ALLOWANCE",
			ComponentName: "Tunjangan Shift",
			Category:      "EARNING",
			Quantity:      decimal.NewFromInt(int64(presentDays)),
			Rate:          decimal.Zero,
			Amount:        shiftAllowTotal,
		})
	}

	// 5. Approved Overtime
	otTotal := decimal.Zero
	otMinutes := 0
	for _, ot := range ots {
		otMinutes += ot.ApprovedMinutes
		pay, err := CalculateOvertimePay(bundle.Policy, bundle.OvertimeTiers, ot.DayType, overtimeBasis, ot.ApprovedMinutes)
		if err != nil {
			return repository.GeneratedPayslip{}, hasFlag, err
		}
		otTotal = otTotal.Add(pay)
	}
	if otTotal.GreaterThan(decimal.Zero) {
		gross = gross.Add(otTotal)
		taxableGross = taxableGross.Add(otTotal)
		items = append(items, repository.GeneratedPayslipItem{
			ComponentCode: "OVERTIME_PAY",
			ComponentName: "Upah Lembur",
			Category:      "EARNING",
			Quantity:      decimal.NewFromInt(int64(otMinutes)).Div(decimal.NewFromInt(60)).Round(2),
			Rate:          decimal.Zero,
			Amount:        otTotal,
		})
	}

	// 6. Late Penalty & Absent Deduction
	if totalLatePenalty.GreaterThan(decimal.Zero) {
		deductions = deductions.Add(totalLatePenalty)
		items = append(items, repository.GeneratedPayslipItem{
			ComponentCode: "LATE_PENALTY",
			ComponentName: "Potongan Keterlambatan",
			Category:      "DEDUCTION",
			Quantity:      decimal.NewFromInt(int64(lateMinutes)),
			Rate:          decimal.Zero,
			Amount:        totalLatePenalty,
		})
	}
	if absentDays > 0 && bundle.Policy.AbsentDeductionMethod != "NONE" {
		var perDay decimal.Decimal
		switch bundle.Policy.AbsentDeductionMethod {
		case "FIXED_AMOUNT":
			perDay = bundle.Policy.AbsentFixedAmount
		default:
			div := bundle.Policy.AbsentDeductionDivisor
			if div <= 0 {
				div = 21
			}
			perDay = emp.BaseSalary.Div(decimal.NewFromInt(int64(div)))
		}
		absentDed := perDay.Mul(decimal.NewFromInt(int64(absentDays))).Round(2)
		if absentDed.GreaterThan(decimal.Zero) {
			deductions = deductions.Add(absentDed)
			items = append(items, repository.GeneratedPayslipItem{
				ComponentCode: "ABSENT_DEDUCTION",
				ComponentName: "Potongan Alfa",
				Category:      "DEDUCTION",
				Quantity:      decimal.NewFromInt(int64(absentDays)),
				Rate:          perDay.Round(2),
				Amount:        absentDed,
			})
		}
	}

	// 7. BPJS Kesehatan & TK (mengikuti rate & cap fleksibel dari payroll_policies)
	bpjsEmpTotal := decimal.Zero
	bpjsCompTotal := decimal.Zero
	if bundle.Policy.BPJSKesEnabled && emp.BPJSKesActive {
		capKes := bundle.Policy.BPJSKesSalaryCap
		baseKes := bpjsBase
		if capKes.GreaterThan(decimal.Zero) && baseKes.GreaterThan(capKes) {
			baseKes = capKes
		}
		empKes := baseKes.Mul(bundle.Policy.BPJSKesEmpRate).Round(0)
		compKes := baseKes.Mul(bundle.Policy.BPJSKesCompRate).Round(0)
		bpjsEmpTotal = bpjsEmpTotal.Add(empKes)
		bpjsCompTotal = bpjsCompTotal.Add(compKes)
		deductions = deductions.Add(empKes)
		taxableGross = taxableGross.Add(compKes)
		items = append(items,
			repository.GeneratedPayslipItem{ComponentCode: "BPJS_KES_EMP", ComponentName: "BPJS Kesehatan (Karyawan)", Category: "DEDUCTION", Quantity: decimal.NewFromInt(1), Rate: empKes, Amount: empKes},
			repository.GeneratedPayslipItem{ComponentCode: "BPJS_KES_COMP", ComponentName: "BPJS Kesehatan (Perusahaan)", Category: "EMPLOYER_CONTRIBUTION", Quantity: decimal.NewFromInt(1), Rate: compKes, Amount: compKes},
		)
	}
	if bundle.Policy.BPJSTKEnabled && emp.BPJSTKActive {
		empJHT := bpjsBase.Mul(bundle.Policy.BPJSJHTEmpRate).Round(0)
		compJHT := bpjsBase.Mul(bundle.Policy.BPJSJHTCompRate).Round(0)
		capJP := bundle.Policy.BPJSJPSalaryCap
		baseJP := bpjsBase
		if capJP.GreaterThan(decimal.Zero) && baseJP.GreaterThan(capJP) {
			baseJP = capJP
		}
		empJP := baseJP.Mul(bundle.Policy.BPJSJPEmpRate).Round(0)
		compJP := baseJP.Mul(bundle.Policy.BPJSJPCompRate).Round(0)
		compJKK := bpjsBase.Mul(bundle.Policy.BPJSJKKCompRate).Round(0)
		compJKM := bpjsBase.Mul(bundle.Policy.BPJSJKMCompRate).Round(0)

		bpjsEmpTotal = bpjsEmpTotal.Add(empJHT).Add(empJP)
		bpjsCompTotal = bpjsCompTotal.Add(compJHT).Add(compJP).Add(compJKK).Add(compJKM)
		deductions = deductions.Add(empJHT).Add(empJP)
		taxableGross = taxableGross.Add(compJKK).Add(compJKM)
		items = append(items,
			repository.GeneratedPayslipItem{ComponentCode: "BPJS_JHT_EMP", ComponentName: "BPJS JHT (Karyawan)", Category: "DEDUCTION", Quantity: decimal.NewFromInt(1), Rate: empJHT, Amount: empJHT},
			repository.GeneratedPayslipItem{ComponentCode: "BPJS_JP_EMP", ComponentName: "BPJS JP (Karyawan)", Category: "DEDUCTION", Quantity: decimal.NewFromInt(1), Rate: empJP, Amount: empJP},
			repository.GeneratedPayslipItem{ComponentCode: "BPJS_JHT_COMP", ComponentName: "BPJS JHT (Perusahaan)", Category: "EMPLOYER_CONTRIBUTION", Quantity: decimal.NewFromInt(1), Rate: compJHT, Amount: compJHT},
			repository.GeneratedPayslipItem{ComponentCode: "BPJS_JP_COMP", ComponentName: "BPJS JP (Perusahaan)", Category: "EMPLOYER_CONTRIBUTION", Quantity: decimal.NewFromInt(1), Rate: compJP, Amount: compJP},
			repository.GeneratedPayslipItem{ComponentCode: "BPJS_JKK_COMP", ComponentName: "BPJS JKK (Perusahaan)", Category: "EMPLOYER_CONTRIBUTION", Quantity: decimal.NewFromInt(1), Rate: compJKK, Amount: compJKK},
			repository.GeneratedPayslipItem{ComponentCode: "BPJS_JKM_COMP", ComponentName: "BPJS JKM (Perusahaan)", Category: "EMPLOYER_CONTRIBUTION", Quantity: decimal.NewFromInt(1), Rate: compJKM, Amount: compJKM},
		)
	}

	// 8. PPh 21 (2 Options: EMPLOYEE_BORNE or GROSS_UP)
	scheme := bundle.Policy.PPh21Scheme
	if emp.PPh21Override != "" {
		scheme = domain.PPh21Scheme(emp.PPh21Override)
	}
	pphRes := domain.PPh21Result{Scheme: scheme}
	if bundle.Policy.PPh21Enabled {
		pphRes = CalculatePPh21TER(scheme, emp.PTKPStatus, taxableGross, bundle.TERRates)
		if pphRes.TaxAllowance.GreaterThan(decimal.Zero) {
			gross = gross.Add(pphRes.TaxAllowance)
			items = append(items, repository.GeneratedPayslipItem{
				ComponentCode: "PPH21_ALLOWANCE",
				ComponentName: "Tunjangan Pajak PPh 21 (Gross-Up)",
				Category:      "EARNING",
				Quantity:      decimal.NewFromInt(1),
				Rate:          pphRes.TaxAllowance,
				Amount:        pphRes.TaxAllowance,
			})
		}
		if pphRes.PPh21Amount.GreaterThan(decimal.Zero) {
			deductions = deductions.Add(pphRes.PPh21Amount)
			items = append(items, repository.GeneratedPayslipItem{
				ComponentCode: "PPH21_DEDUCTION",
				ComponentName: "Potongan PPh 21",
				Category:      "DEDUCTION",
				Quantity:      decimal.NewFromInt(1),
				Rate:          pphRes.PPh21Amount,
				Amount:        pphRes.PPh21Amount,
			})
		}
	}

	// 9. Active Loan Installments
	for _, l := range loans {
		amt := l.InstallmentAmount
		if l.RemainingBalance.LessThan(amt) {
			amt = l.RemainingBalance
		}
		if amt.GreaterThan(decimal.Zero) {
			deductions = deductions.Add(amt)
			items = append(items, repository.GeneratedPayslipItem{
				ComponentCode: "LOAN_INSTALLMENT",
				ComponentName: fmt.Sprintf("Cicilan Kasbon #%d", l.NextInstallmentNo),
				Category:      "DEDUCTION",
				Quantity:      decimal.NewFromInt(1),
				Rate:          amt,
				Amount:        amt,
			})
		}
	}

	netPay := gross.Sub(deductions).Round(2)

	empSnap, _ := json.Marshal(map[string]any{
		"employee_no":         emp.EmployeeNo,
		"full_name":           emp.FullName,
		"department":          emp.DepartmentName,
		"position":            emp.PositionName,
		"ptkp_status":         emp.PTKPStatus,
		"bank_name":           emp.BankName,
		"bank_account_number": emp.BankAccountNumber,
		"bank_account_holder": emp.BankAccountHolder,
	})
	attSnap, _ := json.Marshal(map[string]any{
		"present_days":     presentDays,
		"late_count":       lateCount,
		"late_minutes":     lateMinutes,
		"absent_days":      absentDays,
		"overtime_minutes": otMinutes,
		"has_flagged_logs": hasFlag,
	})

	return repository.GeneratedPayslip{
		EmployeeID:           emp.EmployeeID,
		EmployeeSnapshot:     empSnap,
		AttendanceSnapshot:   attSnap,
		GrossEarnings:        gross.Round(2),
		TotalDeductions:      deductions.Round(2),
		BPJSEmployeeTotal:    bpjsEmpTotal,
		BPJSCompanyTotal:     bpjsCompTotal,
		PPh21SchemeUsed:      scheme,
		PPh21AllowanceAmount: pphRes.TaxAllowance,
		PPh21Amount:          pphRes.PPh21Amount,
		NetPay:               netPay,
		Items:                items,
	}, hasFlag, nil
}

// ExportBankCSV writes a payroll transfer CSV directly to an io.Writer.
func (r *PayrollRunner) ExportBankCSV(ctx context.Context, periodID uuid.UUID, w io.Writer) error {
	rows, err := r.repo.ListBankExportRows(ctx, periodID)
	if err != nil {
		return err
	}
	cw := csv.NewWriter(w)
	if err := cw.Write([]string{"employee_no", "full_name", "bank_name", "bank_account_number", "bank_account_holder", "net_pay"}); err != nil {
		return err
	}
	for _, row := range rows {
		if err := cw.Write([]string{
			row.EmployeeNo,
			row.FullName,
			row.BankName,
			row.BankAccountNumber,
			row.BankAccountHolder,
			row.NetPay.StringFixed(0),
		}); err != nil {
			return err
		}
	}
	cw.Flush()
	return cw.Error()
}
