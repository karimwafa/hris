--
-- PostgreSQL database dump
--

\restrict 466aotRfTbVgA63yj32Og3nkP3vOhFZJi9A0zAXrcUyOWCDolTpN0XlzpoGJMkd

-- Dumped from database version 18.7
-- Dumped by pg_dump version 18.7

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET transaction_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

ALTER TABLE IF EXISTS ONLY public.shift_swap_requests DROP CONSTRAINT IF EXISTS shift_swap_requests_target_shift_id_fkey;
ALTER TABLE IF EXISTS ONLY public.shift_swap_requests DROP CONSTRAINT IF EXISTS shift_swap_requests_target_employee_id_fkey;
ALTER TABLE IF EXISTS ONLY public.shift_swap_requests DROP CONSTRAINT IF EXISTS shift_swap_requests_requester_shift_id_fkey;
ALTER TABLE IF EXISTS ONLY public.shift_swap_requests DROP CONSTRAINT IF EXISTS shift_swap_requests_requester_employee_id_fkey;
ALTER TABLE IF EXISTS ONLY public.shift_swap_requests DROP CONSTRAINT IF EXISTS shift_swap_requests_approved_by_fkey;
ALTER TABLE IF EXISTS ONLY public.payslips DROP CONSTRAINT IF EXISTS payslips_payroll_period_id_fkey;
ALTER TABLE IF EXISTS ONLY public.payslips DROP CONSTRAINT IF EXISTS payslips_employee_id_fkey;
ALTER TABLE IF EXISTS ONLY public.payslip_items DROP CONSTRAINT IF EXISTS payslip_items_payslip_id_fkey;
ALTER TABLE IF EXISTS ONLY public.payslip_items DROP CONSTRAINT IF EXISTS payslip_items_component_id_fkey;
ALTER TABLE IF EXISTS ONLY public.payroll_periods DROP CONSTRAINT IF EXISTS payroll_periods_policy_id_fkey;
ALTER TABLE IF EXISTS ONLY public.payroll_periods DROP CONSTRAINT IF EXISTS payroll_periods_pay_group_id_fkey;
ALTER TABLE IF EXISTS ONLY public.payroll_periods DROP CONSTRAINT IF EXISTS payroll_periods_approved_by_fkey;
ALTER TABLE IF EXISTS ONLY public.pay_groups DROP CONSTRAINT IF EXISTS pay_groups_default_policy_id_fkey;
ALTER TABLE IF EXISTS ONLY public.overtime_rule_tiers DROP CONSTRAINT IF EXISTS overtime_rule_tiers_policy_id_fkey;
ALTER TABLE IF EXISTS ONLY public.overtime_requests DROP CONSTRAINT IF EXISTS overtime_requests_shift_id_fkey;
ALTER TABLE IF EXISTS ONLY public.overtime_requests DROP CONSTRAINT IF EXISTS overtime_requests_employee_id_fkey;
ALTER TABLE IF EXISTS ONLY public.overtime_requests DROP CONSTRAINT IF EXISTS overtime_requests_approved_by_fkey;
ALTER TABLE IF EXISTS ONLY public.loan_installments DROP CONSTRAINT IF EXISTS loan_installments_payslip_id_fkey;
ALTER TABLE IF EXISTS ONLY public.loan_installments DROP CONSTRAINT IF EXISTS loan_installments_loan_id_fkey;
ALTER TABLE IF EXISTS ONLY public.leave_requests DROP CONSTRAINT IF EXISTS leave_requests_leave_type_id_fkey;
ALTER TABLE IF EXISTS ONLY public.leave_requests DROP CONSTRAINT IF EXISTS leave_requests_employee_id_fkey;
ALTER TABLE IF EXISTS ONLY public.leave_requests DROP CONSTRAINT IF EXISTS leave_requests_approved_by_fkey;
ALTER TABLE IF EXISTS ONLY public.leave_balances DROP CONSTRAINT IF EXISTS leave_balances_leave_type_id_fkey;
ALTER TABLE IF EXISTS ONLY public.leave_balances DROP CONSTRAINT IF EXISTS leave_balances_employee_id_fkey;
ALTER TABLE IF EXISTS ONLY public.late_penalty_rules DROP CONSTRAINT IF EXISTS late_penalty_rules_policy_id_fkey;
ALTER TABLE IF EXISTS ONLY public.employees DROP CONSTRAINT IF EXISTS employees_user_id_fkey;
ALTER TABLE IF EXISTS ONLY public.employees DROP CONSTRAINT IF EXISTS employees_supervisor_id_fkey;
ALTER TABLE IF EXISTS ONLY public.employees DROP CONSTRAINT IF EXISTS employees_position_id_fkey;
ALTER TABLE IF EXISTS ONLY public.employees DROP CONSTRAINT IF EXISTS employees_pay_group_id_fkey;
ALTER TABLE IF EXISTS ONLY public.employees DROP CONSTRAINT IF EXISTS employees_department_id_fkey;
ALTER TABLE IF EXISTS ONLY public.employees DROP CONSTRAINT IF EXISTS employees_default_location_id_fkey;
ALTER TABLE IF EXISTS ONLY public.employee_shift_schedules DROP CONSTRAINT IF EXISTS employee_shift_schedules_shift_id_fkey;
ALTER TABLE IF EXISTS ONLY public.employee_shift_schedules DROP CONSTRAINT IF EXISTS employee_shift_schedules_employee_id_fkey;
ALTER TABLE IF EXISTS ONLY public.employee_shift_schedules DROP CONSTRAINT IF EXISTS employee_shift_schedules_created_by_fkey;
ALTER TABLE IF EXISTS ONLY public.employee_salary_structures DROP CONSTRAINT IF EXISTS employee_salary_structures_employee_id_fkey;
ALTER TABLE IF EXISTS ONLY public.employee_salary_structures DROP CONSTRAINT IF EXISTS employee_salary_structures_created_by_fkey;
ALTER TABLE IF EXISTS ONLY public.employee_salary_items DROP CONSTRAINT IF EXISTS employee_salary_items_structure_id_fkey;
ALTER TABLE IF EXISTS ONLY public.employee_salary_items DROP CONSTRAINT IF EXISTS employee_salary_items_component_id_fkey;
ALTER TABLE IF EXISTS ONLY public.employee_loans DROP CONSTRAINT IF EXISTS employee_loans_employee_id_fkey;
ALTER TABLE IF EXISTS ONLY public.employee_loans DROP CONSTRAINT IF EXISTS employee_loans_approved_by_fkey;
ALTER TABLE IF EXISTS ONLY public.daily_attendances DROP CONSTRAINT IF EXISTS daily_attendances_shift_id_fkey;
ALTER TABLE IF EXISTS ONLY public.daily_attendances DROP CONSTRAINT IF EXISTS daily_attendances_schedule_id_fkey;
ALTER TABLE IF EXISTS ONLY public.daily_attendances DROP CONSTRAINT IF EXISTS daily_attendances_employee_id_fkey;
ALTER TABLE IF EXISTS ONLY public.daily_attendances DROP CONSTRAINT IF EXISTS daily_attendances_clock_out_log_id_fkey;
ALTER TABLE IF EXISTS ONLY public.daily_attendances DROP CONSTRAINT IF EXISTS daily_attendances_clock_in_log_id_fkey;
ALTER TABLE IF EXISTS ONLY public.audit_logs DROP CONSTRAINT IF EXISTS audit_logs_actor_user_id_fkey;
ALTER TABLE IF EXISTS ONLY public.attendance_logs DROP CONSTRAINT IF EXISTS attendance_logs_shift_id_fkey;
ALTER TABLE IF EXISTS ONLY public.attendance_logs DROP CONSTRAINT IF EXISTS attendance_logs_reviewed_by_fkey;
ALTER TABLE IF EXISTS ONLY public.attendance_logs DROP CONSTRAINT IF EXISTS attendance_logs_location_id_fkey;
ALTER TABLE IF EXISTS ONLY public.attendance_logs DROP CONSTRAINT IF EXISTS attendance_logs_employee_id_fkey;
ALTER TABLE IF EXISTS ONLY public.attendance_corrections DROP CONSTRAINT IF EXISTS attendance_corrections_employee_id_fkey;
ALTER TABLE IF EXISTS ONLY public.attendance_corrections DROP CONSTRAINT IF EXISTS attendance_corrections_approved_by_fkey;
DROP INDEX IF EXISTS public.idx_sched_emp_date;
DROP INDEX IF EXISTS public.idx_daily_att_date_status;
DROP INDEX IF EXISTS public.idx_audit_entity;
DROP INDEX IF EXISTS public.idx_att_logs_flagged;
DROP INDEX IF EXISTS public.idx_att_logs_emp_date;
ALTER TABLE IF EXISTS ONLY public.work_calendars DROP CONSTRAINT IF EXISTS work_calendars_pkey;
ALTER TABLE IF EXISTS ONLY public.users DROP CONSTRAINT IF EXISTS users_username_key;
ALTER TABLE IF EXISTS ONLY public.users DROP CONSTRAINT IF EXISTS users_pkey;
ALTER TABLE IF EXISTS ONLY public.users DROP CONSTRAINT IF EXISTS users_email_key;
ALTER TABLE IF EXISTS ONLY public.shifts DROP CONSTRAINT IF EXISTS shifts_pkey;
ALTER TABLE IF EXISTS ONLY public.shifts DROP CONSTRAINT IF EXISTS shifts_code_key;
ALTER TABLE IF EXISTS ONLY public.shift_swap_requests DROP CONSTRAINT IF EXISTS shift_swap_requests_pkey;
ALTER TABLE IF EXISTS ONLY public.salary_components DROP CONSTRAINT IF EXISTS salary_components_pkey;
ALTER TABLE IF EXISTS ONLY public.salary_components DROP CONSTRAINT IF EXISTS salary_components_code_key;
ALTER TABLE IF EXISTS ONLY public.pph21_ter_rates DROP CONSTRAINT IF EXISTS pph21_ter_rates_pkey;
ALTER TABLE IF EXISTS ONLY public.positions DROP CONSTRAINT IF EXISTS positions_pkey;
ALTER TABLE IF EXISTS ONLY public.positions DROP CONSTRAINT IF EXISTS positions_code_key;
ALTER TABLE IF EXISTS ONLY public.payslips DROP CONSTRAINT IF EXISTS payslips_pkey;
ALTER TABLE IF EXISTS ONLY public.payslips DROP CONSTRAINT IF EXISTS payslips_payroll_period_id_employee_id_key;
ALTER TABLE IF EXISTS ONLY public.payslip_items DROP CONSTRAINT IF EXISTS payslip_items_pkey;
ALTER TABLE IF EXISTS ONLY public.payroll_policies DROP CONSTRAINT IF EXISTS payroll_policies_pkey;
ALTER TABLE IF EXISTS ONLY public.payroll_policies DROP CONSTRAINT IF EXISTS payroll_policies_code_key;
ALTER TABLE IF EXISTS ONLY public.payroll_periods DROP CONSTRAINT IF EXISTS payroll_periods_pkey;
ALTER TABLE IF EXISTS ONLY public.payroll_periods DROP CONSTRAINT IF EXISTS payroll_periods_pay_group_id_period_code_key;
ALTER TABLE IF EXISTS ONLY public.pay_groups DROP CONSTRAINT IF EXISTS pay_groups_pkey;
ALTER TABLE IF EXISTS ONLY public.pay_groups DROP CONSTRAINT IF EXISTS pay_groups_code_key;
ALTER TABLE IF EXISTS ONLY public.overtime_rule_tiers DROP CONSTRAINT IF EXISTS overtime_rule_tiers_policy_id_day_type_from_hour_key;
ALTER TABLE IF EXISTS ONLY public.overtime_rule_tiers DROP CONSTRAINT IF EXISTS overtime_rule_tiers_pkey;
ALTER TABLE IF EXISTS ONLY public.overtime_requests DROP CONSTRAINT IF EXISTS overtime_requests_pkey;
ALTER TABLE IF EXISTS ONLY public.loan_installments DROP CONSTRAINT IF EXISTS loan_installments_pkey;
ALTER TABLE IF EXISTS ONLY public.leave_types DROP CONSTRAINT IF EXISTS leave_types_pkey;
ALTER TABLE IF EXISTS ONLY public.leave_types DROP CONSTRAINT IF EXISTS leave_types_code_key;
ALTER TABLE IF EXISTS ONLY public.leave_requests DROP CONSTRAINT IF EXISTS leave_requests_pkey;
ALTER TABLE IF EXISTS ONLY public.leave_balances DROP CONSTRAINT IF EXISTS leave_balances_pkey;
ALTER TABLE IF EXISTS ONLY public.leave_balances DROP CONSTRAINT IF EXISTS leave_balances_employee_id_leave_type_id_year_key;
ALTER TABLE IF EXISTS ONLY public.late_penalty_rules DROP CONSTRAINT IF EXISTS late_penalty_rules_pkey;
ALTER TABLE IF EXISTS ONLY public.factory_locations DROP CONSTRAINT IF EXISTS factory_locations_pkey;
ALTER TABLE IF EXISTS ONLY public.factory_locations DROP CONSTRAINT IF EXISTS factory_locations_code_key;
ALTER TABLE IF EXISTS ONLY public.employees DROP CONSTRAINT IF EXISTS employees_user_id_key;
ALTER TABLE IF EXISTS ONLY public.employees DROP CONSTRAINT IF EXISTS employees_pkey;
ALTER TABLE IF EXISTS ONLY public.employees DROP CONSTRAINT IF EXISTS employees_employee_no_key;
ALTER TABLE IF EXISTS ONLY public.employee_shift_schedules DROP CONSTRAINT IF EXISTS employee_shift_schedules_pkey;
ALTER TABLE IF EXISTS ONLY public.employee_shift_schedules DROP CONSTRAINT IF EXISTS employee_shift_schedules_employee_id_work_date_key;
ALTER TABLE IF EXISTS ONLY public.employee_salary_structures DROP CONSTRAINT IF EXISTS employee_salary_structures_pkey;
ALTER TABLE IF EXISTS ONLY public.employee_salary_items DROP CONSTRAINT IF EXISTS employee_salary_items_structure_id_component_id_key;
ALTER TABLE IF EXISTS ONLY public.employee_salary_items DROP CONSTRAINT IF EXISTS employee_salary_items_pkey;
ALTER TABLE IF EXISTS ONLY public.employee_loans DROP CONSTRAINT IF EXISTS employee_loans_pkey;
ALTER TABLE IF EXISTS ONLY public.departments DROP CONSTRAINT IF EXISTS departments_pkey;
ALTER TABLE IF EXISTS ONLY public.departments DROP CONSTRAINT IF EXISTS departments_code_key;
ALTER TABLE IF EXISTS ONLY public.daily_attendances DROP CONSTRAINT IF EXISTS daily_attendances_pkey;
ALTER TABLE IF EXISTS ONLY public.daily_attendances DROP CONSTRAINT IF EXISTS daily_attendances_employee_id_work_date_key;
ALTER TABLE IF EXISTS ONLY public.audit_logs DROP CONSTRAINT IF EXISTS audit_logs_pkey;
ALTER TABLE IF EXISTS ONLY public.attendance_logs DROP CONSTRAINT IF EXISTS attendance_logs_pkey;
ALTER TABLE IF EXISTS ONLY public.attendance_corrections DROP CONSTRAINT IF EXISTS attendance_corrections_pkey;
DROP TABLE IF EXISTS public.work_calendars;
DROP TABLE IF EXISTS public.users;
DROP TABLE IF EXISTS public.shifts;
DROP TABLE IF EXISTS public.shift_swap_requests;
DROP TABLE IF EXISTS public.salary_components;
DROP TABLE IF EXISTS public.pph21_ter_rates;
DROP TABLE IF EXISTS public.positions;
DROP TABLE IF EXISTS public.payslips;
DROP TABLE IF EXISTS public.payslip_items;
DROP TABLE IF EXISTS public.payroll_policies;
DROP TABLE IF EXISTS public.payroll_periods;
DROP TABLE IF EXISTS public.pay_groups;
DROP TABLE IF EXISTS public.overtime_rule_tiers;
DROP TABLE IF EXISTS public.overtime_requests;
DROP TABLE IF EXISTS public.loan_installments;
DROP TABLE IF EXISTS public.leave_types;
DROP TABLE IF EXISTS public.leave_requests;
DROP TABLE IF EXISTS public.leave_balances;
DROP TABLE IF EXISTS public.late_penalty_rules;
DROP TABLE IF EXISTS public.factory_locations;
DROP TABLE IF EXISTS public.employees;
DROP TABLE IF EXISTS public.employee_shift_schedules;
DROP TABLE IF EXISTS public.employee_salary_structures;
DROP TABLE IF EXISTS public.employee_salary_items;
DROP TABLE IF EXISTS public.employee_loans;
DROP TABLE IF EXISTS public.departments;
DROP TABLE IF EXISTS public.daily_attendances;
DROP TABLE IF EXISTS public.audit_logs;
DROP TABLE IF EXISTS public.attendance_logs;
DROP TABLE IF EXISTS public.attendance_corrections;
SET default_tablespace = '';

