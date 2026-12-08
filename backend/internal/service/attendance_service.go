package service

import (
	"math"
	"time"

	"github.com/factory-payroll/backend/internal/domain"
)

const earthRadiusMeters = 6371000.0

// ClockEventInput captures Android GPS, mock detection, and device metadata.
type ClockEventInput struct {
	Latitude          float64
	Longitude         float64
	GPSAccuracyMeters float64
	IsMockLocation    bool
	DeviceID          string
	BoundDeviceID     string
}

// EvaluateAttendance checks GPS radius, accuracy, mock location, and device binding.
// Any anomaly produces verification status FLAGGED (never silently dropped).
func EvaluateAttendance(loc domain.FactoryLocation, in ClockEventInput) domain.AttendanceEvaluation {
	dist := HaversineMeters(loc.Latitude, loc.Longitude, in.Latitude, in.Longitude)
	within := dist <= loc.AllowedRadiusMeters

	var flags []domain.FlagReason
	if !within {
		flags = append(flags, domain.FlagOutOfGeofence)
	}
	if in.IsMockLocation {
		flags = append(flags, domain.FlagMockLocation)
	}
	if loc.MaxGPSAccuracyMeters > 0 && in.GPSAccuracyMeters > loc.MaxGPSAccuracyMeters {
		flags = append(flags, domain.FlagLowGPSAccuracy)
	}
	if in.BoundDeviceID != "" && in.DeviceID != in.BoundDeviceID {
		flags = append(flags, domain.FlagDeviceMismatch)
	}

	status := domain.VerificationValid
	if len(flags) > 0 {
		status = domain.VerificationFlagged
	}

	return domain.AttendanceEvaluation{
		DistanceMeters:     math.Round(dist*100) / 100,
		IsWithinGeofence:   within,
		VerificationStatus: status,
		FlagReasons:        flags,
	}
}

// HaversineMeters returns great-circle distance in meters between two WGS84 coordinates.
func HaversineMeters(lat1, lon1, lat2, lon2 float64) float64 {
	toRad := func(deg float64) float64 { return deg * math.Pi / 180.0 }
	dLat := toRad(lat2 - lat1)
	dLon := toRad(lon2 - lon1)
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(toRad(lat1))*math.Cos(toRad(lat2))*math.Sin(dLon/2)*math.Sin(dLon/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return earthRadiusMeters * c
}

// ShiftWindow delegates to domain.ShiftWindow.
func ShiftWindow(workDate time.Time, shift domain.Shift, loc *time.Location) (startAt, endAt time.Time) {
	return domain.ShiftWindow(workDate, shift, loc)
}

// CalculateLateMinutes delegates to domain.CalculateLateMinutes.
func CalculateLateMinutes(clockInAt, shiftStartAt time.Time, toleranceMinutes int) int {
	return domain.CalculateLateMinutes(clockInAt, shiftStartAt, toleranceMinutes)
}
