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
)

type AttendanceRepository struct {
	db *pgxpool.Pool
}

func NewAttendanceRepository(db *pgxpool.Pool) *AttendanceRepository {
	return &AttendanceRepository{db: db}
}

type ResolvedShiftSchedule struct {
	ScheduleID uuid.UUID
	WorkDate   time.Time
	Shift      domain.Shift
	Location   domain.FactoryLocation
}

type ClockRecordInput struct {
	EmployeeID        uuid.UUID
	LocationID        uuid.UUID
	ScheduleID        uuid.UUID
	WorkDate          time.Time
	Shift             domain.Shift
	LogType           domain.LogType
	CapturedAt        time.Time
	Latitude          float64
	Longitude         float64
	GPSAccuracyMeters float64
	IsMockLocation    bool
	SelfieURL         string
	DeviceID          string
	IsOfflineSynced   bool
	Evaluation        domain.AttendanceEvaluation
	Timezone          *time.Location
}

type AttendanceLogView struct {
	ID                 uuid.UUID           `json:"id"`
	EmployeeID         uuid.UUID           `json:"employee_id"`
	EmployeeNo         string              `json:"employee_no"`
	EmployeeName       string              `json:"employee_name"`
	WorkDate           string              `json:"work_date"`
	ShiftCode          string              `json:"shift_code"`
	LogType            domain.LogType      `json:"log_type"`
	CapturedAt         time.Time           `json:"captured_at"`
	Latitude           float64             `json:"latitude"`
	Longitude          float64             `json:"longitude"`
	DistanceMeters     float64             `json:"distance_meters"`
	IsWithinGeofence   bool                `json:"is_within_geofence"`
	IsMockLocation     bool                `json:"is_mock_location"`
	SelfieURL          string              `json:"selfie_url"`
	VerificationStatus string              `json:"verification_status"`
	FlagReasons        []domain.FlagReason `json:"flag_reasons"`
	ReviewNotes        string              `json:"review_notes,omitempty"`
}

