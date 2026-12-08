package service

import (
	"testing"
	"time"

	"github.com/factory-payroll/backend/internal/domain"
	"github.com/google/uuid"
)

func TestEvaluateAttendanceFlagged(t *testing.T) {
	loc := domain.FactoryLocation{
		ID:                   uuid.New(),
		Code:                 "PABRIK-UTAMA",
		Latitude:             -6.2849000,
		Longitude:            107.1452000,
		AllowedRadiusMeters:  100,
		MaxGPSAccuracyMeters: 50,
	}

	valid := EvaluateAttendance(loc, ClockEventInput{
		Latitude:          -6.2849100,
		Longitude:         107.1452100,
		GPSAccuracyMeters: 12,
		IsMockLocation:    false,
		DeviceID:          "dev-1",
		BoundDeviceID:     "dev-1",
	})
	if valid.VerificationStatus != domain.VerificationValid {
		t.Fatalf("expected VALID, got %s (flags: %v)", valid.VerificationStatus, valid.FlagReasons)
	}

	flagged := EvaluateAttendance(loc, ClockEventInput{
		Latitude:          -6.2870000,
		Longitude:         107.1452000,
		GPSAccuracyMeters: 80,
		IsMockLocation:    true,
		DeviceID:          "dev-2",
		BoundDeviceID:     "dev-1",
	})
	if flagged.VerificationStatus != domain.VerificationFlagged {
		t.Fatalf("expected FLAGGED, got %s", flagged.VerificationStatus)
	}
	if len(flagged.FlagReasons) != 4 {
		t.Fatalf("expected 4 flag reasons, got %v", flagged.FlagReasons)
	}
}

func TestShiftWindowOvernight(t *testing.T) {
	wib := time.FixedZone("WIB", 7*3600)
	workDate := time.Date(2026, 12, 7, 0, 0, 0, 0, wib)
	shift3 := domain.Shift{
		Code:        "S3",
		StartHour:   22,
		StartMinute: 0,
		EndHour:     6,
		EndMinute:   0,
		IsOvernight: true,
	}
	startAt, endAt := ShiftWindow(workDate, shift3, wib)
	if endAt.Sub(startAt) != 8*time.Hour {
		t.Fatalf("expected 8h shift window, got %s", endAt.Sub(startAt))
	}
	if endAt.Day() != 8 {
		t.Fatalf("expected end day 8, got %d", endAt.Day())
	}
}
