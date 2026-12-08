-- 000001_init_schema.up.sql
-- Skema Database Sistem Absensi Multi-Shift & Payroll Pabrik (PostgreSQL 13+)
-- Catatan: gen_random_uuid() tersedia bawaan di PostgreSQL core >= 13 tanpa butuh ekstensi pgcrypto.

-- =========================================================
-- MODUL 1: PABRIK, ORGANISASI & USER
-- =========================================================

CREATE TABLE factory_locations (
    id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code                    VARCHAR(30) NOT NULL UNIQUE,
    name                    VARCHAR(120) NOT NULL,
    address                 TEXT,
    latitude                NUMERIC(10,7) NOT NULL,
    longitude               NUMERIC(10,7) NOT NULL,
    allowed_radius_meters   INT NOT NULL DEFAULT 100,
    max_gps_accuracy_meters INT NOT NULL DEFAULT 50,
    timezone                VARCHAR(50) NOT NULL DEFAULT 'Asia/Jakarta',
    is_active               BOOLEAN NOT NULL DEFAULT TRUE,
    created_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at              TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE departments (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code       VARCHAR(30) NOT NULL UNIQUE,
    name       VARCHAR(100) NOT NULL,
    is_active  BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE positions (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code       VARCHAR(30) NOT NULL UNIQUE,
    name       VARCHAR(100) NOT NULL,
    level      INT NOT NULL DEFAULT 1,
    is_active  BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE users (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    username          VARCHAR(80) NOT NULL UNIQUE,
    email             VARCHAR(150) UNIQUE,
    password_hash     TEXT NOT NULL,
    role              VARCHAR(30) NOT NULL CHECK (role IN ('EMPLOYEE', 'SUPERVISOR', 'HR_ADMIN', 'PAYROLL_ADMIN', 'SUPER_ADMIN')),
    bound_device_id   VARCHAR(150),
    bound_device_name VARCHAR(150),
    device_bound_at   TIMESTAMPTZ,
    is_active         BOOLEAN NOT NULL DEFAULT TRUE,
    last_login_at     TIMESTAMPTZ,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- =========================================================
-- MODUL 2: KEBIJAKAN PAYROLL FLEKSIBEL, PAY GROUP & KARYAWAN
-- =========================================================

CREATE TABLE payroll_policies (
    id                         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code                       VARCHAR(40) NOT NULL UNIQUE,
    name                       VARCHAR(120) NOT NULL,
    effective_from             DATE NOT NULL,

    overtime_calc_method       VARCHAR(30) NOT NULL DEFAULT 'KEPMENAKER_173'
                               CHECK (overtime_calc_method IN ('KEPMENAKER_173', 'CUSTOM_DIVISOR', 'FIXED_HOURLY')),
    overtime_salary_basis      VARCHAR(30) NOT NULL DEFAULT 'BASE_PLUS_FIXED'
                               CHECK (overtime_salary_basis IN ('BASE_ONLY', 'BASE_PLUS_FIXED')),
    overtime_custom_divisor    NUMERIC(10,2) DEFAULT 173,
    fixed_overtime_hourly_rate NUMERIC(15,2) DEFAULT 0,
    overtime_rounding_mode     VARCHAR(30) NOT NULL DEFAULT 'FLOOR_30_MIN'
                               CHECK (overtime_rounding_mode IN ('EXACT_MINUTE', 'FLOOR_15_MIN', 'FLOOR_30_MIN', 'ROUND_30_MIN')),
    overtime_min_minutes       INT NOT NULL DEFAULT 30,

    absent_deduction_method    VARCHAR(30) NOT NULL DEFAULT 'DIVISOR_FIXED'
                               CHECK (absent_deduction_method IN ('NONE', 'DIVISOR_FIXED', 'ACTUAL_WORKDAYS', 'FIXED_AMOUNT')),
    absent_deduction_divisor   INT NOT NULL DEFAULT 21,
    absent_fixed_amount        NUMERIC(15,2) NOT NULL DEFAULT 0,
    prorate_method             VARCHAR(30) NOT NULL DEFAULT 'ACTUAL_WORKDAYS'
                               CHECK (prorate_method IN ('ACTUAL_WORKDAYS', 'CALENDAR_DAYS', 'FIXED_25', 'FIXED_30')),

    bpjs_kes_enabled           BOOLEAN NOT NULL DEFAULT TRUE,
    bpjs_kes_emp_rate          NUMERIC(6,4) NOT NULL DEFAULT 0.0100,
    bpjs_kes_comp_rate         NUMERIC(6,4) NOT NULL DEFAULT 0.0400,
    bpjs_kes_salary_cap        NUMERIC(15,2) NOT NULL DEFAULT 12000000,
    bpjs_tk_enabled            BOOLEAN NOT NULL DEFAULT TRUE,
    bpjs_jht_emp_rate          NUMERIC(6,4) NOT NULL DEFAULT 0.0200,
    bpjs_jht_comp_rate         NUMERIC(6,4) NOT NULL DEFAULT 0.0370,
    bpjs_jp_emp_rate           NUMERIC(6,4) NOT NULL DEFAULT 0.0100,
    bpjs_jp_comp_rate          NUMERIC(6,4) NOT NULL DEFAULT 0.0200,
    bpjs_jp_salary_cap         NUMERIC(15,2) NOT NULL DEFAULT 10547400,
    bpjs_jkk_comp_rate         NUMERIC(6,4) NOT NULL DEFAULT 0.0089,
    bpjs_jkm_comp_rate         NUMERIC(6,4) NOT NULL DEFAULT 0.0030,

    pph21_enabled              BOOLEAN NOT NULL DEFAULT TRUE,
    pph21_scheme               VARCHAR(30) NOT NULL DEFAULT 'EMPLOYEE_BORNE'
                               CHECK (pph21_scheme IN ('EMPLOYEE_BORNE', 'GROSS_UP')),
    pph21_use_ter              BOOLEAN NOT NULL DEFAULT TRUE,

    is_active                  BOOLEAN NOT NULL DEFAULT TRUE,
    created_at                 TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at                 TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE overtime_rule_tiers (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    policy_id  UUID NOT NULL REFERENCES payroll_policies(id) ON DELETE CASCADE,
    day_type   VARCHAR(20) NOT NULL CHECK (day_type IN ('WORKDAY', 'OFFDAY', 'HOLIDAY')),
    from_hour  NUMERIC(5,2) NOT NULL,
    to_hour    NUMERIC(5,2),
    multiplier NUMERIC(5,2) NOT NULL,
    UNIQUE (policy_id, day_type, from_hour)
);

CREATE TABLE late_penalty_rules (
    id                     UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    policy_id              UUID NOT NULL REFERENCES payroll_policies(id) ON DELETE CASCADE,
    rule_target            VARCHAR(20) NOT NULL DEFAULT 'LATE' CHECK (rule_target IN ('LATE', 'EARLY_LEAVE')),
    calc_mode              VARCHAR(30) NOT NULL
                           CHECK (calc_mode IN ('PER_MINUTE_FIXED', 'PER_BLOCK_FIXED', 'TIER_FLAT', 'SALARY_DIVISOR_MINUTE', 'FORFEIT_ALLOWANCE')),
    min_minutes            INT NOT NULL DEFAULT 1,
    max_minutes            INT,
    block_minutes          INT DEFAULT 1,
    penalty_amount         NUMERIC(15,2) NOT NULL DEFAULT 0,
    forfeit_component_code VARCHAR(40),
    is_active              BOOLEAN NOT NULL DEFAULT TRUE
);

CREATE TABLE pay_groups (
    id                 UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code               VARCHAR(30) NOT NULL UNIQUE,
    name               VARCHAR(120) NOT NULL,
    pay_frequency      VARCHAR(20) NOT NULL CHECK (pay_frequency IN ('MONTHLY', 'BIWEEKLY', 'WEEKLY', 'DAILY')),
    cutoff_start_day   INT,
    cutoff_end_day     INT,
    weekly_cutoff_day  INT,
    payment_day_offset INT NOT NULL DEFAULT 5,
    default_policy_id  UUID NOT NULL REFERENCES payroll_policies(id),
    is_active          BOOLEAN NOT NULL DEFAULT TRUE,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE employees (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id             UUID UNIQUE REFERENCES users(id),
    employee_no         VARCHAR(40) NOT NULL UNIQUE,
    full_name           VARCHAR(150) NOT NULL,
    national_id_number  VARCHAR(32),
    npwp                VARCHAR(32),
    ptkp_status         VARCHAR(10) NOT NULL DEFAULT 'TK/0'
                        CHECK (ptkp_status IN ('TK/0','TK/1','TK/2','TK/3','K/0','K/1','K/2','K/3')),
    phone               VARCHAR(30),
    department_id       UUID REFERENCES departments(id),
    position_id         UUID REFERENCES positions(id),
    supervisor_id       UUID REFERENCES employees(id),
    default_location_id UUID NOT NULL REFERENCES factory_locations(id),
    pay_group_id        UUID NOT NULL REFERENCES pay_groups(id),
    employment_type     VARCHAR(20) NOT NULL CHECK (employment_type IN ('PKWTT', 'PKWT', 'DAILY', 'PROBATION')),
    employment_status   VARCHAR(20) NOT NULL DEFAULT 'ACTIVE' CHECK (employment_status IN ('ACTIVE', 'RESIGNED', 'TERMINATED')),
    hire_date           DATE NOT NULL,
    resign_date         DATE,
    bpjs_kes_number     VARCHAR(40),
    bpjs_tk_number      VARCHAR(40),
    bpjs_kes_active     BOOLEAN NOT NULL DEFAULT TRUE,
    bpjs_tk_active      BOOLEAN NOT NULL DEFAULT TRUE,
    bank_name           VARCHAR(80),
    bank_account_number VARCHAR(50),
    bank_account_holder VARCHAR(150),
    face_reference_url  TEXT,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- =========================================================
-- MODUL 3: MULTI-SHIFT & KALENDER KERJA
-- =========================================================

CREATE TABLE shifts (
    id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code                    VARCHAR(20) NOT NULL UNIQUE,
    name                    VARCHAR(80) NOT NULL,
    start_time              TIME NOT NULL,
    end_time                TIME NOT NULL,
    is_overnight            BOOLEAN NOT NULL DEFAULT FALSE,
    break_minutes           INT NOT NULL DEFAULT 60,
    late_tolerance_minutes  INT NOT NULL DEFAULT 5,
    early_in_window_minutes INT NOT NULL DEFAULT 120,
    late_out_window_minutes INT NOT NULL DEFAULT 360,
    shift_allowance_amount  NUMERIC(15,2) NOT NULL DEFAULT 0,
    is_active               BOOLEAN NOT NULL DEFAULT TRUE,
    created_at              TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE work_calendars (
    calendar_date   DATE PRIMARY KEY,
    day_type        VARCHAR(20) NOT NULL CHECK (day_type IN ('WORKDAY', 'WEEKEND', 'NATIONAL_HOLIDAY', 'COMPANY_HOLIDAY')),
    description     VARCHAR(150),
    is_paid_holiday BOOLEAN NOT NULL DEFAULT TRUE
);

CREATE TABLE employee_shift_schedules (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    employee_id UUID NOT NULL REFERENCES employees(id) ON DELETE CASCADE,
    work_date   DATE NOT NULL,
    shift_id    UUID REFERENCES shifts(id),
    is_day_off  BOOLEAN NOT NULL DEFAULT FALSE,
    source      VARCHAR(20) NOT NULL DEFAULT 'MANUAL' CHECK (source IN ('PATTERN', 'MANUAL', 'SWAP')),
    notes       TEXT,
    created_by  UUID REFERENCES users(id),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (employee_id, work_date)
);

CREATE INDEX idx_sched_emp_date ON employee_shift_schedules (employee_id, work_date);

CREATE TABLE shift_swap_requests (
    id                    UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    requester_employee_id UUID NOT NULL REFERENCES employees(id),
    target_employee_id    UUID NOT NULL REFERENCES employees(id),
    work_date             DATE NOT NULL,
    requester_shift_id    UUID NOT NULL REFERENCES shifts(id),
    target_shift_id       UUID NOT NULL REFERENCES shifts(id),
    reason                TEXT,
    status                VARCHAR(20) NOT NULL DEFAULT 'PENDING' CHECK (status IN ('PENDING', 'APPROVED', 'REJECTED', 'CANCELLED')),
    approved_by           UUID REFERENCES users(id),
    approved_at           TIMESTAMPTZ,
    created_at            TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- =========================================================
-- MODUL 4: ABSENSI ANDROID (SELFIE + GPS), IZIN & LEMBUR
-- =========================================================

CREATE TABLE attendance_logs (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    employee_id         UUID NOT NULL REFERENCES employees(id),
    location_id         UUID NOT NULL REFERENCES factory_locations(id),
    work_date           DATE NOT NULL,
    shift_id            UUID REFERENCES shifts(id),
    log_type            VARCHAR(15) NOT NULL CHECK (log_type IN ('CLOCK_IN', 'CLOCK_OUT')),
    captured_at         TIMESTAMPTZ NOT NULL,
    server_received_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    latitude            NUMERIC(10,7) NOT NULL,
    longitude           NUMERIC(10,7) NOT NULL,
    gps_accuracy_meters NUMERIC(8,2),
    distance_meters     NUMERIC(10,2) NOT NULL,
    is_within_geofence  BOOLEAN NOT NULL,
    is_mock_location    BOOLEAN NOT NULL DEFAULT FALSE,
    selfie_url          TEXT NOT NULL,
    device_id           VARCHAR(150) NOT NULL,
    is_offline_synced   BOOLEAN NOT NULL DEFAULT FALSE,
    verification_status VARCHAR(20) NOT NULL DEFAULT 'VALID' CHECK (verification_status IN ('VALID', 'FLAGGED', 'REJECTED')),
    flag_reasons        JSONB NOT NULL DEFAULT '[]'::jsonb,
    review_notes        TEXT,
    reviewed_by         UUID REFERENCES users(id),
    reviewed_at         TIMESTAMPTZ,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_att_logs_emp_date ON attendance_logs (employee_id, work_date);
CREATE INDEX idx_att_logs_flagged ON attendance_logs (verification_status) WHERE verification_status = 'FLAGGED';

CREATE TABLE daily_attendances (
    id                        UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    employee_id               UUID NOT NULL REFERENCES employees(id),
    work_date                 DATE NOT NULL,
    schedule_id               UUID REFERENCES employee_shift_schedules(id),
    shift_id                  UUID REFERENCES shifts(id),
    clock_in_log_id           UUID REFERENCES attendance_logs(id),
    clock_out_log_id          UUID REFERENCES attendance_logs(id),
    clock_in_at               TIMESTAMPTZ,
    clock_out_at              TIMESTAMPTZ,
    attendance_status         VARCHAR(20) NOT NULL
                              CHECK (attendance_status IN ('PRESENT', 'LATE', 'HALF_DAY', 'ABSENT', 'LEAVE', 'SICK', 'PERMIT', 'OFF', 'INCOMPLETE')),
    has_flagged_logs          BOOLEAN NOT NULL DEFAULT FALSE,
    late_minutes              INT NOT NULL DEFAULT 0,
    early_leave_minutes       INT NOT NULL DEFAULT 0,
    effective_work_minutes    INT NOT NULL DEFAULT 0,
    approved_overtime_minutes INT NOT NULL DEFAULT 0,
    is_locked_for_payroll     BOOLEAN NOT NULL DEFAULT FALSE,
    remarks                   TEXT,
    updated_at                TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (employee_id, work_date)
);

CREATE INDEX idx_daily_att_date_status ON daily_attendances (work_date, attendance_status);

CREATE TABLE attendance_corrections (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    employee_id         UUID NOT NULL REFERENCES employees(id),
    work_date           DATE NOT NULL,
    requested_clock_in  TIMESTAMPTZ,
    requested_clock_out TIMESTAMPTZ,
    reason              TEXT NOT NULL,
    attachment_url      TEXT,
    status              VARCHAR(20) NOT NULL DEFAULT 'PENDING' CHECK (status IN ('PENDING', 'APPROVED', 'REJECTED', 'CANCELLED')),
    approved_by         UUID REFERENCES users(id),
    approved_at         TIMESTAMPTZ,
    rejection_reason    TEXT,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE leave_types (
    id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code                    VARCHAR(20) NOT NULL UNIQUE,
    name                    VARCHAR(100) NOT NULL,
    is_paid                 BOOLEAN NOT NULL DEFAULT TRUE,
    deducts_quota           BOOLEAN NOT NULL DEFAULT FALSE,
    affects_daily_allowance BOOLEAN NOT NULL DEFAULT TRUE,
    requires_attachment     BOOLEAN NOT NULL DEFAULT FALSE,
    max_days_per_year       INT,
    is_active               BOOLEAN NOT NULL DEFAULT TRUE
);

CREATE TABLE leave_balances (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    employee_id     UUID NOT NULL REFERENCES employees(id) ON DELETE CASCADE,
    leave_type_id   UUID NOT NULL REFERENCES leave_types(id),
    year            INT NOT NULL,
    initial_quota   NUMERIC(5,2) NOT NULL DEFAULT 0,
    used_quota      NUMERIC(5,2) NOT NULL DEFAULT 0,
    remaining_quota NUMERIC(5,2) GENERATED ALWAYS AS (initial_quota - used_quota) STORED,
    UNIQUE (employee_id, leave_type_id, year)
);

CREATE TABLE leave_requests (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    employee_id      UUID NOT NULL REFERENCES employees(id),
    leave_type_id    UUID NOT NULL REFERENCES leave_types(id),
    start_date       DATE NOT NULL,
    end_date         DATE NOT NULL,
    total_days       NUMERIC(5,2) NOT NULL,
    reason           TEXT NOT NULL,
    attachment_url   TEXT,
    status           VARCHAR(20) NOT NULL DEFAULT 'PENDING' CHECK (status IN ('PENDING', 'APPROVED', 'REJECTED', 'CANCELLED')),
    approved_by      UUID REFERENCES users(id),
    approved_at      TIMESTAMPTZ,
    rejection_reason TEXT,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK (end_date >= start_date)
);

CREATE TABLE overtime_requests (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    employee_id       UUID NOT NULL REFERENCES employees(id),
    work_date         DATE NOT NULL,
    shift_id          UUID REFERENCES shifts(id),
    start_at          TIMESTAMPTZ NOT NULL,
    end_at            TIMESTAMPTZ NOT NULL,
    planned_minutes   INT NOT NULL,
    actual_minutes    INT,
    approved_minutes  INT,
    overtime_day_type VARCHAR(20) NOT NULL CHECK (overtime_day_type IN ('WORKDAY', 'OFFDAY', 'HOLIDAY')),
    reason            TEXT NOT NULL,
    status            VARCHAR(20) NOT NULL DEFAULT 'PENDING' CHECK (status IN ('PENDING', 'APPROVED', 'REJECTED', 'CANCELLED')),
    approved_by       UUID REFERENCES users(id),
    approved_at       TIMESTAMPTZ,
    rejection_reason  TEXT,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK (end_at > start_at)
);

-- =========================================================
-- MODUL 5: KOMPONEN GAJI, PPH 21, KASBON & PAYROLL RUN
-- =========================================================

CREATE TABLE salary_components (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code         VARCHAR(40) NOT NULL UNIQUE,
    name         VARCHAR(120) NOT NULL,
    category     VARCHAR(25) NOT NULL CHECK (category IN ('EARNING', 'DEDUCTION', 'EMPLOYER_CONTRIBUTION')),
    calc_type    VARCHAR(30) NOT NULL CHECK (calc_type IN ('FIXED', 'DAILY_ATTENDANCE', 'HOURLY', 'SYSTEM_OVERTIME', 'SYSTEM_BPJS', 'SYSTEM_PPH21', 'SYSTEM_LOAN', 'MANUAL')),
    is_taxable   BOOLEAN NOT NULL DEFAULT TRUE,
    is_bpjs_base BOOLEAN NOT NULL DEFAULT FALSE,
    is_prorated  BOOLEAN NOT NULL DEFAULT FALSE,
    sort_order   INT NOT NULL DEFAULT 100,
    is_active    BOOLEAN NOT NULL DEFAULT TRUE
);

CREATE TABLE employee_salary_structures (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    employee_id    UUID NOT NULL REFERENCES employees(id),
    effective_from DATE NOT NULL,
    effective_to   DATE,
    base_salary    NUMERIC(15,2) NOT NULL,
    salary_basis   VARCHAR(20) NOT NULL DEFAULT 'MONTHLY' CHECK (salary_basis IN ('MONTHLY', 'WEEKLY', 'DAILY')),
    pph21_override VARCHAR(30) CHECK (pph21_override IN ('EMPLOYEE_BORNE', 'GROSS_UP')),
    is_active      BOOLEAN NOT NULL DEFAULT TRUE,
    created_by     UUID REFERENCES users(id),
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE employee_salary_items (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    structure_id UUID NOT NULL REFERENCES employee_salary_structures(id) ON DELETE CASCADE,
    component_id UUID NOT NULL REFERENCES salary_components(id),
    amount       NUMERIC(15,2) NOT NULL DEFAULT 0,
    UNIQUE (structure_id, component_id)
);

CREATE TABLE pph21_ter_rates (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    ter_category   CHAR(1) NOT NULL CHECK (ter_category IN ('A', 'B', 'C')),
    min_gross      NUMERIC(15,2) NOT NULL,
    max_gross      NUMERIC(15,2),
    effective_rate NUMERIC(6,4) NOT NULL
);

CREATE TABLE employee_loans (
    id                 UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    employee_id        UUID NOT NULL REFERENCES employees(id),
    loan_date          DATE NOT NULL,
    principal_amount   NUMERIC(15,2) NOT NULL,
    total_installments INT NOT NULL,
    installment_amount NUMERIC(15,2) NOT NULL,
    remaining_balance  NUMERIC(15,2) NOT NULL,
    status             VARCHAR(20) NOT NULL DEFAULT 'ACTIVE' CHECK (status IN ('ACTIVE', 'PAID_OFF', 'CANCELLED')),
    notes              TEXT,
    approved_by        UUID REFERENCES users(id),
    created_at         TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE payroll_periods (
    id                    UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    pay_group_id          UUID NOT NULL REFERENCES pay_groups(id),
    policy_id             UUID NOT NULL REFERENCES payroll_policies(id),
    period_code           VARCHAR(30) NOT NULL,
    name                  VARCHAR(120) NOT NULL,
    period_start_date     DATE NOT NULL,
    period_end_date       DATE NOT NULL,
    attendance_start_date DATE NOT NULL,
    attendance_end_date   DATE NOT NULL,
    payment_date          DATE,
    policy_snapshot       JSONB NOT NULL DEFAULT '{}'::jsonb,
    status                VARCHAR(20) NOT NULL DEFAULT 'DRAFT'
                          CHECK (status IN ('DRAFT', 'CALCULATED', 'APPROVED', 'PAID', 'CLOSED')),
    calculated_at         TIMESTAMPTZ,
    approved_by           UUID REFERENCES users(id),
    approved_at           TIMESTAMPTZ,
    created_at            TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (pay_group_id, period_code)
);

CREATE TABLE payslips (
    id                     UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    payroll_period_id      UUID NOT NULL REFERENCES payroll_periods(id) ON DELETE CASCADE,
    employee_id            UUID NOT NULL REFERENCES employees(id),
    employee_snapshot      JSONB NOT NULL,
    attendance_snapshot    JSONB NOT NULL,
    gross_earnings         NUMERIC(15,2) NOT NULL DEFAULT 0,
    total_deductions       NUMERIC(15,2) NOT NULL DEFAULT 0,
    bpjs_employee_total    NUMERIC(15,2) NOT NULL DEFAULT 0,
    bpjs_company_total     NUMERIC(15,2) NOT NULL DEFAULT 0,
    pph21_scheme_used      VARCHAR(30) NOT NULL CHECK (pph21_scheme_used IN ('EMPLOYEE_BORNE', 'GROSS_UP')),
    pph21_allowance_amount NUMERIC(15,2) NOT NULL DEFAULT 0,
    pph21_amount           NUMERIC(15,2) NOT NULL DEFAULT 0,
    net_pay                NUMERIC(15,2) NOT NULL DEFAULT 0,
    pdf_url                TEXT,
    status                 VARCHAR(20) NOT NULL DEFAULT 'DRAFT' CHECK (status IN ('DRAFT', 'FINAL', 'PAID')),
    created_at             TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (payroll_period_id, employee_id)
);

CREATE TABLE payslip_items (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    payslip_id     UUID NOT NULL REFERENCES payslips(id) ON DELETE CASCADE,
    component_id   UUID REFERENCES salary_components(id),
    component_code VARCHAR(40) NOT NULL,
    component_name VARCHAR(120) NOT NULL,
    category       VARCHAR(25) NOT NULL CHECK (category IN ('EARNING', 'DEDUCTION', 'EMPLOYER_CONTRIBUTION')),
    quantity       NUMERIC(10,2) NOT NULL DEFAULT 1,
    rate           NUMERIC(15,2) NOT NULL DEFAULT 0,
    amount         NUMERIC(15,2) NOT NULL,
    notes          TEXT
);

CREATE TABLE loan_installments (
    id                 UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    loan_id            UUID NOT NULL REFERENCES employee_loans(id),
    payslip_id         UUID NOT NULL REFERENCES payslips(id) ON DELETE CASCADE,
    installment_number INT NOT NULL,
    amount_paid        NUMERIC(15,2) NOT NULL,
    paid_at            TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- =========================================================
-- MODUL 6: AUDIT TRAIL
-- =========================================================

CREATE TABLE audit_logs (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    actor_user_id UUID REFERENCES users(id),
    action        VARCHAR(80) NOT NULL,
    entity_type   VARCHAR(80) NOT NULL,
    entity_id     UUID,
    old_values    JSONB,
    new_values    JSONB,
    ip_address    INET,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_audit_entity ON audit_logs (entity_type, entity_id, created_at DESC);
