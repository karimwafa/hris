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

type WorkflowRepository struct {
	db *pgxpool.Pool
}

func NewWorkflowRepository(db *pgxpool.Pool) *WorkflowRepository {
	return &WorkflowRepository{db: db}
}

type DailyAttendanceDTO struct {
	ID                      uuid.UUID  `json:"id"`
	EmployeeID              uuid.UUID  `json:"employee_id"`
	EmployeeNo              string     `json:"employee_no"`
	FullName                string     `json:"full_name"`
	WorkDate                string     `json:"work_date"`
	ShiftCode               string     `json:"shift_code,omitempty"`
	ClockInAt               *time.Time `json:"clock_in_at,omitempty"`
	ClockOutAt              *time.Time `json:"clock_out_at,omitempty"`
	Status                  string     `json:"attendance_status"`
	HasFlaggedLogs          bool       `json:"has_flagged_logs"`
	LateMinutes             int        `json:"late_minutes"`
	EarlyLeaveMinutes       int        `json:"early_leave_minutes"`
	EffectiveWorkMinutes    int        `json:"effective_work_minutes"`
	ApprovedOvertimeMinutes int        `json:"approved_overtime_minutes"`
	IsLockedForPayroll      bool       `json:"is_locked_for_payroll"`
}

type LeaveTypeDTO struct {
	ID                    uuid.UUID `json:"id"`
	Code                  string    `json:"code"`
	Name                  string    `json:"name"`
	IsPaid                bool      `json:"is_paid"`
	DeductsQuota          bool      `json:"deducts_quota"`
	AffectsDailyAllowance bool      `json:"affects_daily_allowance"`
	RequiresAttachment    bool      `json:"requires_attachment"`
	MaxDaysPerYear        *int      `json:"max_days_per_year,omitempty"`
}

type LeaveBalanceDTO struct {
	LeaveTypeID    uuid.UUID       `json:"leave_type_id"`
	LeaveTypeCode  string          `json:"leave_type_code"`
	LeaveTypeName  string          `json:"leave_type_name"`
	Year           int             `json:"year"`
	InitialQuota   decimal.Decimal `json:"initial_quota"`
	UsedQuota      decimal.Decimal `json:"used_quota"`
	RemainingQuota decimal.Decimal `json:"remaining_quota"`
}