// ResolveActiveSchedule matches capturedAt to either today's or yesterday's shift window (supporting overnight shifts).
func (r *AttendanceRepository) ResolveActiveSchedule(ctx context.Context, employeeID uuid.UUID, capturedAt time.Time, loc *time.Location) (*ResolvedShiftSchedule, error) {
	localNow := capturedAt.In(loc)
	today := time.Date(localNow.Year(), localNow.Month(), localNow.Day(), 0, 0, 0, 0, loc)
	yesterday := today.AddDate(0, 0, -1)

	const q = `
		SELECT ess.id, ess.work_date,
		       s.id, s.code, s.name,
		       EXTRACT(HOUR FROM s.start_time)::int, EXTRACT(MINUTE FROM s.start_time)::int,
		       EXTRACT(HOUR FROM s.end_time)::int, EXTRACT(MINUTE FROM s.end_time)::int,
		       s.is_overnight, s.break_minutes, s.late_tolerance_minutes,
		       s.early_in_window_minutes, s.late_out_window_minutes,
		       fl.id, fl.code, fl.name, fl.latitude, fl.longitude,
		       fl.allowed_radius_meters, fl.max_gps_accuracy_meters, fl.timezone
		FROM employee_shift_schedules ess
		JOIN employees e ON e.id = ess.employee_id
		JOIN factory_locations fl ON fl.id = e.default_location_id
		JOIN shifts s ON s.id = ess.shift_id
		WHERE ess.employee_id = $1
		  AND ess.is_day_off = FALSE
		  AND ess.work_date IN ($2, $3)
		ORDER BY ess.work_date DESC
	`
	rows, err := r.db.Query(ctx, q, employeeID, yesterday.Format("2006-01-02"), today.Format("2006-01-02"))
	if err != nil {
		return nil, fmt.Errorf("query active schedules: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var res ResolvedShiftSchedule
		var wd time.Time
		if err := rows.Scan(
			&res.ScheduleID, &wd,
			&res.Shift.ID, &res.Shift.Code, &res.Shift.Name,
			&res.Shift.StartHour, &res.Shift.StartMinute,
			&res.Shift.EndHour, &res.Shift.EndMinute,
			&res.Shift.IsOvernight, &res.Shift.BreakMinutes, &res.Shift.LateToleranceMinutes,
			&res.Shift.EarlyInWindowMinutes, &res.Shift.LateOutWindowMinutes,
			&res.Location.ID, &res.Location.Code, &res.Location.Name,
			&res.Location.Latitude, &res.Location.Longitude,
			&res.Location.AllowedRadiusMeters, &res.Location.MaxGPSAccuracyMeters, &res.Location.Timezone,
		); err != nil {
			return nil, err
		}
		res.WorkDate = time.Date(wd.Year(), wd.Month(), wd.Day(), 0, 0, 0, 0, loc)
		startAt, endAt := domain.ShiftWindow(res.WorkDate, res.Shift, loc)
		windowStart := startAt.Add(-time.Duration(res.Shift.EarlyInWindowMinutes) * time.Minute)
		windowEnd := endAt.Add(time.Duration(res.Shift.LateOutWindowMinutes) * time.Minute)
		if !localNow.Before(windowStart) && !localNow.After(windowEnd) {
			return &res, nil
		}
	}
	return nil, ErrNoActiveShift
}

// RecordClockEvent writes attendance_logs and updates daily_attendances atomically.
func (r *AttendanceRepository) RecordClockEvent(ctx context.Context, in ClockRecordInput) (uuid.UUID, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return uuid.Nil, err
	}
	defer tx.Rollback(ctx)

	workDateStr := in.WorkDate.Format("2006-01-02")

	var isLocked bool
	var existingInID, existingOutID *uuid.UUID
	var existingInAt *time.Time
	err = tx.QueryRow(ctx, `
		SELECT is_locked_for_payroll, clock_in_log_id, clock_out_log_id, clock_in_at
		FROM daily_attendances
		WHERE employee_id = $1 AND work_date = $2
		FOR UPDATE
	`, in.EmployeeID, workDateStr).Scan(&isLocked, &existingInID, &existingOutID, &existingInAt)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, err
	}
	if isLocked {
		return uuid.Nil, ErrPayrollLocked
	}
	if in.LogType == domain.LogClockIn && existingInID != nil {
		return uuid.Nil, ErrDuplicateClock
	}
	if in.LogType == domain.LogClockOut && existingOutID != nil {
		return uuid.Nil, ErrDuplicateClock
	}

	flagsJSON, _ := json.Marshal(in.Evaluation.FlagReasons)
	var logID uuid.UUID
	err = tx.QueryRow(ctx, `
		INSERT INTO attendance_logs (
			employee_id, location_id, work_date, shift_id, log_type,
			captured_at, latitude, longitude, gps_accuracy_meters,
			distance_meters, is_within_geofence, is_mock_location,
			selfie_url, device_id, is_offline_synced, verification_status, flag_reasons
		) VALUES (
			$1, $2, $3, $4, $5,
			$6, $7, $8, $9,
			$10, $11, $12,
			$13, $14, $15, $16, $17::jsonb
		)
		RETURNING id
	`,
		in.EmployeeID, in.LocationID, workDateStr, in.Shift.ID, string(in.LogType),
		in.CapturedAt, in.Latitude, in.Longitude, in.GPSAccuracyMeters,
		in.Evaluation.DistanceMeters, in.Evaluation.IsWithinGeofence, in.IsMockLocation,
		in.SelfieURL, in.DeviceID, in.IsOfflineSynced, string(in.Evaluation.VerificationStatus), string(flagsJSON),
	).Scan(&logID)
	if err != nil {
		return uuid.Nil, fmt.Errorf("insert attendance log: %w", err)
	}

	shiftStart, shiftEnd := domain.ShiftWindow(in.WorkDate, in.Shift, in.Timezone)
	hasFlagged := in.Evaluation.VerificationStatus == domain.VerificationFlagged

	if in.LogType == domain.LogClockIn {
		lateMin := domain.CalculateLateMinutes(in.CapturedAt.In(in.Timezone), shiftStart, in.Shift.LateToleranceMinutes)
		status := "INCOMPLETE"
		if existingOutID != nil {
			status = "PRESENT"
			if lateMin > 0 {
				status = "LATE"
			}
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO daily_attendances (
				employee_id, work_date, schedule_id, shift_id,
				clock_in_log_id, clock_in_at, attendance_status,
				has_flagged_logs, late_minutes, updated_at
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, NOW())
			ON CONFLICT (employee_id, work_date) DO UPDATE SET
				schedule_id = EXCLUDED.schedule_id,
				shift_id = EXCLUDED.shift_id,
				clock_in_log_id = EXCLUDED.clock_in_log_id,
				clock_in_at = EXCLUDED.clock_in_at,
				attendance_status = CASE WHEN daily_attendances.clock_out_log_id IS NOT NULL THEN $7 ELSE 'INCOMPLETE' END,
				has_flagged_logs = daily_attendances.has_flagged_logs OR EXCLUDED.has_flagged_logs,
				late_minutes = EXCLUDED.late_minutes,
				updated_at = NOW()
		`, in.EmployeeID, workDateStr, in.ScheduleID, in.Shift.ID, logID, in.CapturedAt, status, hasFlagged, lateMin)
	} else {
		earlyMin := 0
		if diff := int(shiftEnd.Sub(in.CapturedAt.In(in.Timezone)).Minutes()); diff > 0 {
			earlyMin = diff
		}
		effMin := 0
		status := "INCOMPLETE"
		if existingInAt != nil {
			grossMin := int(in.CapturedAt.Sub(*existingInAt).Minutes()) - in.Shift.BreakMinutes
			if grossMin > 0 {
				effMin = grossMin
			}
			lateMin := domain.CalculateLateMinutes(existingInAt.In(in.Timezone), shiftStart, in.Shift.LateToleranceMinutes)
			if lateMin > 0 {
				status = "LATE"
			} else {
				status = "PRESENT"
			}
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO daily_attendances (
				employee_id, work_date, schedule_id, shift_id,
				clock_out_log_id, clock_out_at, attendance_status,
				has_flagged_logs, early_leave_minutes, effective_work_minutes, updated_at
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, NOW())
			ON CONFLICT (employee_id, work_date) DO UPDATE SET
				clock_out_log_id = EXCLUDED.clock_out_log_id,
				clock_out_at = EXCLUDED.clock_out_at,
				attendance_status = CASE WHEN daily_attendances.clock_in_log_id IS NOT NULL THEN $7 ELSE 'INCOMPLETE' END,
				has_flagged_logs = daily_attendances.has_flagged_logs OR EXCLUDED.has_flagged_logs,
				early_leave_minutes = EXCLUDED.early_leave_minutes,
				effective_work_minutes = EXCLUDED.effective_work_minutes,
				updated_at = NOW()
		`, in.EmployeeID, workDateStr, in.ScheduleID, in.Shift.ID, logID, in.CapturedAt, status, hasFlagged, earlyMin, effMin)
	}
	if err != nil {
		return uuid.Nil, fmt.Errorf("upsert daily attendance: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return uuid.Nil, err
	}
	return logID, nil
}

