package service

import (
	"testing"
	"time"

	"github.com/factory-payroll/backend/internal/domain"
	"github.com/factory-payroll/backend/internal/repository"
	"github.com/google/uuid"
)

func TestCalculateSingleEmployeeFullFlow(t *testing.T) {
	runner := &PayrollRunner{}
	bundle := &repository.PayrollPeriodBundle{
		Policy: domain.PayrollPolicy{
			OvertimeCalcMethod:     domain.OvertimeKepmenaker173,
			OvertimeSalaryBasis:    "BASE_ONLY",
			OvertimeRoundingMode:   domain.RoundingFloor30Min,
			OvertimeMinMinutes:     30,
			AbsentDeductionMethod:  "DIVISOR_FIXED",
			AbsentDeductionDivisor: 21,
			BPJSKesEnabled:         true,
			BPJSKesEmpRate:         d("0.01"),
			BPJSKesCompRate:        d("0.04"),
			BPJSKesSalaryCap:       d("12000000"),
			BPJSTKEnabled:          true,
			BPJSJHTEmpRate:         d("0.02"),
			BPJSJHTCompRate:        d("0.037"),
			BPJSJPEmpRate:          d("0.01"),
			BPJSJPCompRate:         d("0.02"),
			BPJSJPSalaryCap:        d("10547400"),
			BPJSJKKCompRate:        d("0.0089"),
			BPJSJKMCompRate:        d("0.003"),
			PPh21Enabled:           true,
			PPh21Scheme:            domain.PPh21EmployeeBorne,
		},
		OvertimeTiers: []domain.OvertimeRuleTier{
			{DayType: domain.DayTypeWorkday, FromHour: d("0"), ToHour: ptrDec("1"), Multiplier: d("1.5")},
			{DayType: domain.DayTypeWorkday, FromHour: d("1"), ToHour: nil, Multiplier: d("2.0")},
		},
		LateRules: []domain.LatePenaltyRule{
			{RuleTarget: "LATE", CalcMode: domain.LatePerMinuteFixed, MinMinutes: 1, PenaltyAmount: d("1000"), IsActive: true},
		},
		TERRates: []domain.TERRate{
			{Category: "A", MinGross: d("0"), MaxGross: ptrDec("5400000"), EffectiveRate: d("0")},
			{Category: "A", MinGross: d("5400001"), MaxGross: ptrDec("5650000"), EffectiveRate: d("0.0025")},
			{Category: "A", MinGross: d("5650001"), MaxGross: ptrDec("5950000"), EffectiveRate: d("0.0050")},
		},
	}

	emp := repository.EmployeePayrollInput{
		EmployeeID:    uuid.New(),
		EmployeeNo:    "EMP-001",
		FullName:      "Budi Operator",
		PTKPStatus:    "TK/0",
		BPJSKesActive: true,
		BPJSTKActive:  true,
		BaseSalary:    d("5190000"), // /173 = 30,000/jam
		SalaryItems: []repository.EmployeeSalaryItemRow{
			{
				ComponentID:   uuid.New(),
				ComponentCode: "MEAL_ALLOWANCE",
				ComponentName: "Uang Makan",
				Category:      "EARNING",
				CalcType:      "DAILY_ATTENDANCE",
				IsTaxable:     true,
				Amount:        d("25000"),
			},
		},
	}

	daily := []repository.DailyAttendanceRow{
		{WorkDate: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), Status: "PRESENT", ShiftAllowance: d("25000")},
		{WorkDate: time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC), Status: "LATE", LateMinutes: 10, HasFlaggedLogs: true},
	}
	ots := []repository.ApprovedOvertimeRow{
		{DayType: domain.DayTypeWorkday, ApprovedMinutes: 120}, // 3.5 * 30,000 = 105,000
	}
	loans := []repository.ActiveLoanRow{
		{LoanID: uuid.New(), InstallmentAmount: d("200000"), RemainingBalance: d("600000"), NextInstallmentNo: 1},
	}

	slip, hasFlag, err := runner.calculateSingleEmployee(bundle, emp, daily, ots, loans)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if !hasFlag {
		t.Fatal("expected hasFlag = true")
	}
	if !slip.GrossEarnings.Equal(d("5370000.00")) {
		t.Fatalf("expected gross 5370000.00, got %s", slip.GrossEarnings.StringFixed(2))
	}
	if slip.NetPay.LessThanOrEqual(d("0")) {
		t.Fatalf("expected positive net pay, got %s", slip.NetPay.StringFixed(2))
	}
}
