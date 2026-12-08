package domain

import (
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type OvertimeCalcMethod string

const (
	OvertimeKepmenaker173 OvertimeCalcMethod = "KEPMENAKER_173"
	OvertimeCustomDivisor OvertimeCalcMethod = "CUSTOM_DIVISOR"
	OvertimeFixedHourly   OvertimeCalcMethod = "FIXED_HOURLY"
)

type OvertimeRoundingMode string

const (
	RoundingExactMinute OvertimeRoundingMode = "EXACT_MINUTE"
	RoundingFloor15Min  OvertimeRoundingMode = "FLOOR_15_MIN"
	RoundingFloor30Min  OvertimeRoundingMode = "FLOOR_30_MIN"
	RoundingRound30Min  OvertimeRoundingMode = "ROUND_30_MIN"
)

type OvertimeDayType string

const (
	DayTypeWorkday OvertimeDayType = "WORKDAY"
	DayTypeOffday  OvertimeDayType = "OFFDAY"
	DayTypeHoliday OvertimeDayType = "HOLIDAY"
)

type LateCalcMode string

const (
	LatePerMinuteFixed      LateCalcMode = "PER_MINUTE_FIXED"
	LatePerBlockFixed       LateCalcMode = "PER_BLOCK_FIXED"
	LateTierFlat            LateCalcMode = "TIER_FLAT"
	LateSalaryDivisorMinute LateCalcMode = "SALARY_DIVISOR_MINUTE"
	LateForfeitAllowance    LateCalcMode = "FORFEIT_ALLOWANCE"
)

type PPh21Scheme string

const (
	PPh21EmployeeBorne PPh21Scheme = "EMPLOYEE_BORNE"
	PPh21GrossUp       PPh21Scheme = "GROSS_UP"
)

// PayrollPolicy stores flexible factory payroll settings editable from the admin menu.
type PayrollPolicy struct {
	ID                      uuid.UUID
	Code                    string
	Name                    string
	OvertimeCalcMethod      OvertimeCalcMethod
	OvertimeSalaryBasis     string // BASE_ONLY | BASE_PLUS_FIXED
	OvertimeCustomDivisor   decimal.Decimal
	FixedOvertimeHourlyRate decimal.Decimal
	OvertimeRoundingMode    OvertimeRoundingMode
	OvertimeMinMinutes      int
	AbsentDeductionMethod   string
	AbsentDeductionDivisor  int
	AbsentFixedAmount       decimal.Decimal
	BPJSKesEnabled          bool
	BPJSKesEmpRate          decimal.Decimal
	BPJSKesCompRate         decimal.Decimal
	BPJSKesSalaryCap        decimal.Decimal
	BPJSTKEnabled           bool
	BPJSJHTEmpRate          decimal.Decimal
	BPJSJHTCompRate         decimal.Decimal
	BPJSJPEmpRate           decimal.Decimal
	BPJSJPCompRate          decimal.Decimal
	BPJSJPSalaryCap         decimal.Decimal
	BPJSJKKCompRate         decimal.Decimal
	BPJSJKMCompRate         decimal.Decimal
	PPh21Enabled            bool
	PPh21Scheme             PPh21Scheme
	PPh21UseTER             bool
}

// OvertimeRuleTier defines multiplier per hour bracket for a given day type.
type OvertimeRuleTier struct {
	DayType    OvertimeDayType
	FromHour   decimal.Decimal
	ToHour     *decimal.Decimal // nil means unbounded
	Multiplier decimal.Decimal
}

// LatePenaltyRule defines configurable late or early-leave deduction rules.
type LatePenaltyRule struct {
	RuleTarget           string // LATE | EARLY_LEAVE
	CalcMode             LateCalcMode
	MinMinutes           int
	MaxMinutes           *int
	BlockMinutes         int
	PenaltyAmount        decimal.Decimal
	ForfeitComponentCode string
	IsActive             bool
}

// TERRate represents a single bracket in PP 58/2023 PPh 21 effective tax table.
type TERRate struct {
	Category      string // A | B | C
	MinGross      decimal.Decimal
	MaxGross      *decimal.Decimal // nil for top bracket
	EffectiveRate decimal.Decimal
}

// PPh21Result holds computed PPh 21 tax and optional Gross-Up tax allowance.
type PPh21Result struct {
	Scheme           PPh21Scheme
	TERCategory      string
	TaxableGross     decimal.Decimal
	TaxAllowance     decimal.Decimal
	PPh21Amount      decimal.Decimal
	EffectiveRate    decimal.Decimal
}
