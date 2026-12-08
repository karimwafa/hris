package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"
)

type MasterRepository struct {
	db *pgxpool.Pool
}

func NewMasterRepository(db *pgxpool.Pool) *MasterRepository {
	return &MasterRepository{db: db}
}

type FactoryLocationDTO struct {
	ID                   uuid.UUID `json:"id"`
	Code                 string    `json:"code"`
	Name                 string    `json:"name"`
	Address              string    `json:"address"`
	Latitude             float64   `json:"latitude"`
	Longitude            float64   `json:"longitude"`
	AllowedRadiusMeters  int       `json:"allowed_radius_meters"`
	MaxGPSAccuracyMeters int       `json:"max_gps_accuracy_meters"`
	Timezone             string    `json:"timezone"`
}

type DepartmentDTO struct {
	ID       uuid.UUID `json:"id"`
	Code     string    `json:"code"`
	Name     string    `json:"name"`
	IsActive bool      `json:"is_active"`
}

type PositionDTO struct {
	ID       uuid.UUID `json:"id"`
	Code     string    `json:"code"`
	Name     string    `json:"name"`
	Level    int       `json:"level"`
	IsActive bool      `json:"is_active"`
}

type ShiftDTO struct {
	ID                   uuid.UUID       `json:"id"`
	Code                 string          `json:"code"`
	Name                 string          `json:"name"`
	StartTime            string          `json:"start_time"`
	EndTime              string          `json:"end_time"`
	IsOvernight          bool            `json:"is_overnight"`
	BreakMinutes         int             `json:"break_minutes"`
	LateToleranceMinutes int             `json:"late_tolerance_minutes"`
	EarlyInWindowMinutes int             `json:"early_in_window_minutes"`
	LateOutWindowMinutes int             `json:"late_out_window_minutes"`
	ShiftAllowanceAmount decimal.Decimal `json:"shift_allowance_amount"`
	IsActive             bool            `json:"is_active"`
}

type EmployeeDTO struct {
	ID                uuid.UUID  `json:"id"`
	UserID            *uuid.UUID `json:"user_id,omitempty"`
	Username          string     `json:"username,omitempty"`
	EmployeeNo        string     `json:"employee_no"`
	FullName          string     `json:"full_name"`
	NationalIDNumber  string     `json:"national_id_number,omitempty"`
	NPWP              string     `json:"npwp,omitempty"`
	PTKPStatus        string     `json:"ptkp_status"`
	Phone             string     `json:"phone,omitempty"`
	DepartmentID      *uuid.UUID `json:"department_id,omitempty"`
	DepartmentName    string     `json:"department_name,omitempty"`
	PositionID        *uuid.UUID `json:"position_id,omitempty"`
	PositionName      string     `json:"position_name,omitempty"`
	DefaultLocationID uuid.UUID  `json:"default_location_id"`
	PayGroupID        uuid.UUID  `json:"pay_group_id"`
	EmploymentType    string     `json:"employment_type"`
	EmploymentStatus  string     `json:"employment_status"`
	HireDate          string     `json:"hire_date"`
	BPJSKesActive     bool       `json:"bpjs_kes_active"`
	BPJSTKActive      bool       `json:"bpjs_tk_active"`
	BankName          string     `json:"bank_name,omitempty"`
	BankAccountNumber string     `json:"bank_account_number,omitempty"`
	BankAccountHolder string     `json:"bank_account_holder,omitempty"`
	BoundDeviceID     string     `json:"bound_device_id,omitempty"`
}

type CreateEmployeeInput struct {
	Username          string
	PasswordHash      string
	Role              string
	EmployeeNo        string
	FullName          string
	NationalIDNumber  string
	NPWP              string
	PTKPStatus        string
	Phone             string
	DepartmentID      *uuid.UUID
	PositionID        *uuid.UUID
	SupervisorID      *uuid.UUID
	DefaultLocationID uuid.UUID
	PayGroupID        uuid.UUID
	EmploymentType    string
	HireDate          string
	BPJSKesActive     bool
	BPJSTKActive      bool
	BankName          string
	BankAccountNumber string
	BankAccountHolder string
}

type SalaryStructureItemInput struct {
	ComponentID uuid.UUID       `json:"component_id"`
	Amount      decimal.Decimal `json:"amount"`
}