// ReviewFlaggedLog sets a FLAGGED log to VALID or REJECTED and refreshes daily_attendances flag state.
func (r *AttendanceRepository) ReviewFlaggedLog(ctx context.Context, logID, reviewerUserID uuid.UUID, decision, notes string) error {
	if decision != "VALID" && decision != "REJECTED" {
		return fmt.Errorf("invalid decision %q", decision)
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var empID uuid.UUID
	var workDate time.Time
	var oldStatus string
	err = tx.QueryRow(ctx, `
		SELECT employee_id, work_date, verification_status
		FROM attendance_logs
		WHERE id = $1
		FOR UPDATE
	`, logID).Scan(&empID, &workDate, &oldStatus)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}

	var locked bool
	err = tx.QueryRow(ctx, `
		SELECT COALESCE(is_locked_for_payroll, FALSE)
		FROM daily_attendances
		WHERE employee_id = $1 AND work_date = $2
	`, empID, workDate.Format("2006-01-02")).Scan(&locked)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	if locked {
		return ErrPayrollLocked
	}

	if _, err := tx.Exec(ctx, `
		UPDATE attendance_logs
		SET verification_status = $2, review_notes = $3, reviewed_by = $4, reviewed_at = NOW()
		WHERE id = $1
	`, logID, decision, notes, reviewerUserID); err != nil {
		return err
	}

	if decision == "REJECTED" {
		// Unlink rejected log from daily_attendances so it won't count as valid attendance.
		_, err = tx.Exec(ctx, `
			UPDATE daily_attendances
			SET clock_in_log_id = CASE WHEN clock_in_log_id = $3 THEN NULL ELSE clock_in_log_id END,
			    clock_in_at = CASE WHEN clock_in_log_id = $3 THEN NULL ELSE clock_in_at END,
			    clock_out_log_id = CASE WHEN clock_out_log_id = $3 THEN NULL ELSE clock_out_log_id END,
			    clock_out_at = CASE WHEN clock_out_log_id = $3 THEN NULL ELSE clock_out_at END,
			    attendance_status = 'INCOMPLETE',
			    updated_at = NOW()
			WHERE employee_id = $1 AND work_date = $2
		`, empID, workDate.Format("2006-01-02"), logID)
		if err != nil {
			return err
		}
	}

	_, err = tx.Exec(ctx, `
		UPDATE daily_attendances da
		SET has_flagged_logs = EXISTS (
			SELECT 1 FROM attendance_logs al
			WHERE al.employee_id = da.employee_id
			  AND al.work_date = da.work_date
			  AND al.verification_status = 'FLAGGED'
		),
		updated_at = NOW()
		WHERE da.employee_id = $1 AND da.work_date = $2
	`, empID, workDate.Format("2006-01-02"))
	if err != nil {
		return err
	}

	oldJSON, _ := json.Marshal(map[string]any{"verification_status": oldStatus})
	newJSON, _ := json.Marshal(map[string]any{"verification_status": decision, "review_notes": notes})
	if _, err := tx.Exec(ctx, `
		INSERT INTO audit_logs (actor_user_id, action, entity_type, entity_id, old_values, new_values)
		VALUES ($1, 'REVIEW_FLAGGED_ATTENDANCE', 'attendance_logs', $2, $3::jsonb, $4::jsonb)
	`, reviewerUserID, logID, string(oldJSON), string(newJSON)); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *AttendanceRepository) ListLogsByStatus(ctx context.Context, status string, limit int) ([]AttendanceLogView, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	const q = `
		SELECT al.id, al.employee_id, e.employee_no, e.full_name,
		       to_char(al.work_date, 'YYYY-MM-DD'), COALESCE(s.code, ''),
		       al.log_type, al.captured_at, al.latitude, al.longitude,
		       al.distance_meters, al.is_within_geofence, al.is_mock_location,
		       al.selfie_url, al.verification_status, al.flag_reasons,
		       COALESCE(al.review_notes, '')
		FROM attendance_logs al
		JOIN employees e ON e.id = al.employee_id
		LEFT JOIN shifts s ON s.id = al.shift_id
		WHERE ($1 = '' OR al.verification_status = $1)
		ORDER BY al.captured_at DESC
		LIMIT $2
	`
	rows, err := r.db.Query(ctx, q, status, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []AttendanceLogView
	for rows.Next() {
		var item AttendanceLogView
		var rawFlags []byte
		if err := rows.Scan(
			&item.ID, &item.EmployeeID, &item.EmployeeNo, &item.EmployeeName,
			&item.WorkDate, &item.ShiftCode, &item.LogType, &item.CapturedAt,
			&item.Latitude, &item.Longitude, &item.DistanceMeters,
			&item.IsWithinGeofence, &item.IsMockLocation, &item.SelfieURL,
			&item.VerificationStatus, &rawFlags, &item.ReviewNotes,
		); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(rawFlags, &item.FlagReasons)
		out = append(out, item)
	}
	return out, nil
}
