package domain

import (
	"time"

	"github.com/google/uuid"
)

type VerificationStatus string

const (
	VerificationValid    VerificationStatus = "VALID"
	VerificationFlagged  VerificationStatus = "FLAGGED"
	VerificationRejected VerificationStatus = "REJECTED"
)

type FlagReason string

const (
	FlagOutOfGeofence  FlagReason = "OUT_OF_GEOFENCE"
	FlagMockLocation   FlagReason = "MOCK_LOCATION"
	FlagLowGPSAccuracy FlagReason = "LOW_GPS_ACCURACY"
	FlagDeviceMismatch FlagReason = "DEVICE_MISMATCH"
)

type LogType string

const (
	LogClockIn  LogType = "CLOCK_IN"
	LogClockOut LogType = "CLOCK_OUT"
)

// FactoryLocation defines the single factory coordinates and GPS validation thresholds.
type FactoryLocation struct {
	ID                   uuid.UUID
	Code                 string
	Name                 string
	Latitude             float64
	Longitude            float64
	AllowedRadiusMeters  float64
	MaxGPSAccuracyMeters float64
	Timezone             string
}

// Shift represents a factory shift definition, including overnight shifts (e.g. 22:00-06:00).
type Shift struct {
	ID                   uuid.UUID
	Code                 string
	Name                 string
	StartHour            int
	StartMinute          int
	EndHour              int
	EndMinute            int
	IsOvernight          bool
	BreakMinutes         int
	LateToleranceMinutes int
	EarlyInWindowMinutes int
	LateOutWindowMinutes int
}

// AttendanceEvaluation holds the result of validating an Android clock-in/out event.
type AttendanceEvaluation struct {
	DistanceMeters     float64
	IsWithinGeofence   bool
	VerificationStatus VerificationStatus
	FlagReasons        []FlagReason
}

// ShiftWindow returns the exact start and end timestamps for a shift on workDate.
func ShiftWindow(workDate time.Time, shift Shift, loc *time.Location) (startAt, endAt time.Time) {
	y, m, d := workDate.In(loc).Date()
	startAt = time.Date(y, m, d, shift.StartHour, shift.StartMinute, 0, 0, loc)
	endDay := d
	if shift.IsOvernight || (shift.EndHour < shift.StartHour) || (shift.EndHour == shift.StartHour && shift.EndMinute <= shift.StartMinute) {
		endDay++
	}
	endAt = time.Date(y, m, endDay, shift.EndHour, shift.EndMinute, 0, 0, loc)
	return startAt, endAt
}

// CalculateLateMinutes returns late minutes after applying shift late tolerance.
func CalculateLateMinutes(clockInAt, shiftStartAt time.Time, toleranceMinutes int) int {
	diff := int(clockInAt.Sub(shiftStartAt).Minutes())
	if diff <= toleranceMinutes {
		return 0
	}
	return diff
}