type LeaveRequestDTO struct {
	ID              uuid.UUID `json:"id"`
	EmployeeID      uuid.UUID `json:"employee_id"`
	EmployeeNo      string    `json:"employee_no"`
	FullName        string    `json:"full_name"`
	LeaveTypeID     uuid.UUID `json:"leave_type_id"`
	LeaveTypeCode   string    `json:"leave_type_code"`
	LeaveTypeName   string    `json:"leave_type_name"`
	StartDate       string    `json:"start_date"`
	EndDate         string    `json:"end_date"`
	TotalDays       float64   `json:"total_days"`
	Reason          string    `json:"reason"`
	AttachmentURL   string    `json:"attachment_url,omitempty"`
	Status          string    `json:"status"`
	RejectionReason string    `json:"rejection_reason,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
}

type OvertimeRequestDTO struct {
	ID              uuid.UUID  `json:"id"`
	EmployeeID      uuid.UUID  `json:"employee_id"`
	EmployeeNo      string     `json:"employee_no"`
	FullName        string     `json:"full_name"`
	WorkDate        string     `json:"work_date"`
	ShiftID         *uuid.UUID `json:"shift_id,omitempty"`
	StartAt         time.Time  `json:"start_at"`
	EndAt           time.Time  `json:"end_at"`
	PlannedMinutes  int        `json:"planned_minutes"`
	ApprovedMinutes *int       `json:"approved_minutes,omitempty"`
	DayType         string     `json:"overtime_day_type"`
	Reason          string     `json:"reason"`
	Status          string     `json:"status"`
	CreatedAt       time.Time  `json:"created_at"`
}

type CorrectionDTO struct {
	ID                uuid.UUID  `json:"id"`
	EmployeeID        uuid.UUID  `json:"employee_id"`
	EmployeeNo        string     `json:"employee_no"`
	FullName          string     `json:"full_name"`
	WorkDate          string     `json:"work_date"`
	RequestedClockIn  *time.Time `json:"requested_clock_in,omitempty"`
	RequestedClockOut *time.Time `json:"requested_clock_out,omitempty"`
	Reason            string     `json:"reason"`
	AttachmentURL     string     `json:"attachment_url,omitempty"`
	Status            string     `json:"status"`
	CreatedAt         time.Time  `json:"created_at"`
}

func (r *WorkflowRepository) GetMobileDashboard(ctx context.Context, empID uuid.UUID, workDate string) (map[string]any, error) {
	var loc FactoryLocationDTO
	var shiftCode, shiftName, shiftStart, shiftEnd string
	var isDayOff, hasClockIn, hasClockOut bool

	_ = r.db.QueryRow(ctx, `
		SELECT fl.id, fl.code, fl.name, COALESCE(fl.address,''), fl.latitude, fl.longitude,
		       fl.allowed_radius_meters, fl.max_gps_accuracy_meters, fl.timezone
		FROM employees e
		JOIN factory_locations fl ON fl.id = e.default_location_id
		WHERE e.id = $1
	`, empID).Scan(&loc.ID, &loc.Code, &loc.Name, &loc.Address, &loc.Latitude, &loc.Longitude,
		&loc.AllowedRadiusMeters, &loc.MaxGPSAccuracyMeters, &loc.Timezone)

	_ = r.db.QueryRow(ctx, `
		SELECT ess.is_day_off, COALESCE(s.code,''), COALESCE(s.name,''),
		       COALESCE(to_char(s.start_time,'HH24:MI'),''), COALESCE(to_char(s.end_time,'HH24:MI'),'')
		FROM employee_shift_schedules ess
		LEFT JOIN shifts s ON s.id = ess.shift_id
		WHERE ess.employee_id = $1 AND ess.work_date = $2::date
	`, empID, workDate).Scan(&isDayOff, &shiftCode, &shiftName, &shiftStart, &shiftEnd)

	_ = r.db.QueryRow(ctx, `
		SELECT clock_in_at IS NOT NULL, clock_out_at IS NOT NULL
		FROM daily_attendances
		WHERE employee_id = $1 AND work_date = $2::date
	`, empID, workDate).Scan(&hasClockIn, &hasClockOut)

	return map[string]any{
		"work_date":        workDate,
		"factory_location": loc,
		"today_shift": map[string]any{
			"is_day_off": isDayOff,
			"code":       shiftCode,
			"name":       shiftName,
			"start_time": shiftStart,
			"end_time":   shiftEnd,
		},
		"clocked_in":  hasClockIn,
		"clocked_out": hasClockOut,
	}, nil
}

func (r *WorkflowRepository) ListEmployeeSchedules(ctx context.Context, empID uuid.UUID, from, to string) ([]ScheduleDTO, error) {
	rows, err := r.db.Query(ctx, `
		SELECT ess.id, ess.employee_id, e.employee_no, e.full_name,
		       to_char(ess.work_date, 'YYYY-MM-DD'), ess.shift_id,
		       COALESCE(s.code, ''), COALESCE(s.name, ''), ess.is_day_off, ess.source
		FROM employee_shift_schedules ess
		JOIN employees e ON e.id = ess.employee_id
		LEFT JOIN shifts s ON s.id = ess.shift_id
		WHERE ess.employee_id = $1 AND ess.work_date BETWEEN $2::date AND $3::date
		ORDER BY ess.work_date
	`, empID, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ScheduleDTO
	for rows.Next() {
		var s ScheduleDTO
		if err := rows.Scan(&s.ID, &s.EmployeeID, &s.EmployeeNo, &s.FullName, &s.WorkDate,
			&s.ShiftID, &s.ShiftCode, &s.ShiftName, &s.IsDayOff, &s.Source); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, nil
}

func (r *WorkflowRepository) ListDailyAttendances(ctx context.Context, from, to string, empID *uuid.UUID) ([]DailyAttendanceDTO, error) {
	rows, err := r.db.Query(ctx, `
		SELECT da.id, da.employee_id, e.employee_no, e.full_name,
		       to_char(da.work_date, 'YYYY-MM-DD'), COALESCE(s.code, ''),
		       da.clock_in_at, da.clock_out_at, da.attendance_status,
		       da.has_flagged_logs, da.late_minutes, da.early_leave_minutes,
		       da.effective_work_minutes, da.approved_overtime_minutes, da.is_locked_for_payroll
		FROM daily_attendances da
		JOIN employees e ON e.id = da.employee_id
		LEFT JOIN shifts s ON s.id = da.shift_id
		WHERE da.work_date BETWEEN $1::date AND $2::date
		  AND ($3::uuid IS NULL OR da.employee_id = $3)
		ORDER BY da.work_date DESC, e.employee_no
	`, from, to, empID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []DailyAttendanceDTO
	for rows.Next() {
		var d DailyAttendanceDTO
		if err := rows.Scan(
			&d.ID, &d.EmployeeID, &d.EmployeeNo, &d.FullName, &d.WorkDate, &d.ShiftCode,
			&d.ClockInAt, &d.ClockOutAt, &d.Status, &d.HasFlaggedLogs, &d.LateMinutes,
			&d.EarlyLeaveMinutes, &d.EffectiveWorkMinutes, &d.ApprovedOvertimeMinutes, &d.IsLockedForPayroll,
		); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, nil
}

func (r *WorkflowRepository) ListLeaveTypes(ctx context.Context) ([]LeaveTypeDTO, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, code, name, is_paid, deducts_quota, affects_daily_allowance, requires_attachment, max_days_per_year
		FROM leave_types WHERE is_active = TRUE ORDER BY code
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []LeaveTypeDTO
	for rows.Next() {
		var lt LeaveTypeDTO
		if err := rows.Scan(&lt.ID, &lt.Code, &lt.Name, &lt.IsPaid, &lt.DeductsQuota,
			&lt.AffectsDailyAllowance, &lt.RequiresAttachment, &lt.MaxDaysPerYear); err != nil {
			return nil, err
		}
		out = append(out, lt)
	}
	return out, nil
}

func (r *WorkflowRepository) GetLeaveBalances(ctx context.Context, empID uuid.UUID, year int) ([]LeaveBalanceDTO, error) {
	rows, err := r.db.Query(ctx, `
		SELECT lb.leave_type_id, lt.code, lt.name, lb.year, lb.initial_quota, lb.used_quota, lb.remaining_quota
		FROM leave_balances lb
		JOIN leave_types lt ON lt.id = lb.leave_type_id
		WHERE lb.employee_id = $1 AND lb.year = $2
		ORDER BY lt.code
	`, empID, year)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []LeaveBalanceDTO
	for rows.Next() {
		var b LeaveBalanceDTO
		if err := rows.Scan(&b.LeaveTypeID, &b.LeaveTypeCode, &b.LeaveTypeName, &b.Year,
			&b.InitialQuota, &b.UsedQuota, &b.RemainingQuota); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, nil
}

func (r *WorkflowRepository) CreateLeaveRequest(ctx context.Context, empID, leaveTypeID uuid.UUID, startDate, endDate, reason, attachmentURL string) (uuid.UUID, error) {
	sDate, err := time.Parse("2006-01-02", startDate)
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid start_date")
	}
	eDate, err := time.Parse("2006-01-02", endDate)
	if err != nil || eDate.Before(sDate) {
		return uuid.Nil, fmt.Errorf("invalid end_date")
	}
	totalDays := eDate.Sub(sDate).Hours()/24 + 1

	var deductsQuota bool
	err = r.db.QueryRow(ctx, `SELECT deducts_quota FROM leave_types WHERE id = $1`, leaveTypeID).Scan(&deductsQuota)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, ErrNotFound
	}
	if err != nil {
		return uuid.Nil, err
	}

	if deductsQuota {
		var rem decimal.Decimal
		err = r.db.QueryRow(ctx, `
			SELECT remaining_quota FROM leave_balances
			WHERE employee_id = $1 AND leave_type_id = $2 AND year = $3
		`, empID, leaveTypeID, sDate.Year()).Scan(&rem)
		if errors.Is(err, pgx.ErrNoRows) || rem.LessThan(decimal.NewFromFloat(totalDays)) {
			return uuid.Nil, ErrInsufficientQuota
		}
		if err != nil {
			return uuid.Nil, err
		}
	}

	var id uuid.UUID
	err = r.db.QueryRow(ctx, `
		INSERT INTO leave_requests (employee_id, leave_type_id, start_date, end_date, total_days, reason, attachment_url)
		VALUES ($1, $2, $3::date, $4::date, $5, $6, $7)
		RETURNING id
	`, empID, leaveTypeID, startDate, endDate, totalDays, reason, attachmentURL).Scan(&id)
	return id, err
}

func (r *WorkflowRepository) CancelLeaveRequest(ctx context.Context, reqID, empID uuid.UUID) error {
	ct, err := r.db.Exec(ctx, `
		UPDATE leave_requests SET status = 'CANCELLED'
		WHERE id = $1 AND employee_id = $2 AND status = 'PENDING'
	`, reqID, empID)
	if err == nil && ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

func (r *WorkflowRepository) ListLeaveRequests(ctx context.Context, empID *uuid.UUID, status string) ([]LeaveRequestDTO, error) {
	rows, err := r.db.Query(ctx, `
		SELECT lr.id, lr.employee_id, e.employee_no, e.full_name, lr.leave_type_id, lt.code, lt.name,
		       to_char(lr.start_date, 'YYYY-MM-DD'), to_char(lr.end_date, 'YYYY-MM-DD'),
		       lr.total_days, lr.reason, COALESCE(lr.attachment_url, ''), lr.status,
		       COALESCE(lr.rejection_reason, ''), lr.created_at
		FROM leave_requests lr
		JOIN employees e ON e.id = lr.employee_id
		JOIN leave_types lt ON lt.id = lr.leave_type_id
		WHERE ($1::uuid IS NULL OR lr.employee_id = $1)
		  AND ($2 = '' OR lr.status = $2)
		ORDER BY lr.created_at DESC
	`, empID, status)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []LeaveRequestDTO
	for rows.Next() {
		var l LeaveRequestDTO
		if err := rows.Scan(
			&l.ID, &l.EmployeeID, &l.EmployeeNo, &l.FullName, &l.LeaveTypeID, &l.LeaveTypeCode, &l.LeaveTypeName,
			&l.StartDate, &l.EndDate, &l.TotalDays, &l.Reason, &l.AttachmentURL, &l.Status,
			&l.RejectionReason, &l.CreatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, nil
}

func (r *WorkflowRepository) DecideLeaveRequest(ctx context.Context, reqID, actorUserID uuid.UUID, decision, reason string) error {
	if decision != "APPROVED" && decision != "REJECTED" {
		return fmt.Errorf("invalid decision %q", decision)
	}
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var empID, leaveTypeID uuid.UUID
	var startDate, endDate time.Time
	var totalDays decimal.Decimal
	var status, typeCode string
	var deductsQuota bool
	err = tx.QueryRow(ctx, `
		SELECT lr.employee_id, lr.leave_type_id, lr.start_date, lr.end_date, lr.total_days, lr.status,
		       lt.code, lt.deducts_quota
		FROM leave_requests lr
		JOIN leave_types lt ON lt.id = lr.leave_type_id
		WHERE lr.id = $1 FOR UPDATE
	`, reqID).Scan(&empID, &leaveTypeID, &startDate, &endDate, &totalDays, &status, &typeCode, &deductsQuota)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if status != "PENDING" {
		return ErrConflict
	}

	if decision == "APPROVED" {
		if deductsQuota {
			ct, err := tx.Exec(ctx, `
				UPDATE leave_balances
				SET used_quota = used_quota + $4
				WHERE employee_id = $1 AND leave_type_id = $2 AND year = $3
				  AND (initial_quota - used_quota) >= $4
			`, empID, leaveTypeID, startDate.Year(), totalDays)
			if err != nil {
				return err
			}
			if ct.RowsAffected() == 0 {
				return ErrInsufficientQuota
			}
		}

		attStatus := "LEAVE"
		if typeCode == "SKT" {
			attStatus = "SICK"
		} else if typeCode == "IZN" || typeCode == "IZK" {
			attStatus = "PERMIT"
		}

		for d := startDate; !d.After(endDate); d = d.AddDate(0, 0, 1) {
			if _, err := tx.Exec(ctx, `
				INSERT INTO daily_attendances (employee_id, work_date, attendance_status, updated_at)
				VALUES ($1, $2::date, $3, NOW())
				ON CONFLICT (employee_id, work_date) DO UPDATE SET
					attendance_status = CASE WHEN daily_attendances.is_locked_for_payroll THEN daily_attendances.attendance_status ELSE $3 END,
					updated_at = NOW()
			`, empID, d.Format("2006-01-02"), attStatus); err != nil {
				return err
			}
		}
	}

	if _, err := tx.Exec(ctx, `
		UPDATE leave_requests
		SET status = $2, approved_by = $3, approved_at = NOW(), rejection_reason = $4
		WHERE id = $1
	`, reqID, decision, actorUserID, reason); err != nil {
		return err
	}

	valJSON, _ := json.Marshal(map[string]any{"status": decision, "reason": reason})
	if _, err := tx.Exec(ctx, `
		INSERT INTO audit_logs (actor_user_id, action, entity_type, entity_id, new_values)
		VALUES ($1, 'DECIDE_LEAVE', 'leave_requests', $2, $3::jsonb)
	`, actorUserID, reqID, string(valJSON)); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *WorkflowRepository) CreateOvertimeRequest(ctx context.Context, empID uuid.UUID, workDate string, shiftID *uuid.UUID, startAt, endAt time.Time, dayType, reason string) (uuid.UUID, error) {
	if !endAt.After(startAt) {
		return uuid.Nil, fmt.Errorf("end_at must be after start_at")
	}
	planned := int(endAt.Sub(startAt).Minutes())
	var id uuid.UUID
	err := r.db.QueryRow(ctx, `
		INSERT INTO overtime_requests (employee_id, work_date, shift_id, start_at, end_at, planned_minutes, overtime_day_type, reason)
		VALUES ($1, $2::date, $3, $4, $5, $6, $7, $8)
		RETURNING id
	`, empID, workDate, shiftID, startAt, endAt, planned, dayType, reason).Scan(&id)
	return id, err
}

func (r *WorkflowRepository) ListOvertimeRequests(ctx context.Context, empID *uuid.UUID, status string) ([]OvertimeRequestDTO, error) {
	rows, err := r.db.Query(ctx, `
		SELECT o.id, o.employee_id, e.employee_no, e.full_name, to_char(o.work_date, 'YYYY-MM-DD'),
		       o.shift_id, o.start_at, o.end_at, o.planned_minutes, o.approved_minutes,
		       o.overtime_day_type, o.reason, o.status, o.created_at
		FROM overtime_requests o
		JOIN employees e ON e.id = o.employee_id
		WHERE ($1::uuid IS NULL OR o.employee_id = $1)
		  AND ($2 = '' OR o.status = $2)
		ORDER BY o.created_at DESC
	`, empID, status)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []OvertimeRequestDTO
	for rows.Next() {
		var o OvertimeRequestDTO
		if err := rows.Scan(&o.ID, &o.EmployeeID, &o.EmployeeNo, &o.FullName, &o.WorkDate,
			&o.ShiftID, &o.StartAt, &o.EndAt, &o.PlannedMinutes, &o.ApprovedMinutes,
			&o.DayType, &o.Reason, &o.Status, &o.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, nil
}

func (r *WorkflowRepository) DecideOvertimeRequest(ctx context.Context, otID, actorUserID uuid.UUID, decision string, approvedMinutes *int, reason string) error {
	if decision != "APPROVED" && decision != "REJECTED" {
		return fmt.Errorf("invalid decision %q", decision)
	}
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var empID uuid.UUID
	var workDate time.Time
	var planned int
	var status string
	err = tx.QueryRow(ctx, `
		SELECT employee_id, work_date, planned_minutes, status
		FROM overtime_requests WHERE id = $1 FOR UPDATE
	`, otID).Scan(&empID, &workDate, &planned, &status)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if status != "PENDING" {
		return ErrConflict
	}

	finalMin := 0
	if decision == "APPROVED" {
		finalMin = planned
		if approvedMinutes != nil && *approvedMinutes > 0 {
			finalMin = *approvedMinutes
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO daily_attendances (employee_id, work_date, attendance_status, approved_overtime_minutes, updated_at)
			VALUES ($1, $2::date, 'PRESENT', $3, NOW())
			ON CONFLICT (employee_id, work_date) DO UPDATE SET
				approved_overtime_minutes = daily_attendances.approved_overtime_minutes + $3,
				updated_at = NOW()
		`, empID, workDate.Format("2006-01-02"), finalMin); err != nil {
			return err
		}
	}

	var appMinArg *int
	if decision == "APPROVED" {
		appMinArg = &finalMin
	}
	if _, err := tx.Exec(ctx, `
		UPDATE overtime_requests
		SET status = $2, approved_minutes = $3, approved_by = $4, approved_at = NOW(), rejection_reason = $5
		WHERE id = $1
	`, otID, decision, appMinArg, actorUserID, reason); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *WorkflowRepository) CreateCorrection(ctx context.Context, empID uuid.UUID, workDate string, reqIn, reqOut *time.Time, reason string) (uuid.UUID, error) {
	var id uuid.UUID
	err := r.db.QueryRow(ctx, `
		INSERT INTO attendance_corrections (employee_id, work_date, requested_clock_in, requested_clock_out, reason)
		VALUES ($1, $2::date, $3, $4, $5)
		RETURNING id
	`, empID, workDate, reqIn, reqOut, reason).Scan(&id)
	return id, err
}

