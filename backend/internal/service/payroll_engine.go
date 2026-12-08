package service

import (
	"fmt"
	"sort"

	"github.com/factory-payroll/backend/internal/domain"
	"github.com/shopspring/decimal"
)

// RoundOvertimeMinutes applies policy rounding rules to raw approved overtime minutes.
func RoundOvertimeMinutes(minutes int, minThreshold int, mode domain.OvertimeRoundingMode) int {
	if minutes <= 0 || minutes < minThreshold {
		return 0
	}
	switch mode {
	case domain.RoundingFloor15Min:
		return (minutes / 15) * 15
	case domain.RoundingFloor30Min:
		return (minutes / 30) * 30
	case domain.RoundingRound30Min:
		return ((minutes + 15) / 30) * 30
	case domain.RoundingExactMinute:
		return minutes
	default:
		return minutes
	}
}

// CalculateOvertimePay computes overtime earnings using flexible policy tiers.
func CalculateOvertimePay(
	policy domain.PayrollPolicy,
	tiers []domain.OvertimeRuleTier,
	dayType domain.OvertimeDayType,
	overtimeSalaryBase decimal.Decimal,
	approvedMinutes int,
) (decimal.Decimal, error) {
	roundedMin := RoundOvertimeMinutes(approvedMinutes, policy.OvertimeMinMinutes, policy.OvertimeRoundingMode)
	if roundedMin == 0 {
		return decimal.Zero, nil
	}

	var hourlyRate decimal.Decimal
	switch policy.OvertimeCalcMethod {
	case domain.OvertimeFixedHourly:
		hourlyRate = policy.FixedOvertimeHourlyRate
	case domain.OvertimeCustomDivisor:
		if policy.OvertimeCustomDivisor.LessThanOrEqual(decimal.Zero) {
			return decimal.Zero, fmt.Errorf("overtime_custom_divisor must be positive")
		}
		hourlyRate = overtimeSalaryBase.Div(policy.OvertimeCustomDivisor)
	case domain.OvertimeKepmenaker173:
		hourlyRate = overtimeSalaryBase.Div(decimal.NewFromInt(173))
	default:
		return decimal.Zero, fmt.Errorf("unsupported overtime_calc_method: %s", policy.OvertimeCalcMethod)
	}

	var relevant []domain.OvertimeRuleTier
	for _, t := range tiers {
		if t.DayType == dayType {
			relevant = append(relevant, t)
		}
	}
	sort.Slice(relevant, func(i, j int) bool {
		return relevant[i].FromHour.LessThan(relevant[j].FromHour)
	})

	hours := decimal.NewFromInt(int64(roundedMin)).Div(decimal.NewFromInt(60))
	if len(relevant) == 0 {
		return hourlyRate.Mul(hours).Round(2), nil
	}

	weightedHours := decimal.Zero
	for _, tier := range relevant {
		if hours.LessThanOrEqual(tier.FromHour) {
			continue
		}
		upper := hours
		if tier.ToHour != nil && tier.ToHour.LessThan(upper) {
			upper = *tier.ToHour
		}
		segment := upper.Sub(tier.FromHour)
		if segment.GreaterThan(decimal.Zero) {
			weightedHours = weightedHours.Add(segment.Mul(tier.Multiplier))
		}
	}

	return hourlyRate.Mul(weightedHours).Round(2), nil
}

// LatePenaltyOutput summarizes money deduction and forfeited daily allowance codes.
type LatePenaltyOutput struct {
	DeductionAmount    decimal.Decimal
	ForfeitComponents  map[string]bool
}

