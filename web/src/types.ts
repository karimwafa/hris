export interface AuthUser {
  user_id: string
  employee_id?: string
  employee_no?: string
  full_name?: string
  username: string
  role: 'EMPLOYEE' | 'SUPERVISOR' | 'HR_ADMIN' | 'PAYROLL_ADMIN' | 'SUPER_ADMIN'
}

export interface FactoryLocation {
  id: string
  code: string
  name: string
  address: string
  latitude: number
  longitude: number
  allowed_radius_meters: number
  max_gps_accuracy_meters: number
  timezone: string
}

export interface Department {
  id: string
  code: string
  name: string
  is_active: boolean
}

export interface Position {
  id: string
  code: string
  name: string
  level: number
  is_active: boolean
}

export interface Shift {
  id: string
  code: string
  name: string
  start_time: string
  end_time: string
  is_overnight: boolean
  break_minutes: number
  late_tolerance_minutes: number
  early_in_window_minutes: number
  late_out_window_minutes: number
  shift_allowance_amount: string
  is_active: boolean
}

export interface Employee {
  id: string
  user_id?: string
  username?: string
  employee_no: string
  full_name: string
  national_id_number?: string
  npwp?: string
  ptkp_status: string
  phone?: string
  department_id?: string
  department_name?: string
  position_id?: string
  position_name?: string
  default_location_id: string
  pay_group_id: string
  employment_type: string
  employment_status: string
  hire_date: string
  bpjs_kes_active: boolean
  bpjs_tk_active: boolean
  bank_name?: string
  bank_account_number?: string
  bank_account_holder?: string
  bound_device_id?: string
}

export interface ScheduleItem {
  id: string
  employee_id: string
  employee_no: string
  full_name: string
  work_date: string
  shift_id?: string
  shift_code?: string
  shift_name?: string
  is_day_off: boolean
  source: string
}

export interface AttendanceLog {
  id: string
  employee_id: string
  employee_no: string
  employee_name: string
  work_date: string
  shift_code: string
  log_type: 'CLOCK_IN' | 'CLOCK_OUT'
  captured_at: string
  latitude: number
  longitude: number
  distance_meters: number
  is_within_geofence: boolean
  is_mock_location: boolean
  selfie_url: string
  verification_status: 'VALID' | 'FLAGGED' | 'REJECTED'
  flag_reasons: string[]
  review_notes?: string
}

export interface DailyAttendance {
  id: string
  employee_id: string
  employee_no: string
  full_name: string
  work_date: string
  shift_code?: string
  clock_in_at?: string
  clock_out_at?: string
  attendance_status: string
  has_flagged_logs: boolean
  late_minutes: number
  early_leave_minutes: number
  effective_work_minutes: number
  approved_overtime_minutes: number
  is_locked_for_payroll: boolean
}

export interface LeaveRequest {
  id: string
  employee_id: string
  employee_no: string
  full_name: string
  leave_type_code: string
  leave_type_name: string
  start_date: string
  end_date: string
  total_days: number
  reason: string
  attachment_url?: string
  status: string
}

export interface OvertimeRequest {
  id: string
  employee_id: string
  employee_no: string
  full_name: string
  work_date: string
  start_at: string
  end_at: string
  planned_minutes: number
  approved_minutes?: number
  overtime_day_type: string
  reason: string
  status: string
}

export interface CorrectionRequest {
  id: string
  employee_id: string
  employee_no: string
  full_name: string
  work_date: string
  requested_clock_in?: string
  requested_clock_out?: string
  reason: string
  status: string
}

export interface PayGroup {
  id: string
  code: string
  name: string
  pay_frequency: 'MONTHLY' | 'BIWEEKLY' | 'WEEKLY' | 'DAILY'
  cutoff_start_day?: number
  cutoff_end_day?: number
  weekly_cutoff_day?: number
  payment_day_offset: number
  default_policy_id: string
  is_active: boolean
}

export interface PayrollPolicy {
  id: string
  code: string
  name: string
  effective_from: string
  overtime_calc_method: 'KEPMENAKER_173' | 'CUSTOM_DIVISOR' | 'FIXED_HOURLY'
  overtime_salary_basis: 'BASE_ONLY' | 'BASE_PLUS_FIXED'
  overtime_custom_divisor: string
  fixed_overtime_hourly_rate: string
  overtime_rounding_mode: 'EXACT_MINUTE' | 'FLOOR_15_MIN' | 'FLOOR_30_MIN' | 'ROUND_30_MIN'
  overtime_min_minutes: number
  absent_deduction_method: 'NONE' | 'DIVISOR_FIXED' | 'ACTUAL_WORKDAYS' | 'FIXED_AMOUNT'
  absent_deduction_divisor: number
  absent_fixed_amount: string
  prorate_method: string
  bpjs_kes_enabled: boolean
  bpjs_kes_emp_rate: string
  bpjs_kes_comp_rate: string
  bpjs_kes_salary_cap: string
  bpjs_tk_enabled: boolean
  bpjs_jht_emp_rate: string
  bpjs_jht_comp_rate: string
  bpjs_jp_emp_rate: string
  bpjs_jp_comp_rate: string
  bpjs_jp_salary_cap: string
  bpjs_jkk_comp_rate: string
  bpjs_jkm_comp_rate: string
  pph21_enabled: boolean
  pph21_scheme: 'EMPLOYEE_BORNE' | 'GROSS_UP'
  pph21_use_ter: boolean
  is_active: boolean
}

export interface SalaryComponent {
  id: string
  code: string
  name: string
  category: 'EARNING' | 'DEDUCTION' | 'EMPLOYER_CONTRIBUTION'
  calc_type: string
  is_taxable: boolean
  is_bpjs_base: boolean
  is_prorated: boolean
  sort_order: number
  is_active: boolean
}

export interface LoanItem {
  id: string
  employee_id: string
  employee_no: string
  full_name: string
  loan_date: string
  principal_amount: string
  total_installments: number
  installment_amount: string
  remaining_balance: string
  status: string
  notes?: string
}

export interface PayrollPeriod {
  id: string
  pay_group_id: string
  policy_id: string
  period_code: string
  name: string
  period_start_date: string
  period_end_date: string
  attendance_start_date: string
  attendance_end_date: string
  payment_date?: string
  status: string
}

export interface Payslip {
  id: string
  payroll_period_id: string
  period_code: string
  period_name: string
  employee_id: string
  employee_snapshot: Record<string, string>
  attendance_snapshot: Record<string, number | boolean>
  gross_earnings: string
  total_deductions: string
  bpjs_employee_total: string
  bpjs_company_total: string
  pph21_scheme_used: string
  pph21_allowance_amount: string
  pph21_amount: string
  net_pay: string
  status: string
}