SET default_table_access_method = heap;

--
-- Name: attendance_corrections; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.attendance_corrections (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    employee_id uuid NOT NULL,
    work_date date NOT NULL,
    requested_clock_in timestamp with time zone,
    requested_clock_out timestamp with time zone,
    reason text NOT NULL,
    attachment_url text,
    status character varying(20) DEFAULT 'PENDING'::character varying NOT NULL,
    approved_by uuid,
    approved_at timestamp with time zone,
    rejection_reason text,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT attendance_corrections_status_check CHECK (((status)::text = ANY ((ARRAY['PENDING'::character varying, 'APPROVED'::character varying, 'REJECTED'::character varying, 'CANCELLED'::character varying])::text[])))
);


--
-- Name: attendance_logs; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.attendance_logs (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    employee_id uuid NOT NULL,
    location_id uuid NOT NULL,
    work_date date NOT NULL,
    shift_id uuid,
    log_type character varying(15) NOT NULL,
    captured_at timestamp with time zone NOT NULL,
    server_received_at timestamp with time zone DEFAULT now() NOT NULL,
    latitude numeric(10,7) NOT NULL,
    longitude numeric(10,7) NOT NULL,
    gps_accuracy_meters numeric(8,2),
    distance_meters numeric(10,2) NOT NULL,
    is_within_geofence boolean NOT NULL,
    is_mock_location boolean DEFAULT false NOT NULL,
    selfie_url text NOT NULL,
    device_id character varying(150) NOT NULL,
    is_offline_synced boolean DEFAULT false NOT NULL,
    verification_status character varying(20) DEFAULT 'VALID'::character varying NOT NULL,
    flag_reasons jsonb DEFAULT '[]'::jsonb NOT NULL,
    review_notes text,
    reviewed_by uuid,
    reviewed_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT attendance_logs_log_type_check CHECK (((log_type)::text = ANY ((ARRAY['CLOCK_IN'::character varying, 'CLOCK_OUT'::character varying])::text[]))),
    CONSTRAINT attendance_logs_verification_status_check CHECK (((verification_status)::text = ANY ((ARRAY['VALID'::character varying, 'FLAGGED'::character varying, 'REJECTED'::character varying])::text[])))
);