// EvaluateDailyLatePenalty evaluates flexible late/early-leave rules for one attendance day.
func EvaluateDailyLatePenalty(
	rules []domain.LatePenaltyRule,
	target string,
	minutes int,
	hourlySalaryRate decimal.Decimal,
) LatePenaltyOutput {
	out := LatePenaltyOutput{
		DeductionAmount:   decimal.Zero,
		ForfeitComponents: make(map[string]bool),
	}
	if minutes <= 0 {
		return out
	}

	for _, r := range rules {
		if !r.IsActive || r.RuleTarget != target {
			continue
		}
		if minutes < r.MinMinutes {
			continue
		}
		if r.MaxMinutes != nil && minutes > *r.MaxMinutes {
			continue
		}

		switch r.CalcMode {
		case domain.LatePerMinuteFixed:
			out.DeductionAmount = out.DeductionAmount.Add(r.PenaltyAmount.Mul(decimal.NewFromInt(int64(minutes))))
		case domain.LatePerBlockFixed:
			block := r.BlockMinutes
			if block <= 0 {
				block = 1
			}
			blocks := (minutes + block - 1) / block
			out.DeductionAmount = out.DeductionAmount.Add(r.PenaltyAmount.Mul(decimal.NewFromInt(int64(blocks))))
		case domain.LateTierFlat:
			out.DeductionAmount = out.DeductionAmount.Add(r.PenaltyAmount)
		case domain.LateSalaryDivisorMinute:
			perMin := hourlySalaryRate.Div(decimal.NewFromInt(60))
			out.DeductionAmount = out.DeductionAmount.Add(perMin.Mul(decimal.NewFromInt(int64(minutes))))
		case domain.LateForfeitAllowance:
			if r.ForfeitComponentCode != "" {
				out.ForfeitComponents[r.ForfeitComponentCode] = true
			}
		}
	}

	out.DeductionAmount = out.DeductionAmount.Round(2)
	return out
}

// TERCategoryFromPTKP maps Indonesian PTKP status to PP 58/2023 TER category (A/B/C).
func TERCategoryFromPTKP(ptkp string) string {
	switch ptkp {
	case "TK/0", "TK/1", "K/0":
		return "A"
	case "TK/2", "TK/3", "K/1", "K/2":
		return "B"
	case "K/3":
		return "C"
	default:
		return "A"
	}
}

// LookupTERRate finds the matching effective tax rate for a category and gross income.
func LookupTERRate(rates []domain.TERRate, category string, gross decimal.Decimal) decimal.Decimal {
	for _, r := range rates {
		if r.Category != category {
			continue
		}
		if gross.LessThan(r.MinGross) {
			continue
		}
		if r.MaxGross != nil && gross.GreaterThan(*r.MaxGross) {
			continue
		}
		return r.EffectiveRate
	}
	return decimal.Zero
}

// CalculatePPh21TER computes PPh 21 under either EMPLOYEE_BORNE or GROSS_UP scheme.
func CalculatePPh21TER(
	scheme domain.PPh21Scheme,
	ptkpStatus string,
	taxableGross decimal.Decimal,
	rates []domain.TERRate,
) domain.PPh21Result {
	cat := TERCategoryFromPTKP(ptkpStatus)
	if taxableGross.LessThanOrEqual(decimal.Zero) {
		return domain.PPh21Result{Scheme: scheme, TERCategory: cat}
	}

	if scheme != domain.PPh21GrossUp {
		rate := LookupTERRate(rates, cat, taxableGross)
		tax := taxableGross.Mul(rate).Round(0)
		return domain.PPh21Result{
			Scheme:        domain.PPh21EmployeeBorne,
			TERCategory:   cat,
			TaxableGross:  taxableGross,
			TaxAllowance:  decimal.Zero,
			PPh21Amount:   tax,
			EffectiveRate: rate,
		}
	}

	// Iterative convergence for Gross-Up: allowance == tax(taxableGross + allowance).
	allowance := decimal.Zero
	rate := decimal.Zero
	for i := 0; i < 20; i++ {
		totalGross := taxableGross.Add(allowance)
		rate = LookupTERRate(rates, cat, totalGross)
		nextTax := totalGross.Mul(rate).Round(0)
		if nextTax.Equal(allowance) {
			break
		}
		allowance = nextTax
	}

	return domain.PPh21Result{
		Scheme:        domain.PPh21GrossUp,
		TERCategory:   cat,
		TaxableGross:  taxableGross.Add(allowance),
		TaxAllowance:  allowance,
		PPh21Amount:   allowance,
		EffectiveRate: rate,
	}
}