type WorkCalendarDTO struct {
	CalendarDate  string `json:"calendar_date"`
	DayType       string `json:"day_type"`
	Description   string `json:"description"`
	IsPaidHoliday bool   `json:"is_paid_holiday"`
}

type ScheduleDTO struct {
	ID         uuid.UUID  `json:"id"`
	EmployeeID uuid.UUID  `json:"employee_id"`
	EmployeeNo string     `json:"employee_no"`
	FullName   string     `json:"full_name"`
	WorkDate   string     `json:"work_date"`
	ShiftID    *uuid.UUID `json:"shift_id,omitempty"`
	ShiftCode  string     `json:"shift_code,omitempty"`
	ShiftName  string     `json:"shift_name,omitempty"`
	IsDayOff   bool       `json:"is_day_off"`
	Source     string     `json:"source"`
}

type BulkScheduleItem struct {
	EmployeeID uuid.UUID  `json:"employee_id"`
	WorkDate   string     `json:"work_date"`
	ShiftID    *uuid.UUID `json:"shift_id"`
	IsDayOff   bool       `json:"is_day_off"`
	Source     string     `json:"source"`
	Notes      string     `json:"notes"`
}

func (r *MasterRepository) GetFactoryLocation(ctx context.Context) (*FactoryLocationDTO, error) {
	var f FactoryLocationDTO
	err := r.db.QueryRow(ctx, `
		SELECT id, code, name, COALESCE(address, ''), latitude, longitude,
		       allowed_radius_meters, max_gps_accuracy_meters, timezone
		FROM factory_locations
		WHERE is_active = TRUE
		ORDER BY created_at ASC
		LIMIT 1
	`).Scan(&f.ID, &f.Code, &f.Name, &f.Address, &f.Latitude, &f.Longitude,
		&f.AllowedRadiusMeters, &f.MaxGPSAccuracyMeters, &f.Timezone)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &f, err
}