--
-- Name: audit_logs; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.audit_logs (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    actor_user_id uuid,
    action character varying(80) NOT NULL,
    entity_type character varying(80) NOT NULL,
    entity_id uuid,
    old_values jsonb,
    new_values jsonb,
    ip_address inet,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: daily_attendances; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.daily_attendances (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    employee_id uuid NOT NULL,
    work_date date NOT NULL,
    schedule_id uuid,
    shift_id uuid,
    clock_in_log_id uuid,
    clock_out_log_id uuid,
    clock_in_at timestamp with time zone,
    clock_out_at timestamp with time zone,
    attendance_status character varying(20) NOT NULL,
    has_flagged_logs boolean DEFAULT false NOT NULL,
    late_minutes integer DEFAULT 0 NOT NULL,
    early_leave_minutes integer DEFAULT 0 NOT NULL,
    effective_work_minutes integer DEFAULT 0 NOT NULL,
    approved_overtime_minutes integer DEFAULT 0 NOT NULL,
    is_locked_for_payroll boolean DEFAULT false NOT NULL,
    remarks text,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT daily_attendances_attendance_status_check CHECK (((attendance_status)::text = ANY ((ARRAY['PRESENT'::character varying, 'LATE'::character varying, 'HALF_DAY'::character varying, 'ABSENT'::character varying, 'LEAVE'::character varying, 'SICK'::character varying, 'PERMIT'::character varying, 'OFF'::character varying, 'INCOMPLETE'::character varying])::text[])))
);


--
-- Name: departments; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.departments (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    code character varying(30) NOT NULL,
    name character varying(100) NOT NULL,
    is_active boolean DEFAULT true NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: employee_loans; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.employee_loans (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    employee_id uuid NOT NULL,
    loan_date date NOT NULL,
    principal_amount numeric(15,2) NOT NULL,
    total_installments integer NOT NULL,
    installment_amount numeric(15,2) NOT NULL,
    remaining_balance numeric(15,2) NOT NULL,
    status character varying(20) DEFAULT 'ACTIVE'::character varying NOT NULL,
    notes text,
    approved_by uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT employee_loans_status_check CHECK (((status)::text = ANY ((ARRAY['ACTIVE'::character varying, 'PAID_OFF'::character varying, 'CANCELLED'::character varying])::text[])))
);


--
-- Name: employee_salary_items; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.employee_salary_items (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    structure_id uuid NOT NULL,
    component_id uuid NOT NULL,
    amount numeric(15,2) DEFAULT 0 NOT NULL
);


--
-- Name: employee_salary_structures; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.employee_salary_structures (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    employee_id uuid NOT NULL,
    effective_from date NOT NULL,
    effective_to date,
    base_salary numeric(15,2) NOT NULL,
    salary_basis character varying(20) DEFAULT 'MONTHLY'::character varying NOT NULL,
    pph21_override character varying(30),
    is_active boolean DEFAULT true NOT NULL,
    created_by uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT employee_salary_structures_pph21_override_check CHECK (((pph21_override)::text = ANY ((ARRAY['EMPLOYEE_BORNE'::character varying, 'GROSS_UP'::character varying])::text[]))),
    CONSTRAINT employee_salary_structures_salary_basis_check CHECK (((salary_basis)::text = ANY ((ARRAY['MONTHLY'::character varying, 'WEEKLY'::character varying, 'DAILY'::character varying])::text[])))
);


--
-- Name: employee_shift_schedules; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.employee_shift_schedules (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    employee_id uuid NOT NULL,
    work_date date NOT NULL,
    shift_id uuid,
    is_day_off boolean DEFAULT false NOT NULL,
    source character varying(20) DEFAULT 'MANUAL'::character varying NOT NULL,
    notes text,
    created_by uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT employee_shift_schedules_source_check CHECK (((source)::text = ANY ((ARRAY['PATTERN'::character varying, 'MANUAL'::character varying, 'SWAP'::character varying])::text[])))
);


--
-- Name: employees; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.employees (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    user_id uuid,
    employee_no character varying(40) NOT NULL,
    full_name character varying(150) NOT NULL,
    national_id_number character varying(32),
    npwp character varying(32),
    ptkp_status character varying(10) DEFAULT 'TK/0'::character varying NOT NULL,
    phone character varying(30),
    department_id uuid,
    position_id uuid,
    supervisor_id uuid,
    default_location_id uuid NOT NULL,
    pay_group_id uuid NOT NULL,
    employment_type character varying(20) NOT NULL,
    employment_status character varying(20) DEFAULT 'ACTIVE'::character varying NOT NULL,
    hire_date date NOT NULL,
    resign_date date,
    bpjs_kes_number character varying(40),
    bpjs_tk_number character varying(40),
    bpjs_kes_active boolean DEFAULT true NOT NULL,
    bpjs_tk_active boolean DEFAULT true NOT NULL,
    bank_name character varying(80),
    bank_account_number character varying(50),
    bank_account_holder character varying(150),
    face_reference_url text,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT employees_employment_status_check CHECK (((employment_status)::text = ANY ((ARRAY['ACTIVE'::character varying, 'RESIGNED'::character varying, 'TERMINATED'::character varying])::text[]))),
    CONSTRAINT employees_employment_type_check CHECK (((employment_type)::text = ANY ((ARRAY['PKWTT'::character varying, 'PKWT'::character varying, 'DAILY'::character varying, 'PROBATION'::character varying])::text[]))),
    CONSTRAINT employees_ptkp_status_check CHECK (((ptkp_status)::text = ANY ((ARRAY['TK/0'::character varying, 'TK/1'::character varying, 'TK/2'::character varying, 'TK/3'::character varying, 'K/0'::character varying, 'K/1'::character varying, 'K/2'::character varying, 'K/3'::character varying])::text[])))
);


--
-- Name: factory_locations; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.factory_locations (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    code character varying(30) NOT NULL,
    name character varying(120) NOT NULL,
    address text,
    latitude numeric(10,7) NOT NULL,
    longitude numeric(10,7) NOT NULL,
    allowed_radius_meters integer DEFAULT 100 NOT NULL,
    max_gps_accuracy_meters integer DEFAULT 50 NOT NULL,
    timezone character varying(50) DEFAULT 'Asia/Jakarta'::character varying NOT NULL,
    is_active boolean DEFAULT true NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: late_penalty_rules; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.late_penalty_rules (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    policy_id uuid NOT NULL,
    rule_target character varying(20) DEFAULT 'LATE'::character varying NOT NULL,
    calc_mode character varying(30) NOT NULL,
    min_minutes integer DEFAULT 1 NOT NULL,
    max_minutes integer,
    block_minutes integer DEFAULT 1,
    penalty_amount numeric(15,2) DEFAULT 0 NOT NULL,
    forfeit_component_code character varying(40),
    is_active boolean DEFAULT true NOT NULL,
    CONSTRAINT late_penalty_rules_calc_mode_check CHECK (((calc_mode)::text = ANY ((ARRAY['PER_MINUTE_FIXED'::character varying, 'PER_BLOCK_FIXED'::character varying, 'TIER_FLAT'::character varying, 'SALARY_DIVISOR_MINUTE'::character varying, 'FORFEIT_ALLOWANCE'::character varying])::text[]))),
    CONSTRAINT late_penalty_rules_rule_target_check CHECK (((rule_target)::text = ANY ((ARRAY['LATE'::character varying, 'EARLY_LEAVE'::character varying])::text[])))
);


--
-- Name: leave_balances; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.leave_balances (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    employee_id uuid NOT NULL,
    leave_type_id uuid NOT NULL,
    year integer NOT NULL,
    initial_quota numeric(5,2) DEFAULT 0 NOT NULL,
    used_quota numeric(5,2) DEFAULT 0 NOT NULL,
    remaining_quota numeric(5,2) GENERATED ALWAYS AS ((initial_quota - used_quota)) STORED
);


--
-- Name: leave_requests; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.leave_requests (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    employee_id uuid NOT NULL,
    leave_type_id uuid NOT NULL,
    start_date date NOT NULL,
    end_date date NOT NULL,
    total_days numeric(5,2) NOT NULL,
    reason text NOT NULL,
    attachment_url text,
    status character varying(20) DEFAULT 'PENDING'::character varying NOT NULL,
    approved_by uuid,
    approved_at timestamp with time zone,
    rejection_reason text,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT leave_requests_check CHECK ((end_date >= start_date)),
    CONSTRAINT leave_requests_status_check CHECK (((status)::text = ANY ((ARRAY['PENDING'::character varying, 'APPROVED'::character varying, 'REJECTED'::character varying, 'CANCELLED'::character varying])::text[])))
);


--
-- Name: leave_types; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.leave_types (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    code character varying(20) NOT NULL,
    name character varying(100) NOT NULL,
    is_paid boolean DEFAULT true NOT NULL,
    deducts_quota boolean DEFAULT false NOT NULL,
    affects_daily_allowance boolean DEFAULT true NOT NULL,
    requires_attachment boolean DEFAULT false NOT NULL,
    max_days_per_year integer,
    is_active boolean DEFAULT true NOT NULL
);


--
-- Name: loan_installments; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.loan_installments (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    loan_id uuid NOT NULL,
    payslip_id uuid NOT NULL,
    installment_number integer NOT NULL,
    amount_paid numeric(15,2) NOT NULL,
    paid_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: overtime_requests; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.overtime_requests (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    employee_id uuid NOT NULL,
    work_date date NOT NULL,
    shift_id uuid,
    start_at timestamp with time zone NOT NULL,
    end_at timestamp with time zone NOT NULL,
    planned_minutes integer NOT NULL,
    actual_minutes integer,
    approved_minutes integer,
    overtime_day_type character varying(20) NOT NULL,
    reason text NOT NULL,
    status character varying(20) DEFAULT 'PENDING'::character varying NOT NULL,
    approved_by uuid,
    approved_at timestamp with time zone,
    rejection_reason text,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT overtime_requests_check CHECK ((end_at > start_at)),
    CONSTRAINT overtime_requests_overtime_day_type_check CHECK (((overtime_day_type)::text = ANY ((ARRAY['WORKDAY'::character varying, 'OFFDAY'::character varying, 'HOLIDAY'::character varying])::text[]))),
    CONSTRAINT overtime_requests_status_check CHECK (((status)::text = ANY ((ARRAY['PENDING'::character varying, 'APPROVED'::character varying, 'REJECTED'::character varying, 'CANCELLED'::character varying])::text[])))
);


--
-- Name: overtime_rule_tiers; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.overtime_rule_tiers (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    policy_id uuid NOT NULL,
    day_type character varying(20) NOT NULL,
    from_hour numeric(5,2) NOT NULL,
    to_hour numeric(5,2),
    multiplier numeric(5,2) NOT NULL,
    CONSTRAINT overtime_rule_tiers_day_type_check CHECK (((day_type)::text = ANY ((ARRAY['WORKDAY'::character varying, 'OFFDAY'::character varying, 'HOLIDAY'::character varying])::text[])))
);


--
-- Name: pay_groups; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.pay_groups (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    code character varying(30) NOT NULL,
    name character varying(120) NOT NULL,
    pay_frequency character varying(20) NOT NULL,
    cutoff_start_day integer,
    cutoff_end_day integer,
    weekly_cutoff_day integer,
    payment_day_offset integer DEFAULT 5 NOT NULL,
    default_policy_id uuid NOT NULL,
    is_active boolean DEFAULT true NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT pay_groups_pay_frequency_check CHECK (((pay_frequency)::text = ANY ((ARRAY['MONTHLY'::character varying, 'BIWEEKLY'::character varying, 'WEEKLY'::character varying, 'DAILY'::character varying])::text[])))
);


--
-- Name: payroll_periods; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.payroll_periods (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    pay_group_id uuid NOT NULL,
    policy_id uuid NOT NULL,
    period_code character varying(30) NOT NULL,
    name character varying(120) NOT NULL,
    period_start_date date NOT NULL,
    period_end_date date NOT NULL,
    attendance_start_date date NOT NULL,
    attendance_end_date date NOT NULL,
    payment_date date,
    policy_snapshot jsonb DEFAULT '{}'::jsonb NOT NULL,
    status character varying(20) DEFAULT 'DRAFT'::character varying NOT NULL,
    calculated_at timestamp with time zone,
    approved_by uuid,
    approved_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT payroll_periods_status_check CHECK (((status)::text = ANY ((ARRAY['DRAFT'::character varying, 'CALCULATED'::character varying, 'APPROVED'::character varying, 'PAID'::character varying, 'CLOSED'::character varying])::text[])))
);


--
-- Name: payroll_policies; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.payroll_policies (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    code character varying(40) NOT NULL,
    name character varying(120) NOT NULL,
    effective_from date NOT NULL,
    overtime_calc_method character varying(30) DEFAULT 'KEPMENAKER_173'::character varying NOT NULL,
    overtime_salary_basis character varying(30) DEFAULT 'BASE_PLUS_FIXED'::character varying NOT NULL,
    overtime_custom_divisor numeric(10,2) DEFAULT 173,
    fixed_overtime_hourly_rate numeric(15,2) DEFAULT 0,
    overtime_rounding_mode character varying(30) DEFAULT 'FLOOR_30_MIN'::character varying NOT NULL,
    overtime_min_minutes integer DEFAULT 30 NOT NULL,
    absent_deduction_method character varying(30) DEFAULT 'DIVISOR_FIXED'::character varying NOT NULL,
    absent_deduction_divisor integer DEFAULT 21 NOT NULL,
    absent_fixed_amount numeric(15,2) DEFAULT 0 NOT NULL,
    prorate_method character varying(30) DEFAULT 'ACTUAL_WORKDAYS'::character varying NOT NULL,
    bpjs_kes_enabled boolean DEFAULT true NOT NULL,
    bpjs_kes_emp_rate numeric(6,4) DEFAULT 0.0100 NOT NULL,
    bpjs_kes_comp_rate numeric(6,4) DEFAULT 0.0400 NOT NULL,
    bpjs_kes_salary_cap numeric(15,2) DEFAULT 12000000 NOT NULL,
    bpjs_tk_enabled boolean DEFAULT true NOT NULL,
    bpjs_jht_emp_rate numeric(6,4) DEFAULT 0.0200 NOT NULL,
    bpjs_jht_comp_rate numeric(6,4) DEFAULT 0.0370 NOT NULL,
    bpjs_jp_emp_rate numeric(6,4) DEFAULT 0.0100 NOT NULL,
    bpjs_jp_comp_rate numeric(6,4) DEFAULT 0.0200 NOT NULL,
    bpjs_jp_salary_cap numeric(15,2) DEFAULT 10547400 NOT NULL,
    bpjs_jkk_comp_rate numeric(6,4) DEFAULT 0.0089 NOT NULL,
    bpjs_jkm_comp_rate numeric(6,4) DEFAULT 0.0030 NOT NULL,
    pph21_enabled boolean DEFAULT true NOT NULL,
    pph21_scheme character varying(30) DEFAULT 'EMPLOYEE_BORNE'::character varying NOT NULL,
    pph21_use_ter boolean DEFAULT true NOT NULL,
    is_active boolean DEFAULT true NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT payroll_policies_absent_deduction_method_check CHECK (((absent_deduction_method)::text = ANY ((ARRAY['NONE'::character varying, 'DIVISOR_FIXED'::character varying, 'ACTUAL_WORKDAYS'::character varying, 'FIXED_AMOUNT'::character varying])::text[]))),
    CONSTRAINT payroll_policies_overtime_calc_method_check CHECK (((overtime_calc_method)::text = ANY ((ARRAY['KEPMENAKER_173'::character varying, 'CUSTOM_DIVISOR'::character varying, 'FIXED_HOURLY'::character varying])::text[]))),
    CONSTRAINT payroll_policies_overtime_rounding_mode_check CHECK (((overtime_rounding_mode)::text = ANY ((ARRAY['EXACT_MINUTE'::character varying, 'FLOOR_15_MIN'::character varying, 'FLOOR_30_MIN'::character varying, 'ROUND_30_MIN'::character varying])::text[]))),
    CONSTRAINT payroll_policies_overtime_salary_basis_check CHECK (((overtime_salary_basis)::text = ANY ((ARRAY['BASE_ONLY'::character varying, 'BASE_PLUS_FIXED'::character varying])::text[]))),
    CONSTRAINT payroll_policies_pph21_scheme_check CHECK (((pph21_scheme)::text = ANY ((ARRAY['EMPLOYEE_BORNE'::character varying, 'GROSS_UP'::character varying])::text[]))),
    CONSTRAINT payroll_policies_prorate_method_check CHECK (((prorate_method)::text = ANY ((ARRAY['ACTUAL_WORKDAYS'::character varying, 'CALENDAR_DAYS'::character varying, 'FIXED_25'::character varying, 'FIXED_30'::character varying])::text[])))
);


--
-- Name: payslip_items; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.payslip_items (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    payslip_id uuid NOT NULL,
    component_id uuid,
    component_code character varying(40) NOT NULL,
    component_name character varying(120) NOT NULL,
    category character varying(25) NOT NULL,
    quantity numeric(10,2) DEFAULT 1 NOT NULL,
    rate numeric(15,2) DEFAULT 0 NOT NULL,
    amount numeric(15,2) NOT NULL,
    notes text,
    CONSTRAINT payslip_items_category_check CHECK (((category)::text = ANY ((ARRAY['EARNING'::character varying, 'DEDUCTION'::character varying, 'EMPLOYER_CONTRIBUTION'::character varying])::text[])))
);


--
-- Name: payslips; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.payslips (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    payroll_period_id uuid NOT NULL,
    employee_id uuid NOT NULL,
    employee_snapshot jsonb NOT NULL,
    attendance_snapshot jsonb NOT NULL,
    gross_earnings numeric(15,2) DEFAULT 0 NOT NULL,
    total_deductions numeric(15,2) DEFAULT 0 NOT NULL,
    bpjs_employee_total numeric(15,2) DEFAULT 0 NOT NULL,
    bpjs_company_total numeric(15,2) DEFAULT 0 NOT NULL,
    pph21_scheme_used character varying(30) NOT NULL,
    pph21_allowance_amount numeric(15,2) DEFAULT 0 NOT NULL,
    pph21_amount numeric(15,2) DEFAULT 0 NOT NULL,
    net_pay numeric(15,2) DEFAULT 0 NOT NULL,
    pdf_url text,
    status character varying(20) DEFAULT 'DRAFT'::character varying NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT payslips_pph21_scheme_used_check CHECK (((pph21_scheme_used)::text = ANY ((ARRAY['EMPLOYEE_BORNE'::character varying, 'GROSS_UP'::character varying])::text[]))),
    CONSTRAINT payslips_status_check CHECK (((status)::text = ANY ((ARRAY['DRAFT'::character varying, 'FINAL'::character varying, 'PAID'::character varying])::text[])))
);


--
-- Name: positions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.positions (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    code character varying(30) NOT NULL,
    name character varying(100) NOT NULL,
    level integer DEFAULT 1 NOT NULL,
    is_active boolean DEFAULT true NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: pph21_ter_rates; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.pph21_ter_rates (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    ter_category character(1) NOT NULL,
    min_gross numeric(15,2) NOT NULL,
    max_gross numeric(15,2),
    effective_rate numeric(6,4) NOT NULL,
    CONSTRAINT pph21_ter_rates_ter_category_check CHECK ((ter_category = ANY (ARRAY['A'::bpchar, 'B'::bpchar, 'C'::bpchar])))
);


--
-- Name: salary_components; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.salary_components (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    code character varying(40) NOT NULL,
    name character varying(120) NOT NULL,
    category character varying(25) NOT NULL,
    calc_type character varying(30) NOT NULL,
    is_taxable boolean DEFAULT true NOT NULL,
    is_bpjs_base boolean DEFAULT false NOT NULL,
    is_prorated boolean DEFAULT false NOT NULL,
    sort_order integer DEFAULT 100 NOT NULL,
    is_active boolean DEFAULT true NOT NULL,
    CONSTRAINT salary_components_calc_type_check CHECK (((calc_type)::text = ANY ((ARRAY['FIXED'::character varying, 'DAILY_ATTENDANCE'::character varying, 'HOURLY'::character varying, 'SYSTEM_OVERTIME'::character varying, 'SYSTEM_BPJS'::character varying, 'SYSTEM_PPH21'::character varying, 'SYSTEM_LOAN'::character varying, 'MANUAL'::character varying])::text[]))),
    CONSTRAINT salary_components_category_check CHECK (((category)::text = ANY ((ARRAY['EARNING'::character varying, 'DEDUCTION'::character varying, 'EMPLOYER_CONTRIBUTION'::character varying])::text[])))
);


--
-- Name: shift_swap_requests; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.shift_swap_requests (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    requester_employee_id uuid NOT NULL,
    target_employee_id uuid NOT NULL,
    work_date date NOT NULL,
    requester_shift_id uuid NOT NULL,
    target_shift_id uuid NOT NULL,
    reason text,
    status character varying(20) DEFAULT 'PENDING'::character varying NOT NULL,
    approved_by uuid,
    approved_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT shift_swap_requests_status_check CHECK (((status)::text = ANY ((ARRAY['PENDING'::character varying, 'APPROVED'::character varying, 'REJECTED'::character varying, 'CANCELLED'::character varying])::text[])))
);


--
-- Name: shifts; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.shifts (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    code character varying(20) NOT NULL,
    name character varying(80) NOT NULL,
    start_time time without time zone NOT NULL,
    end_time time without time zone NOT NULL,
    is_overnight boolean DEFAULT false NOT NULL,
    break_minutes integer DEFAULT 60 NOT NULL,
    late_tolerance_minutes integer DEFAULT 5 NOT NULL,
    early_in_window_minutes integer DEFAULT 120 NOT NULL,
    late_out_window_minutes integer DEFAULT 360 NOT NULL,
    shift_allowance_amount numeric(15,2) DEFAULT 0 NOT NULL,
    is_active boolean DEFAULT true NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: users; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.users (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    username character varying(80) NOT NULL,
    email character varying(150),
    password_hash text NOT NULL,
    role character varying(30) NOT NULL,
    bound_device_id character varying(150),
    bound_device_name character varying(150),
    device_bound_at timestamp with time zone,
    is_active boolean DEFAULT true NOT NULL,
    last_login_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT users_role_check CHECK (((role)::text = ANY ((ARRAY['EMPLOYEE'::character varying, 'SUPERVISOR'::character varying, 'HR_ADMIN'::character varying, 'PAYROLL_ADMIN'::character varying, 'SUPER_ADMIN'::character varying])::text[])))
);


--
-- Name: work_calendars; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.work_calendars (
    calendar_date date NOT NULL,
    day_type character varying(20) NOT NULL,
    description character varying(150),
    is_paid_holiday boolean DEFAULT true NOT NULL,
    CONSTRAINT work_calendars_day_type_check CHECK (((day_type)::text = ANY ((ARRAY['WORKDAY'::character varying, 'WEEKEND'::character varying, 'NATIONAL_HOLIDAY'::character varying, 'COMPANY_HOLIDAY'::character varying])::text[])))
);


--
-- Data for Name: attendance_corrections; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.attendance_corrections (id, employee_id, work_date, requested_clock_in, requested_clock_out, reason, attachment_url, status, approved_by, approved_at, rejection_reason, created_at) FROM stdin;
\.


--
-- Data for Name: attendance_logs; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.attendance_logs (id, employee_id, location_id, work_date, shift_id, log_type, captured_at, server_received_at, latitude, longitude, gps_accuracy_meters, distance_meters, is_within_geofence, is_mock_location, selfie_url, device_id, is_offline_synced, verification_status, flag_reasons, review_notes, reviewed_by, reviewed_at, created_at) FROM stdin;
\.


--
-- Data for Name: audit_logs; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.audit_logs (id, actor_user_id, action, entity_type, entity_id, old_values, new_values, ip_address, created_at) FROM stdin;
\.


--
-- Data for Name: daily_attendances; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.daily_attendances (id, employee_id, work_date, schedule_id, shift_id, clock_in_log_id, clock_out_log_id, clock_in_at, clock_out_at, attendance_status, has_flagged_logs, late_minutes, early_leave_minutes, effective_work_minutes, approved_overtime_minutes, is_locked_for_payroll, remarks, updated_at) FROM stdin;
\.


--
-- Data for Name: departments; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.departments (id, code, name, is_active, created_at) FROM stdin;
b0331fb1-de18-4adf-9428-dc459cb902a3	PROD	Produksi	t	2026-12-07 16:03:59.45464+07
79f93d37-4301-4957-a2c3-3437665692f1	QC	Quality Control	t	2026-12-07 16:03:59.45464+07
f2ffd1b2-464a-4e0e-92d3-36d8794584eb	WH	Gudang & Logistik	t	2026-12-07 16:03:59.45464+07
dc0e9905-9692-4232-8927-6a6b44bd7ece	MAINT	Maintenance	t	2026-12-07 16:03:59.45464+07
5f934115-177a-450b-851e-9fad0413e179	HRGA	HRD & Umum	t	2026-12-07 16:03:59.45464+07
\.


--
-- Data for Name: employee_loans; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.employee_loans (id, employee_id, loan_date, principal_amount, total_installments, installment_amount, remaining_balance, status, notes, approved_by, created_at) FROM stdin;
\.


--
-- Data for Name: employee_salary_items; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.employee_salary_items (id, structure_id, component_id, amount) FROM stdin;
\.


--
-- Data for Name: employee_salary_structures; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.employee_salary_structures (id, employee_id, effective_from, effective_to, base_salary, salary_basis, pph21_override, is_active, created_by, created_at) FROM stdin;
\.


--
-- Data for Name: employee_shift_schedules; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.employee_shift_schedules (id, employee_id, work_date, shift_id, is_day_off, source, notes, created_by, created_at) FROM stdin;
\.


--
-- Data for Name: employees; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.employees (id, user_id, employee_no, full_name, national_id_number, npwp, ptkp_status, phone, department_id, position_id, supervisor_id, default_location_id, pay_group_id, employment_type, employment_status, hire_date, resign_date, bpjs_kes_number, bpjs_tk_number, bpjs_kes_active, bpjs_tk_active, bank_name, bank_account_number, bank_account_holder, face_reference_url, created_at, updated_at) FROM stdin;
\.


--
-- Data for Name: factory_locations; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.factory_locations (id, code, name, address, latitude, longitude, allowed_radius_meters, max_gps_accuracy_meters, timezone, is_active, created_at, updated_at) FROM stdin;
6e36ff01-ca46-4131-a2a7-58ba15ede296	PABRIK-UTAMA	Pabrik Utama	Kawasan Industri (Atur via Menu Admin)	-6.2849000	107.1452000	100	50	Asia/Jakarta	t	2026-12-07 16:03:59.453075+07	2026-12-07 16:03:59.453075+07
\.


--
-- Data for Name: late_penalty_rules; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.late_penalty_rules (id, policy_id, rule_target, calc_mode, min_minutes, max_minutes, block_minutes, penalty_amount, forfeit_component_code, is_active) FROM stdin;
c4bfea22-cd02-4b9e-9834-a6e52824fd38	6ce8f5b1-3085-42f0-83ef-11045c62293f	LATE	PER_MINUTE_FIXED	1	60	1	1000.00	\N	t
\.


--
-- Data for Name: leave_balances; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.leave_balances (id, employee_id, leave_type_id, year, initial_quota, used_quota) FROM stdin;
\.


--
-- Data for Name: leave_requests; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.leave_requests (id, employee_id, leave_type_id, start_date, end_date, total_days, reason, attachment_url, status, approved_by, approved_at, rejection_reason, created_at) FROM stdin;
\.


--
-- Data for Name: leave_types; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.leave_types (id, code, name, is_paid, deducts_quota, affects_daily_allowance, requires_attachment, max_days_per_year, is_active) FROM stdin;
d7712c12-64c8-4f9d-9874-8ac448110cea	CT	Cuti Tahunan	t	t	t	f	12	t
f09fc756-836d-4fc5-b773-e845642f8261	SKT	Sakit (Surat Dokter)	t	f	t	t	\N	t
c16257ee-f3b3-45ba-8929-d18a49ad0b23	IZN	Izin Pribadi (Potong Gaji)	f	f	t	f	\N	t
2012b4d4-fbbb-4b23-b6dc-16500a4a08c4	IZK	Izin Khusus (Menikah/Duka/Melahirkan)	t	f	f	t	\N	t
\.


--
-- Data for Name: loan_installments; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.loan_installments (id, loan_id, payslip_id, installment_number, amount_paid, paid_at) FROM stdin;
\.


--
-- Data for Name: overtime_requests; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.overtime_requests (id, employee_id, work_date, shift_id, start_at, end_at, planned_minutes, actual_minutes, approved_minutes, overtime_day_type, reason, status, approved_by, approved_at, rejection_reason, created_at) FROM stdin;
\.


--
-- Data for Name: overtime_rule_tiers; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.overtime_rule_tiers (id, policy_id, day_type, from_hour, to_hour, multiplier) FROM stdin;
38989665-44a2-42ca-9908-ef36e6e13da7	6ce8f5b1-3085-42f0-83ef-11045c62293f	WORKDAY	0.00	1.00	1.50
137c275c-bf9c-4785-a7b3-1eaab7353e54	6ce8f5b1-3085-42f0-83ef-11045c62293f	WORKDAY	1.00	\N	2.00
7a86b4cf-985f-470f-a855-1cbc768b691d	6ce8f5b1-3085-42f0-83ef-11045c62293f	OFFDAY	0.00	8.00	2.00
af3af2fa-bc21-464e-a98b-99adec086d7d	6ce8f5b1-3085-42f0-83ef-11045c62293f	OFFDAY	8.00	9.00	3.00
b15d877a-ea34-4fb8-8fd5-1d65929a8c22	6ce8f5b1-3085-42f0-83ef-11045c62293f	OFFDAY	9.00	\N	4.00
2dba2d6d-c57b-4b61-8498-3892cadb6b16	6ce8f5b1-3085-42f0-83ef-11045c62293f	HOLIDAY	0.00	8.00	2.00
ebf86118-3624-4b03-bfa8-1b2e9afd46ee	6ce8f5b1-3085-42f0-83ef-11045c62293f	HOLIDAY	8.00	9.00	3.00
f5e6d9e3-b062-4534-8ebf-95e8dc79638f	6ce8f5b1-3085-42f0-83ef-11045c62293f	HOLIDAY	9.00	\N	4.00
\.


--
-- Data for Name: pay_groups; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.pay_groups (id, code, name, pay_frequency, cutoff_start_day, cutoff_end_day, weekly_cutoff_day, payment_day_offset, default_policy_id, is_active, created_at) FROM stdin;
f84b5dd5-275f-4a02-ade9-7f296660adc3	STAFF_MONTHLY	Karyawan Bulanan (Cut-off 21-20)	MONTHLY	21	20	\N	5	6ce8f5b1-3085-42f0-83ef-11045c62293f	t	2026-12-07 16:03:59.469889+07
9870f8b8-b46e-474f-9d32-1033cebf315e	OPERATOR_WEEKLY	Operator Mingguan (Cut-off Jumat)	WEEKLY	\N	\N	5	1	6ce8f5b1-3085-42f0-83ef-11045c62293f	t	2026-12-07 16:03:59.471663+07
\.


--
-- Data for Name: payroll_periods; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.payroll_periods (id, pay_group_id, policy_id, period_code, name, period_start_date, period_end_date, attendance_start_date, attendance_end_date, payment_date, policy_snapshot, status, calculated_at, approved_by, approved_at, created_at) FROM stdin;
\.


--
-- Data for Name: payroll_policies; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.payroll_policies (id, code, name, effective_from, overtime_calc_method, overtime_salary_basis, overtime_custom_divisor, fixed_overtime_hourly_rate, overtime_rounding_mode, overtime_min_minutes, absent_deduction_method, absent_deduction_divisor, absent_fixed_amount, prorate_method, bpjs_kes_enabled, bpjs_kes_emp_rate, bpjs_kes_comp_rate, bpjs_kes_salary_cap, bpjs_tk_enabled, bpjs_jht_emp_rate, bpjs_jht_comp_rate, bpjs_jp_emp_rate, bpjs_jp_comp_rate, bpjs_jp_salary_cap, bpjs_jkk_comp_rate, bpjs_jkm_comp_rate, pph21_enabled, pph21_scheme, pph21_use_ter, is_active, created_at, updated_at) FROM stdin;
6ce8f5b1-3085-42f0-83ef-11045c62293f	DEFAULT_FACTORY	Kebijakan Standar Pabrik (Kepmenaker + TER)	2026-01-01	KEPMENAKER_173	BASE_PLUS_FIXED	173.00	0.00	FLOOR_30_MIN	30	DIVISOR_FIXED	21	0.00	ACTUAL_WORKDAYS	t	0.0100	0.0400	12000000.00	t	0.0200	0.0370	0.0100	0.0200	10547400.00	0.0089	0.0030	t	EMPLOYEE_BORNE	t	t	2026-12-07 16:03:59.462999+07	2026-12-07 16:03:59.462999+07
\.


--
-- Data for Name: payslip_items; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.payslip_items (id, payslip_id, component_id, component_code, component_name, category, quantity, rate, amount, notes) FROM stdin;
\.


--
-- Data for Name: payslips; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.payslips (id, payroll_period_id, employee_id, employee_snapshot, attendance_snapshot, gross_earnings, total_deductions, bpjs_employee_total, bpjs_company_total, pph21_scheme_used, pph21_allowance_amount, pph21_amount, net_pay, pdf_url, status, created_at) FROM stdin;
\.


--
-- Data for Name: positions; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.positions (id, code, name, level, is_active, created_at) FROM stdin;
c263d0fe-3d2d-4eaa-a2c9-d4d8c8a0299e	OPR	Operator Produksi	1	t	2026-12-07 16:03:59.456078+07
3cf77ef2-af75-4391-87ec-faf2b0f97495	LDR	Leader / Kepala Regu	2	t	2026-12-07 16:03:59.456078+07
bbd5c45c-2b5a-4561-aca5-b27e884e1d4a	SPV	Supervisor Shift	3	t	2026-12-07 16:03:59.456078+07
d635b50c-a0f6-40ea-a93a-b7142ab0f554	MGR	Manager Pabrik	4	t	2026-12-07 16:03:59.456078+07
29a8403a-90ff-47a6-9e9e-a2906955cd6d	HR	HR & Payroll Staff	3	t	2026-12-07 16:03:59.456078+07
\.


--
-- Data for Name: pph21_ter_rates; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.pph21_ter_rates (id, ter_category, min_gross, max_gross, effective_rate) FROM stdin;
c9ad8816-cae9-4567-995f-b00a939d52d8	A	0.00	5400000.00	0.0000
b917dbbc-f26a-4f7a-b204-3768f71d1474	A	5400001.00	5650000.00	0.0025
b3e905f8-799f-45bb-8ed8-09b4ffb72b7f	A	5650001.00	5950000.00	0.0050
15791f59-ad3a-46b4-b9f5-aab5108f33b0	A	5950001.00	6300000.00	0.0075
abe59221-44f4-4fd0-a5ef-a39482a5aacb	A	6300001.00	6750000.00	0.0100
83da0b17-d9fc-468f-a771-c9d07218811a	A	6750001.00	7500000.00	0.0125
d9fcc1ef-bfae-42fa-ab3b-af1c776ede77	A	7500001.00	8550000.00	0.0150
9fcde89f-e842-4f5f-8238-50c3cb17b4ce	A	8550001.00	9650000.00	0.0175
98883a23-abe5-4c46-aae6-7071ca2174c1	A	9650001.00	10050000.00	0.0200
ef627b46-2d6b-42bc-a78f-0f604cfb1e7d	A	10050001.00	10350000.00	0.0225
231f0135-8394-49c9-a39c-175296b290e9	B	0.00	6200000.00	0.0000
fa56e226-6c10-4ca8-8ab1-6d4b98340de5	B	6200001.00	6500000.00	0.0025
6c2c8ba6-4d6c-4f65-abb4-20fefc4c9091	B	6500001.00	6850000.00	0.0050
3536ddcb-ad81-4260-9c1f-15075809b85d	B	6850001.00	7300000.00	0.0075
35cc3756-42bc-4175-94f0-a08e59ba4efd	B	7300001.00	9200000.00	0.0100
8c272039-a4ce-49fd-8d28-8228e90bcf29	B	9200001.00	10750000.00	0.0150
32839432-d219-4265-89fd-6e4080532ef1	C	0.00	6600000.00	0.0000
9e819585-f271-4ca1-a582-409f93b185ba	C	6600001.00	6950000.00	0.0025
f0cb1167-bf63-45e4-96ac-9b0346136d3d	C	6950001.00	7350000.00	0.0050
4dab097a-daa5-471c-9986-4735e34eb51f	C	7350001.00	7800000.00	0.0075
1700602b-7b79-4f87-bcf6-be75cfa4a2c3	C	7800001.00	8850000.00	0.0100
2505a33a-d198-481e-a584-b45bb7b46736	C	8850001.00	9800000.00	0.0125
\.


--
-- Data for Name: salary_components; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.salary_components (id, code, name, category, calc_type, is_taxable, is_bpjs_base, is_prorated, sort_order, is_active) FROM stdin;
45ce7549-4380-45a6-9be0-f7ac98a4dc4d	BASIC_SALARY	Gaji Pokok	EARNING	FIXED	t	t	t	10	t
6af4214f-e1d7-49b2-8f77-c5a747ea4799	FIXED_ALLOWANCE	Tunjangan Jabatan / Tetap	EARNING	FIXED	t	t	t	20	t
9b562645-071f-4d41-8f99-023b156463f7	MEAL_ALLOWANCE	Uang Makan Harian	EARNING	DAILY_ATTENDANCE	t	f	f	30	t
5b07dd8a-023b-48bb-8211-ec8e8c47ebc3	TRANSPORT_ALLOWANCE	Uang Transport Harian	EARNING	DAILY_ATTENDANCE	t	f	f	40	t
24c0a9fe-5f24-4ecc-b55d-c43b2a55ac3e	SHIFT_ALLOWANCE	Tunjangan Shift	EARNING	DAILY_ATTENDANCE	t	f	f	50	t
cc916143-15eb-4e32-b325-5c6c0db51166	OVERTIME_PAY	Upah Lembur	EARNING	SYSTEM_OVERTIME	t	f	f	60	t
d4d63393-6616-4796-b8ac-47a1ce9797b5	PPH21_ALLOWANCE	Tunjangan Pajak PPh 21 (Gross-Up)	EARNING	SYSTEM_PPH21	t	f	f	70	t
0b3c6d1e-db0b-489e-9807-fe04829c7dd5	BONUS_MANUAL	Bonus / Insentif Lainnya	EARNING	MANUAL	t	f	f	80	t
6a2dad0c-c337-4d82-bf5e-de240f1cf3ea	LATE_PENALTY	Potongan Keterlambatan	DEDUCTION	MANUAL	f	f	f	210	t
f64279bb-f0c5-4bb8-8802-1f7669d23034	ABSENT_DEDUCTION	Potongan Alfa / Izin Tidak Dibayar	DEDUCTION	MANUAL	f	f	f	220	t
8eaaafc3-212c-4eb7-8364-c4062666d444	BPJS_KES_EMP	BPJS Kesehatan (Karyawan 1%)	DEDUCTION	SYSTEM_BPJS	f	f	f	230	t
f56524c6-f37d-499a-9002-671d0a316725	BPJS_JHT_EMP	BPJS Ketenagakerjaan JHT (2%)	DEDUCTION	SYSTEM_BPJS	f	f	f	240	t
9eb80420-abfa-4be3-85cc-7d2d48b1ed62	BPJS_JP_EMP	BPJS Ketenagakerjaan JP (1%)	DEDUCTION	SYSTEM_BPJS	f	f	f	250	t
4ebc9e68-acb9-4f78-aa5c-24207b81480e	LOAN_INSTALLMENT	Potongan Cicilan Kasbon	DEDUCTION	SYSTEM_LOAN	f	f	f	260	t
66e18779-3d43-4b87-8021-fece09cb48f8	PPH21_DEDUCTION	Potongan PPh 21	DEDUCTION	SYSTEM_PPH21	f	f	f	270	t
b813d725-5432-4ede-98e1-1fd3d14bb64e	BPJS_KES_COMP	BPJS Kesehatan (Perusahaan 4%)	EMPLOYER_CONTRIBUTION	SYSTEM_BPJS	t	f	f	310	t
e277724f-6e64-404d-952d-2a7a137b2aa7	BPJS_JHT_COMP	BPJS JHT (Perusahaan 3.7%)	EMPLOYER_CONTRIBUTION	SYSTEM_BPJS	f	f	f	320	t
8662b5b7-26a8-4fb5-9989-a5e6fff344ae	BPJS_JP_COMP	BPJS JP (Perusahaan 2%)	EMPLOYER_CONTRIBUTION	SYSTEM_BPJS	f	f	f	330	t
69f7f2dd-52a4-4c70-8e77-aea787c23eb2	BPJS_JKK_COMP	BPJS JKK (Perusahaan)	EMPLOYER_CONTRIBUTION	SYSTEM_BPJS	t	f	f	340	t
2d8ff70c-c2d9-4cc8-bc1f-ff036a7ee779	BPJS_JKM_COMP	BPJS JKM (Perusahaan 0.3%)	EMPLOYER_CONTRIBUTION	SYSTEM_BPJS	t	f	f	350	t
\.


--
-- Data for Name: shift_swap_requests; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.shift_swap_requests (id, requester_employee_id, target_employee_id, work_date, requester_shift_id, target_shift_id, reason, status, approved_by, approved_at, created_at) FROM stdin;
\.


--
-- Data for Name: shifts; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.shifts (id, code, name, start_time, end_time, is_overnight, break_minutes, late_tolerance_minutes, early_in_window_minutes, late_out_window_minutes, shift_allowance_amount, is_active, created_at) FROM stdin;
3fe6ad76-e6c5-4ffb-b764-7ab28cb6ecff	S1	Shift 1 (Pagi)	06:00:00	14:00:00	f	60	5	120	360	0.00	t	2026-12-07 16:03:59.457449+07
9207bb32-ca5c-43c4-b1be-e8fb5e2d0561	S2	Shift 2 (Sore)	14:00:00	22:00:00	f	60	5	120	360	10000.00	t	2026-12-07 16:03:59.457449+07
6fa2d032-4b59-4ef1-94f7-1e81e16d6e0f	S3	Shift 3 (Malam)	22:00:00	06:00:00	t	60	5	120	360	25000.00	t	2026-12-07 16:03:59.457449+07
d624947d-5f20-488e-9718-950584a99e6a	NS	Non-Shift (Office)	08:00:00	17:00:00	f	60	10	120	360	0.00	t	2026-12-07 16:03:59.457449+07
\.


--
-- Data for Name: work_calendars; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.work_calendars (calendar_date, day_type, description, is_paid_holiday) FROM stdin;
\.


--
-- Name: attendance_corrections attendance_corrections_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.attendance_corrections
    ADD CONSTRAINT attendance_corrections_pkey PRIMARY KEY (id);


--
-- Name: attendance_logs attendance_logs_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.attendance_logs
    ADD CONSTRAINT attendance_logs_pkey PRIMARY KEY (id);


--
-- Name: audit_logs audit_logs_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.audit_logs
    ADD CONSTRAINT audit_logs_pkey PRIMARY KEY (id);


--
-- Name: daily_attendances daily_attendances_employee_id_work_date_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.daily_attendances
    ADD CONSTRAINT daily_attendances_employee_id_work_date_key UNIQUE (employee_id, work_date);


--
-- Name: daily_attendances daily_attendances_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.daily_attendances
    ADD CONSTRAINT daily_attendances_pkey PRIMARY KEY (id);


--
-- Name: departments departments_code_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.departments
    ADD CONSTRAINT departments_code_key UNIQUE (code);


--
-- Name: departments departments_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.departments
    ADD CONSTRAINT departments_pkey PRIMARY KEY (id);


--
-- Name: employee_loans employee_loans_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.employee_loans
    ADD CONSTRAINT employee_loans_pkey PRIMARY KEY (id);


--
-- Name: employee_salary_items employee_salary_items_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.employee_salary_items
    ADD CONSTRAINT employee_salary_items_pkey PRIMARY KEY (id);


--
-- Name: employee_salary_items employee_salary_items_structure_id_component_id_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.employee_salary_items
    ADD CONSTRAINT employee_salary_items_structure_id_component_id_key UNIQUE (structure_id, component_id);


--
-- Name: employee_salary_structures employee_salary_structures_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.employee_salary_structures
    ADD CONSTRAINT employee_salary_structures_pkey PRIMARY KEY (id);


--
-- Name: employee_shift_schedules employee_shift_schedules_employee_id_work_date_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.employee_shift_schedules
    ADD CONSTRAINT employee_shift_schedules_employee_id_work_date_key UNIQUE (employee_id, work_date);


--
-- Name: employee_shift_schedules employee_shift_schedules_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.employee_shift_schedules
    ADD CONSTRAINT employee_shift_schedules_pkey PRIMARY KEY (id);


--
-- Name: employees employees_employee_no_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.employees
    ADD CONSTRAINT employees_employee_no_key UNIQUE (employee_no);


--
-- Name: employees employees_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.employees
    ADD CONSTRAINT employees_pkey PRIMARY KEY (id);


--
-- Name: employees employees_user_id_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.employees
    ADD CONSTRAINT employees_user_id_key UNIQUE (user_id);


--
-- Name: factory_locations factory_locations_code_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.factory_locations
    ADD CONSTRAINT factory_locations_code_key UNIQUE (code);


--
-- Name: factory_locations factory_locations_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.factory_locations
    ADD CONSTRAINT factory_locations_pkey PRIMARY KEY (id);


--
-- Name: late_penalty_rules late_penalty_rules_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.late_penalty_rules
    ADD CONSTRAINT late_penalty_rules_pkey PRIMARY KEY (id);


--
-- Name: leave_balances leave_balances_employee_id_leave_type_id_year_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.leave_balances
    ADD CONSTRAINT leave_balances_employee_id_leave_type_id_year_key UNIQUE (employee_id, leave_type_id, year);


--
-- Name: leave_balances leave_balances_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.leave_balances
    ADD CONSTRAINT leave_balances_pkey PRIMARY KEY (id);


--
-- Name: leave_requests leave_requests_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.leave_requests
    ADD CONSTRAINT leave_requests_pkey PRIMARY KEY (id);


--
-- Name: leave_types leave_types_code_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.leave_types
    ADD CONSTRAINT leave_types_code_key UNIQUE (code);


--
-- Name: leave_types leave_types_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.leave_types
    ADD CONSTRAINT leave_types_pkey PRIMARY KEY (id);


--
-- Name: loan_installments loan_installments_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.loan_installments
    ADD CONSTRAINT loan_installments_pkey PRIMARY KEY (id);


--
-- Name: overtime_requests overtime_requests_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.overtime_requests
    ADD CONSTRAINT overtime_requests_pkey PRIMARY KEY (id);


--
-- Name: overtime_rule_tiers overtime_rule_tiers_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.overtime_rule_tiers
    ADD CONSTRAINT overtime_rule_tiers_pkey PRIMARY KEY (id);


--
-- Name: overtime_rule_tiers overtime_rule_tiers_policy_id_day_type_from_hour_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.overtime_rule_tiers
    ADD CONSTRAINT overtime_rule_tiers_policy_id_day_type_from_hour_key UNIQUE (policy_id, day_type, from_hour);


--
-- Name: pay_groups pay_groups_code_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.pay_groups
    ADD CONSTRAINT pay_groups_code_key UNIQUE (code);


--
-- Name: pay_groups pay_groups_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.pay_groups
    ADD CONSTRAINT pay_groups_pkey PRIMARY KEY (id);


--
-- Name: payroll_periods payroll_periods_pay_group_id_period_code_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.payroll_periods
    ADD CONSTRAINT payroll_periods_pay_group_id_period_code_key UNIQUE (pay_group_id, period_code);


--
-- Name: payroll_periods payroll_periods_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.payroll_periods
    ADD CONSTRAINT payroll_periods_pkey PRIMARY KEY (id);


--
-- Name: payroll_policies payroll_policies_code_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.payroll_policies
    ADD CONSTRAINT payroll_policies_code_key UNIQUE (code);


--
-- Name: payroll_policies payroll_policies_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.payroll_policies
    ADD CONSTRAINT payroll_policies_pkey PRIMARY KEY (id);


--
-- Name: payslip_items payslip_items_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.payslip_items
    ADD CONSTRAINT payslip_items_pkey PRIMARY KEY (id);


--
-- Name: payslips payslips_payroll_period_id_employee_id_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.payslips
    ADD CONSTRAINT payslips_payroll_period_id_employee_id_key UNIQUE (payroll_period_id, employee_id);


--
-- Name: payslips payslips_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.payslips
    ADD CONSTRAINT payslips_pkey PRIMARY KEY (id);


--
-- Name: positions positions_code_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.positions
    ADD CONSTRAINT positions_code_key UNIQUE (code);


--
-- Name: positions positions_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.positions
    ADD CONSTRAINT positions_pkey PRIMARY KEY (id);


--
-- Name: pph21_ter_rates pph21_ter_rates_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.pph21_ter_rates
    ADD CONSTRAINT pph21_ter_rates_pkey PRIMARY KEY (id);


--
-- Name: salary_components salary_components_code_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.salary_components
    ADD CONSTRAINT salary_components_code_key UNIQUE (code);


--
-- Name: salary_components salary_components_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.salary_components
    ADD CONSTRAINT salary_components_pkey PRIMARY KEY (id);


--
-- Name: shift_swap_requests shift_swap_requests_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.shift_swap_requests
    ADD CONSTRAINT shift_swap_requests_pkey PRIMARY KEY (id);


--
-- Name: shifts shifts_code_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.shifts
    ADD CONSTRAINT shifts_code_key UNIQUE (code);


--
-- Name: shifts shifts_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.shifts
    ADD CONSTRAINT shifts_pkey PRIMARY KEY (id);


--
-- Name: users users_email_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_email_key UNIQUE (email);


--
-- Name: users users_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_pkey PRIMARY KEY (id);


--
-- Name: users users_username_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_username_key UNIQUE (username);


--
-- Name: work_calendars work_calendars_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.work_calendars
    ADD CONSTRAINT work_calendars_pkey PRIMARY KEY (calendar_date);


--
-- Name: idx_att_logs_emp_date; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_att_logs_emp_date ON public.attendance_logs USING btree (employee_id, work_date);


--
-- Name: idx_att_logs_flagged; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_att_logs_flagged ON public.attendance_logs USING btree (verification_status) WHERE ((verification_status)::text = 'FLAGGED'::text);


--
-- Name: idx_audit_entity; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_audit_entity ON public.audit_logs USING btree (entity_type, entity_id, created_at DESC);


--
-- Name: idx_daily_att_date_status; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_daily_att_date_status ON public.daily_attendances USING btree (work_date, attendance_status);


--
-- Name: idx_sched_emp_date; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_sched_emp_date ON public.employee_shift_schedules USING btree (employee_id, work_date);


--
-- Name: attendance_corrections attendance_corrections_approved_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.attendance_corrections
    ADD CONSTRAINT attendance_corrections_approved_by_fkey FOREIGN KEY (approved_by) REFERENCES public.users(id);


--
-- Name: attendance_corrections attendance_corrections_employee_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.attendance_corrections
    ADD CONSTRAINT attendance_corrections_employee_id_fkey FOREIGN KEY (employee_id) REFERENCES public.employees(id);


--
-- Name: attendance_logs attendance_logs_employee_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.attendance_logs
    ADD CONSTRAINT attendance_logs_employee_id_fkey FOREIGN KEY (employee_id) REFERENCES public.employees(id);


--
-- Name: attendance_logs attendance_logs_location_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.attendance_logs
    ADD CONSTRAINT attendance_logs_location_id_fkey FOREIGN KEY (location_id) REFERENCES public.factory_locations(id);


--
-- Name: attendance_logs attendance_logs_reviewed_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.attendance_logs
    ADD CONSTRAINT attendance_logs_reviewed_by_fkey FOREIGN KEY (reviewed_by) REFERENCES public.users(id);


--
-- Name: attendance_logs attendance_logs_shift_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.attendance_logs
    ADD CONSTRAINT attendance_logs_shift_id_fkey FOREIGN KEY (shift_id) REFERENCES public.shifts(id);


--
-- Name: audit_logs audit_logs_actor_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.audit_logs
    ADD CONSTRAINT audit_logs_actor_user_id_fkey FOREIGN KEY (actor_user_id) REFERENCES public.users(id);


--
-- Name: daily_attendances daily_attendances_clock_in_log_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.daily_attendances
    ADD CONSTRAINT daily_attendances_clock_in_log_id_fkey FOREIGN KEY (clock_in_log_id) REFERENCES public.attendance_logs(id);


--
-- Name: daily_attendances daily_attendances_clock_out_log_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.daily_attendances
    ADD CONSTRAINT daily_attendances_clock_out_log_id_fkey FOREIGN KEY (clock_out_log_id) REFERENCES public.attendance_logs(id);


--
-- Name: daily_attendances daily_attendances_employee_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.daily_attendances
    ADD CONSTRAINT daily_attendances_employee_id_fkey FOREIGN KEY (employee_id) REFERENCES public.employees(id);


--
-- Name: daily_attendances daily_attendances_schedule_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.daily_attendances
    ADD CONSTRAINT daily_attendances_schedule_id_fkey FOREIGN KEY (schedule_id) REFERENCES public.employee_shift_schedules(id);


--
-- Name: daily_attendances daily_attendances_shift_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.daily_attendances
    ADD CONSTRAINT daily_attendances_shift_id_fkey FOREIGN KEY (shift_id) REFERENCES public.shifts(id);


--
-- Name: employee_loans employee_loans_approved_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.employee_loans
    ADD CONSTRAINT employee_loans_approved_by_fkey FOREIGN KEY (approved_by) REFERENCES public.users(id);


--
-- Name: employee_loans employee_loans_employee_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.employee_loans
    ADD CONSTRAINT employee_loans_employee_id_fkey FOREIGN KEY (employee_id) REFERENCES public.employees(id);


--
-- Name: employee_salary_items employee_salary_items_component_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.employee_salary_items
    ADD CONSTRAINT employee_salary_items_component_id_fkey FOREIGN KEY (component_id) REFERENCES public.salary_components(id);


--
-- Name: employee_salary_items employee_salary_items_structure_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.employee_salary_items
    ADD CONSTRAINT employee_salary_items_structure_id_fkey FOREIGN KEY (structure_id) REFERENCES public.employee_salary_structures(id) ON DELETE CASCADE;


--
-- Name: employee_salary_structures employee_salary_structures_created_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.employee_salary_structures
    ADD CONSTRAINT employee_salary_structures_created_by_fkey FOREIGN KEY (created_by) REFERENCES public.users(id);


--
-- Name: employee_salary_structures employee_salary_structures_employee_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.employee_salary_structures
    ADD CONSTRAINT employee_salary_structures_employee_id_fkey FOREIGN KEY (employee_id) REFERENCES public.employees(id);


--
-- Name: employee_shift_schedules employee_shift_schedules_created_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.employee_shift_schedules
    ADD CONSTRAINT employee_shift_schedules_created_by_fkey FOREIGN KEY (created_by) REFERENCES public.users(id);


--
-- Name: employee_shift_schedules employee_shift_schedules_employee_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.employee_shift_schedules
    ADD CONSTRAINT employee_shift_schedules_employee_id_fkey FOREIGN KEY (employee_id) REFERENCES public.employees(id) ON DELETE CASCADE;


--
-- Name: employee_shift_schedules employee_shift_schedules_shift_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.employee_shift_schedules
    ADD CONSTRAINT employee_shift_schedules_shift_id_fkey FOREIGN KEY (shift_id) REFERENCES public.shifts(id);


--
-- Name: employees employees_default_location_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.employees
    ADD CONSTRAINT employees_default_location_id_fkey FOREIGN KEY (default_location_id) REFERENCES public.factory_locations(id);


--
-- Name: employees employees_department_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.employees
    ADD CONSTRAINT employees_department_id_fkey FOREIGN KEY (department_id) REFERENCES public.departments(id);


--
-- Name: employees employees_pay_group_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.employees
    ADD CONSTRAINT employees_pay_group_id_fkey FOREIGN KEY (pay_group_id) REFERENCES public.pay_groups(id);


--
-- Name: employees employees_position_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.employees
    ADD CONSTRAINT employees_position_id_fkey FOREIGN KEY (position_id) REFERENCES public.positions(id);


--
-- Name: employees employees_supervisor_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.employees
    ADD CONSTRAINT employees_supervisor_id_fkey FOREIGN KEY (supervisor_id) REFERENCES public.employees(id);


--
-- Name: employees employees_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.employees
    ADD CONSTRAINT employees_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id);


--
-- Name: late_penalty_rules late_penalty_rules_policy_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.late_penalty_rules
    ADD CONSTRAINT late_penalty_rules_policy_id_fkey FOREIGN KEY (policy_id) REFERENCES public.payroll_policies(id) ON DELETE CASCADE;


--
-- Name: leave_balances leave_balances_employee_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.leave_balances
    ADD CONSTRAINT leave_balances_employee_id_fkey FOREIGN KEY (employee_id) REFERENCES public.employees(id) ON DELETE CASCADE;


--
-- Name: leave_balances leave_balances_leave_type_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.leave_balances
    ADD CONSTRAINT leave_balances_leave_type_id_fkey FOREIGN KEY (leave_type_id) REFERENCES public.leave_types(id);


--
-- Name: leave_requests leave_requests_approved_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.leave_requests
    ADD CONSTRAINT leave_requests_approved_by_fkey FOREIGN KEY (approved_by) REFERENCES public.users(id);


--
-- Name: leave_requests leave_requests_employee_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.leave_requests
    ADD CONSTRAINT leave_requests_employee_id_fkey FOREIGN KEY (employee_id) REFERENCES public.employees(id);


--
-- Name: leave_requests leave_requests_leave_type_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.leave_requests
    ADD CONSTRAINT leave_requests_leave_type_id_fkey FOREIGN KEY (leave_type_id) REFERENCES public.leave_types(id);


--
-- Name: loan_installments loan_installments_loan_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.loan_installments
    ADD CONSTRAINT loan_installments_loan_id_fkey FOREIGN KEY (loan_id) REFERENCES public.employee_loans(id);


--
-- Name: loan_installments loan_installments_payslip_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.loan_installments
    ADD CONSTRAINT loan_installments_payslip_id_fkey FOREIGN KEY (payslip_id) REFERENCES public.payslips(id) ON DELETE CASCADE;


--
-- Name: overtime_requests overtime_requests_approved_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.overtime_requests
    ADD CONSTRAINT overtime_requests_approved_by_fkey FOREIGN KEY (approved_by) REFERENCES public.users(id);


--
-- Name: overtime_requests overtime_requests_employee_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.overtime_requests
    ADD CONSTRAINT overtime_requests_employee_id_fkey FOREIGN KEY (employee_id) REFERENCES public.employees(id);


--
-- Name: overtime_requests overtime_requests_shift_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.overtime_requests
    ADD CONSTRAINT overtime_requests_shift_id_fkey FOREIGN KEY (shift_id) REFERENCES public.shifts(id);


--
-- Name: overtime_rule_tiers overtime_rule_tiers_policy_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.overtime_rule_tiers
    ADD CONSTRAINT overtime_rule_tiers_policy_id_fkey FOREIGN KEY (policy_id) REFERENCES public.payroll_policies(id) ON DELETE CASCADE;


--
-- Name: pay_groups pay_groups_default_policy_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.pay_groups
    ADD CONSTRAINT pay_groups_default_policy_id_fkey FOREIGN KEY (default_policy_id) REFERENCES public.payroll_policies(id);


--
-- Name: payroll_periods payroll_periods_approved_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.payroll_periods
    ADD CONSTRAINT payroll_periods_approved_by_fkey FOREIGN KEY (approved_by) REFERENCES public.users(id);


--
-- Name: payroll_periods payroll_periods_pay_group_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.payroll_periods
    ADD CONSTRAINT payroll_periods_pay_group_id_fkey FOREIGN KEY (pay_group_id) REFERENCES public.pay_groups(id);


--
-- Name: payroll_periods payroll_periods_policy_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.payroll_periods
    ADD CONSTRAINT payroll_periods_policy_id_fkey FOREIGN KEY (policy_id) REFERENCES public.payroll_policies(id);


--
-- Name: payslip_items payslip_items_component_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.payslip_items
    ADD CONSTRAINT payslip_items_component_id_fkey FOREIGN KEY (component_id) REFERENCES public.salary_components(id);


--
-- Name: payslip_items payslip_items_payslip_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.payslip_items
    ADD CONSTRAINT payslip_items_payslip_id_fkey FOREIGN KEY (payslip_id) REFERENCES public.payslips(id) ON DELETE CASCADE;


--
-- Name: payslips payslips_employee_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.payslips
    ADD CONSTRAINT payslips_employee_id_fkey FOREIGN KEY (employee_id) REFERENCES public.employees(id);


--
-- Name: payslips payslips_payroll_period_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.payslips
    ADD CONSTRAINT payslips_payroll_period_id_fkey FOREIGN KEY (payroll_period_id) REFERENCES public.payroll_periods(id) ON DELETE CASCADE;


--
-- Name: shift_swap_requests shift_swap_requests_approved_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.shift_swap_requests
    ADD CONSTRAINT shift_swap_requests_approved_by_fkey FOREIGN KEY (approved_by) REFERENCES public.users(id);


--
-- Name: shift_swap_requests shift_swap_requests_requester_employee_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.shift_swap_requests
    ADD CONSTRAINT shift_swap_requests_requester_employee_id_fkey FOREIGN KEY (requester_employee_id) REFERENCES public.employees(id);


--
-- Name: shift_swap_requests shift_swap_requests_requester_shift_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.shift_swap_requests
    ADD CONSTRAINT shift_swap_requests_requester_shift_id_fkey FOREIGN KEY (requester_shift_id) REFERENCES public.shifts(id);


--
-- Name: shift_swap_requests shift_swap_requests_target_employee_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.shift_swap_requests
    ADD CONSTRAINT shift_swap_requests_target_employee_id_fkey FOREIGN KEY (target_employee_id) REFERENCES public.employees(id);


--
-- Name: shift_swap_requests shift_swap_requests_target_shift_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.shift_swap_requests
    ADD CONSTRAINT shift_swap_requests_target_shift_id_fkey FOREIGN KEY (target_shift_id) REFERENCES public.shifts(id);


--
-- PostgreSQL database dump complete
--

\unrestrict 466aotRfTbVgA63yj32Og3nkP3vOhFZJi9A0zAXrcUyOWCDolTpN0XlzpoGJMkd

