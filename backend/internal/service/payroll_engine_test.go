package service

import (
	"testing"

	"github.com/factory-payroll/backend/internal/domain"
	"github.com/shopspring/decimal"
)

func d(v string) decimal.Decimal {
	x, _ := decimal.NewFromString(v)
	return x
}

func ptrDec(v string) *decimal.Decimal {
	x := d(v)
	return &x
}

func TestCalculateOvertimePayKepmenaker(t *testing.T) {
	policy := domain.PayrollPolicy{
		OvertimeCalcMethod:   domain.OvertimeKepmenaker173,
		OvertimeRoundingMode: domain.RoundingFloor30Min,
		OvertimeMinMinutes:   30,
	}
	tiers := []domain.OvertimeRuleTier{
		{DayType: domain.DayTypeWorkday, FromHour: d("0"), ToHour: ptrDec("1"), Multiplier: d("1.5")},
		{DayType: domain.DayTypeWorkday, FromHour: d("1"), ToHour: nil, Multiplier: d("2.0")},
	}

	// Base 3,460,000 / 173 = 20,000/jam. Lembur 2 jam hari kerja = (1*1.5 + 1*2.0) * 20,000 = 70,000
	got, err := CalculateOvertimePay(policy, tiers, domain.DayTypeWorkday, d("3460000"), 120)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if !got.Equal(d("70000.00")) {
		t.Fatalf("expected 70000.00, got %s", got.String())
	}
}

func TestCalculatePPh21TERBothSchemes(t *testing.T) {
	rates := []domain.TERRate{
		{Category: "A", MinGross: d("0"), MaxGross: ptrDec("5400000"), EffectiveRate: d("0")},
		{Category: "A", MinGross: d("5400001"), MaxGross: ptrDec("5650000"), EffectiveRate: d("0.0025")},
		{Category: "A", MinGross: d("7500001"), MaxGross: ptrDec("8550000"), EffectiveRate: d("0.0150")},
	}

	emp := CalculatePPh21TER(domain.PPh21EmployeeBorne, "TK/0", d("8000000"), rates)
	if !emp.PPh21Amount.Equal(d("120000")) || !emp.TaxAllowance.Equal(decimal.Zero) {
		t.Fatalf("unexpected EMPLOYEE_BORNE result: %+v", emp)
	}

	grossUp := CalculatePPh21TER(domain.PPh21GrossUp, "TK/0", d("8000000"), rates)
	if grossUp.TaxAllowance.LessThanOrEqual(decimal.Zero) || !grossUp.TaxAllowance.Equal(grossUp.PPh21Amount) {
		t.Fatalf("unexpected GROSS_UP result: %+v", grossUp)
	}
}