func (r *WorkflowRepository) ListCorrections(ctx context.Context, empID *uuid.UUID, status string) ([]CorrectionDTO, error) {
	rows, err := r.db.Query(ctx, `
		SELECT c.id, c.employee_id, e.employee_no, e.full_name, to_char(c.work_date, 'YYYY-MM-DD'),
		       c.requested_clock_in, c.requested_clock_out, c.reason, COALESCE(c.attachment_url, ''), c.status, c.created_at
		FROM attendance_corrections c
		JOIN employees e ON e.id = c.employee_id
		WHERE ($1::uuid IS NULL OR c.employee_id = $1)
		  AND ($2 = '' OR c.status = $2)
		ORDER BY c.created_at DESC
	`, empID, status)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []CorrectionDTO
	for rows.Next() {
		var c CorrectionDTO
		if err := rows.Scan(&c.ID, &c.EmployeeID, &c.EmployeeNo, &c.FullName, &c.WorkDate,
			&c.RequestedClockIn, &c.RequestedClockOut, &c.Reason, &c.AttachmentURL, &c.Status, &c.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, nil
}

func (r *WorkflowRepository) DecideCorrection(ctx context.Context, corrID, actorUserID uuid.UUID, decision, reason string, loc *time.Location) error {
	if decision != "APPROVED" && decision != "REJECTED" {
		return fmt.Errorf("invalid decision %q", decision)
	}
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var empID uuid.UUID
	var workDate time.Time
	var reqIn, reqOut *time.Time
	var status string
	err = tx.QueryRow(ctx, `
		SELECT employee_id, work_date, requested_clock_in, requested_clock_out, status
		FROM attendance_corrections WHERE id = $1 FOR UPDATE
	`, corrID).Scan(&empID, &workDate, &reqIn, &reqOut, &status)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if status != "PENDING" {
		return ErrConflict
	}

	if decision == "APPROVED" {
		var locked bool
		_ = tx.QueryRow(ctx, `
			SELECT COALESCE(is_locked_for_payroll, FALSE)
			FROM daily_attendances WHERE employee_id = $1 AND work_date = $2::date
		`, empID, workDate.Format("2006-01-02")).Scan(&locked)
		if locked {
			return ErrPayrollLocked
		}

		// Load shift if scheduled to compute late_minutes accurately.
		var shift domain.Shift
		var hasShift bool
		err = tx.QueryRow(ctx, `
			SELECT s.id, EXTRACT(HOUR FROM s.start_time)::int, EXTRACT(MINUTE FROM s.start_time)::int,
			       EXTRACT(HOUR FROM s.end_time)::int, EXTRACT(MINUTE FROM s.end_time)::int,
			       s.is_overnight, s.break_minutes, s.late_tolerance_minutes
			FROM employee_shift_schedules ess
			JOIN shifts s ON s.id = ess.shift_id
			WHERE ess.employee_id = $1 AND ess.work_date = $2::date
		`, empID, workDate.Format("2006-01-02")).Scan(
			&shift.ID, &shift.StartHour, &shift.StartMinute, &shift.EndHour, &shift.EndMinute,
			&shift.IsOvernight, &shift.BreakMinutes, &shift.LateToleranceMinutes,
		)
		if err == nil {
			hasShift = true
		}

		lateMin := 0
		attStatus := "PRESENT"
		if hasShift && reqIn != nil {
			sStart, _ := domain.ShiftWindow(workDate, shift, loc)
			lateMin = domain.CalculateLateMinutes(reqIn.In(loc), sStart, shift.LateToleranceMinutes)
			if lateMin > 0 {
				attStatus = "LATE"
			}
		}

		if _, err := tx.Exec(ctx, `
			INSERT INTO daily_attendances (employee_id, work_date, clock_in_at, clock_out_at, attendance_status, late_minutes, updated_at)
			VALUES ($1, $2::date, $3, $4, $5, $6, NOW())
			ON CONFLICT (employee_id, work_date) DO UPDATE SET
				clock_in_at = COALESCE($3, daily_attendances.clock_in_at),
				clock_out_at = COALESCE($4, daily_attendances.clock_out_at),
				attendance_status = $5,
				late_minutes = CASE WHEN $3 IS NOT NULL THEN $6 ELSE daily_attendances.late_minutes END,
				updated_at = NOW()
		`, empID, workDate.Format("2006-01-02"), reqIn, reqOut, attStatus, lateMin); err != nil {
			return err
		}
	}

	if _, err := tx.Exec(ctx, `
		UPDATE attendance_corrections
		SET status = $2, approved_by = $3, approved_at = NOW(), rejection_reason = $4
		WHERE id = $1
	`, corrID, decision, actorUserID, reason); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *WorkflowRepository) CreateShiftSwap(ctx context.Context, requesterEmpID, targetEmpID uuid.UUID, workDate string, reqShiftID, targetShiftID uuid.UUID, reason string) (uuid.UUID, error) {
	var id uuid.UUID
	err := r.db.QueryRow(ctx, `
		INSERT INTO shift_swap_requests (requester_employee_id, target_employee_id, work_date, requester_shift_id, target_shift_id, reason)
		VALUES ($1, $2, $3::date, $4, $5, $6)
		RETURNING id
	`, requesterEmpID, targetEmpID, workDate, reqShiftID, targetShiftID, reason).Scan(&id)
	return id, err
}