func (r *MasterRepository) UpdateFactoryLocation(ctx context.Context, f FactoryLocationDTO) error {
	ct, err := r.db.Exec(ctx, `
		UPDATE factory_locations
		SET name = $2, address = $3, latitude = $4, longitude = $5,
		    allowed_radius_meters = $6, max_gps_accuracy_meters = $7, timezone = $8, updated_at = NOW()
		WHERE id = $1
	`, f.ID, f.Name, f.Address, f.Latitude, f.Longitude, f.AllowedRadiusMeters, f.MaxGPSAccuracyMeters, f.Timezone)
	if err == nil && ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

func (r *MasterRepository) ListDepartments(ctx context.Context) ([]DepartmentDTO, error) {
	rows, err := r.db.Query(ctx, `SELECT id, code, name, is_active FROM departments ORDER BY code`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []DepartmentDTO
	for rows.Next() {
		var d DepartmentDTO
		if err := rows.Scan(&d.ID, &d.Code, &d.Name, &d.IsActive); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, nil
}

func (r *MasterRepository) CreateDepartment(ctx context.Context, code, name string) (uuid.UUID, error) {
	var id uuid.UUID
	err := r.db.QueryRow(ctx, `INSERT INTO departments (code, name) VALUES ($1, $2) RETURNING id`, code, name).Scan(&id)
	return id, err
}

func (r *MasterRepository) UpdateDepartment(ctx context.Context, id uuid.UUID, name string, isActive bool) error {
	ct, err := r.db.Exec(ctx, `UPDATE departments SET name = $2, is_active = $3 WHERE id = $1`, id, name, isActive)
	if err == nil && ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

func (r *MasterRepository) ListPositions(ctx context.Context) ([]PositionDTO, error) {
	rows, err := r.db.Query(ctx, `SELECT id, code, name, level, is_active FROM positions ORDER BY level, code`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []PositionDTO
	for rows.Next() {
		var p PositionDTO
		if err := rows.Scan(&p.ID, &p.Code, &p.Name, &p.Level, &p.IsActive); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, nil
}

func (r *MasterRepository) CreatePosition(ctx context.Context, code, name string, level int) (uuid.UUID, error) {
	var id uuid.UUID
	err := r.db.QueryRow(ctx, `INSERT INTO positions (code, name, level) VALUES ($1, $2, $3) RETURNING id`, code, name, level).Scan(&id)
	return id, err
}

func (r *MasterRepository) UpdatePosition(ctx context.Context, id uuid.UUID, name string, level int, isActive bool) error {
	ct, err := r.db.Exec(ctx, `UPDATE positions SET name = $2, level = $3, is_active = $4 WHERE id = $1`, id, name, level, isActive)
	if err == nil && ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

func (r *MasterRepository) ListShifts(ctx context.Context) ([]ShiftDTO, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, code, name, to_char(start_time, 'HH24:MI'), to_char(end_time, 'HH24:MI'),
		       is_overnight, break_minutes, late_tolerance_minutes, early_in_window_minutes,
		       late_out_window_minutes, shift_allowance_amount, is_active
		FROM shifts ORDER BY code
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ShiftDTO
	for rows.Next() {
		var s ShiftDTO
		if err := rows.Scan(
			&s.ID, &s.Code, &s.Name, &s.StartTime, &s.EndTime, &s.IsOvernight,
			&s.BreakMinutes, &s.LateToleranceMinutes, &s.EarlyInWindowMinutes,
			&s.LateOutWindowMinutes, &s.ShiftAllowanceAmount, &s.IsActive,
		); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, nil
}

func (r *MasterRepository) CreateShift(ctx context.Context, s ShiftDTO) (uuid.UUID, error) {
	var id uuid.UUID
	err := r.db.QueryRow(ctx, `
		INSERT INTO shifts (
			code, name, start_time, end_time, is_overnight, break_minutes,
			late_tolerance_minutes, early_in_window_minutes, late_out_window_minutes, shift_allowance_amount
		) VALUES ($1, $2, $3::time, $4::time, $5, $6, $7, $8, $9, $10)
		RETURNING id
	`, s.Code, s.Name, s.StartTime, s.EndTime, s.IsOvernight, s.BreakMinutes,
		s.LateToleranceMinutes, s.EarlyInWindowMinutes, s.LateOutWindowMinutes, s.ShiftAllowanceAmount,
	).Scan(&id)
	return id, err
}

func (r *MasterRepository) UpdateShift(ctx context.Context, s ShiftDTO) error {
	ct, err := r.db.Exec(ctx, `
		UPDATE shifts
		SET name = $2, start_time = $3::time, end_time = $4::time, is_overnight = $5,
		    break_minutes = $6, late_tolerance_minutes = $7, early_in_window_minutes = $8,
		    late_out_window_minutes = $9, shift_allowance_amount = $10, is_active = $11
		WHERE id = $1
	`, s.ID, s.Name, s.StartTime, s.EndTime, s.IsOvernight, s.BreakMinutes,
		s.LateToleranceMinutes, s.EarlyInWindowMinutes, s.LateOutWindowMinutes, s.ShiftAllowanceAmount, s.IsActive)
	if err == nil && ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

func (r *MasterRepository) ListEmployees(ctx context.Context) ([]EmployeeDTO, error) {
	rows, err := r.db.Query(ctx, `
		SELECT e.id, e.user_id, COALESCE(u.username, ''), e.employee_no, e.full_name,
		       COALESCE(e.national_id_number, ''), COALESCE(e.npwp, ''), e.ptkp_status,
		       COALESCE(e.phone, ''), e.department_id, COALESCE(d.name, ''),
		       e.position_id, COALESCE(p.name, ''), e.default_location_id, e.pay_group_id,
		       e.employment_type, e.employment_status, to_char(e.hire_date, 'YYYY-MM-DD'),
		       e.bpjs_kes_active, e.bpjs_tk_active,
		       COALESCE(e.bank_name, ''), COALESCE(e.bank_account_number, ''),
		       COALESCE(e.bank_account_holder, ''), COALESCE(u.bound_device_id, '')
		FROM employees e
		LEFT JOIN users u ON u.id = e.user_id
		LEFT JOIN departments d ON d.id = e.department_id
		LEFT JOIN positions p ON p.id = e.position_id
		ORDER BY e.employee_no
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []EmployeeDTO
	for rows.Next() {
		var e EmployeeDTO
		if err := rows.Scan(
			&e.ID, &e.UserID, &e.Username, &e.EmployeeNo, &e.FullName,
			&e.NationalIDNumber, &e.NPWP, &e.PTKPStatus,
			&e.Phone, &e.DepartmentID, &e.DepartmentName,
			&e.PositionID, &e.PositionName, &e.DefaultLocationID, &e.PayGroupID,
			&e.EmploymentType, &e.EmploymentStatus, &e.HireDate,
			&e.BPJSKesActive, &e.BPJSTKActive,
			&e.BankName, &e.BankAccountNumber, &e.BankAccountHolder, &e.BoundDeviceID,
		); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, nil
}

func (r *MasterRepository) CreateEmployeeWithUser(ctx context.Context, in CreateEmployeeInput) (uuid.UUID, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return uuid.Nil, err
	}
	defer tx.Rollback(ctx)

	var userID uuid.UUID
	role := in.Role
	if role == "" {
		role = "EMPLOYEE"
	}
	if err := tx.QueryRow(ctx, `
		INSERT INTO users (username, password_hash, role, is_active)
		VALUES ($1, $2, $3, TRUE)
		RETURNING id
	`, in.Username, in.PasswordHash, role).Scan(&userID); err != nil {
		return uuid.Nil, fmt.Errorf("create user: %w", err)
	}

	var empID uuid.UUID
	if err := tx.QueryRow(ctx, `
		INSERT INTO employees (
			user_id, employee_no, full_name, national_id_number, npwp, ptkp_status, phone,
			department_id, position_id, supervisor_id, default_location_id, pay_group_id,
			employment_type, hire_date, bpjs_kes_active, bpjs_tk_active,
			bank_name, bank_account_number, bank_account_holder
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14::date,$15,$16,$17,$18,$19)
		RETURNING id
	`,
		userID, in.EmployeeNo, in.FullName, in.NationalIDNumber, in.NPWP, in.PTKPStatus, in.Phone,
		in.DepartmentID, in.PositionID, in.SupervisorID, in.DefaultLocationID, in.PayGroupID,
		in.EmploymentType, in.HireDate, in.BPJSKesActive, in.BPJSTKActive,
		in.BankName, in.BankAccountNumber, in.BankAccountHolder,
	).Scan(&empID); err != nil {
		return uuid.Nil, fmt.Errorf("create employee: %w", err)
	}

	// Initialize annual leave balances for leave types that have max_days_per_year.
	year := time.Now().Year()
	if _, err := tx.Exec(ctx, `
		INSERT INTO leave_balances (employee_id, leave_type_id, year, initial_quota, used_quota)
		SELECT $1, id, $2, max_days_per_year, 0
		FROM leave_types
		WHERE is_active = TRUE AND max_days_per_year IS NOT NULL
		ON CONFLICT (employee_id, leave_type_id, year) DO NOTHING
	`, empID, year); err != nil {
		return uuid.Nil, fmt.Errorf("seed leave balance: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return uuid.Nil, err
	}
	return empID, nil
}

func (r *MasterRepository) UpdateEmployee(ctx context.Context, id uuid.UUID, e EmployeeDTO) error {
	ct, err := r.db.Exec(ctx, `
		UPDATE employees
		SET full_name = $2, national_id_number = $3, npwp = $4, ptkp_status = $5, phone = $6,
		    department_id = $7, position_id = $8, pay_group_id = $9, employment_type = $10,
		    employment_status = $11, bpjs_kes_active = $12, bpjs_tk_active = $13,
		    bank_name = $14, bank_account_number = $15, bank_account_holder = $16, updated_at = NOW()
		WHERE id = $1
	`, id, e.FullName, e.NationalIDNumber, e.NPWP, e.PTKPStatus, e.Phone,
		e.DepartmentID, e.PositionID, e.PayGroupID, e.EmploymentType,
		e.EmploymentStatus, e.BPJSKesActive, e.BPJSTKActive,
		e.BankName, e.BankAccountNumber, e.BankAccountHolder)
	if err == nil && ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

func (r *MasterRepository) UpsertEmployeeSalaryStructure(
	ctx context.Context,
	employeeID uuid.UUID,
	effectiveFrom string,
	baseSalary decimal.Decimal,
	salaryBasis string,
	pph21Override *string,
	items []SalaryStructureItemInput,
	actorUserID uuid.UUID,
) (uuid.UUID, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return uuid.Nil, err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `
		UPDATE employee_salary_structures
		SET is_active = FALSE, effective_to = ($2::date - INTERVAL '1 day')::date
		WHERE employee_id = $1 AND is_active = TRUE
	`, employeeID, effectiveFrom); err != nil {
		return uuid.Nil, err
	}

	var structID uuid.UUID
	if err := tx.QueryRow(ctx, `
		INSERT INTO employee_salary_structures (employee_id, effective_from, base_salary, salary_basis, pph21_override, is_active, created_by)
		VALUES ($1, $2::date, $3, $4, $5, TRUE, $6)
		RETURNING id
	`, employeeID, effectiveFrom, baseSalary, salaryBasis, pph21Override, actorUserID).Scan(&structID); err != nil {
		return uuid.Nil, err
	}

	for _, it := range items {
		if _, err := tx.Exec(ctx, `
			INSERT INTO employee_salary_items (structure_id, component_id, amount)
			VALUES ($1, $2, $3)
		`, structID, it.ComponentID, it.Amount); err != nil {
			return uuid.Nil, err
		}
	}

	return structID, tx.Commit(ctx)
}

func (r *MasterRepository) ListWorkCalendars(ctx context.Context, from, to string) ([]WorkCalendarDTO, error) {
	rows, err := r.db.Query(ctx, `
		SELECT to_char(calendar_date, 'YYYY-MM-DD'), day_type, COALESCE(description, ''), is_paid_holiday
		FROM work_calendars
		WHERE ($1 = '' OR calendar_date >= $1::date)
		  AND ($2 = '' OR calendar_date <= $2::date)
		ORDER BY calendar_date
	`, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []WorkCalendarDTO
	for rows.Next() {
		var w WorkCalendarDTO
		if err := rows.Scan(&w.CalendarDate, &w.DayType, &w.Description, &w.IsPaidHoliday); err != nil {
			return nil, err
		}
		out = append(out, w)
	}
	return out, nil
}

func (r *MasterRepository) UpsertWorkCalendar(ctx context.Context, items []WorkCalendarDTO) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	for _, it := range items {
		if _, err := tx.Exec(ctx, `
			INSERT INTO work_calendars (calendar_date, day_type, description, is_paid_holiday)
			VALUES ($1::date, $2, $3, $4)
			ON CONFLICT (calendar_date) DO UPDATE SET
				day_type = EXCLUDED.day_type,
				description = EXCLUDED.description,
				is_paid_holiday = EXCLUDED.is_paid_holiday
		`, it.CalendarDate, it.DayType, it.Description, it.IsPaidHoliday); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (r *MasterRepository) ListSchedules(ctx context.Context, from, to string, departmentID *uuid.UUID) ([]ScheduleDTO, error) {
	rows, err := r.db.Query(ctx, `
		SELECT ess.id, ess.employee_id, e.employee_no, e.full_name,
		       to_char(ess.work_date, 'YYYY-MM-DD'), ess.shift_id,
		       COALESCE(s.code, ''), COALESCE(s.name, ''), ess.is_day_off, ess.source
		FROM employee_shift_schedules ess
		JOIN employees e ON e.id = ess.employee_id
		LEFT JOIN shifts s ON s.id = ess.shift_id
		WHERE ess.work_date BETWEEN $1::date AND $2::date
		  AND ($3::uuid IS NULL OR e.department_id = $3)
		ORDER BY ess.work_date, e.employee_no
	`, from, to, departmentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ScheduleDTO
	for rows.Next() {
		var s ScheduleDTO
		if err := rows.Scan(
			&s.ID, &s.EmployeeID, &s.EmployeeNo, &s.FullName,
			&s.WorkDate, &s.ShiftID, &s.ShiftCode, &s.ShiftName, &s.IsDayOff, &s.Source,
		); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, nil
}

func (r *MasterRepository) BulkAssignSchedules(ctx context.Context, items []BulkScheduleItem, actorUserID uuid.UUID) (int, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	count := 0
	for _, it := range items {
		src := it.Source
		if src == "" {
			src = "MANUAL"
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO employee_shift_schedules (employee_id, work_date, shift_id, is_day_off, source, notes, created_by)
			VALUES ($1, $2::date, $3, $4, $5, $6, $7)
			ON CONFLICT (employee_id, work_date) DO UPDATE SET
				shift_id = EXCLUDED.shift_id,
				is_day_off = EXCLUDED.is_day_off,
				source = EXCLUDED.source,
				notes = EXCLUDED.notes
		`, it.EmployeeID, it.WorkDate, it.ShiftID, it.IsDayOff, src, it.Notes, actorUserID); err != nil {
			return 0, err
		}
		count++
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return count, nil
}
