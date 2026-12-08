-- 000002_seed_defaults.up.sql
-- Seed data awal untuk pabrik 1 lokasi, multi-shift, komponen gaji, kebijakan fleksibel & TER PPh 21

-- 1. Lokasi pabrik default (ubah koordinat via menu Admin)
INSERT INTO factory_locations (code, name, address, latitude, longitude, allowed_radius_meters, max_gps_accuracy_meters)
VALUES ('PABRIK-UTAMA', 'Pabrik Utama', 'Kawasan Industri (Atur via Menu Admin)', -6.2849000, 107.1452000, 100, 50)
ON CONFLICT (code) DO NOTHING;

-- 2. Departemen & Jabatan dasar
INSERT INTO departments (code, name) VALUES
    ('PROD', 'Produksi'),
    ('QC', 'Quality Control'),
    ('WH', 'Gudang & Logistik'),
    ('MAINT', 'Maintenance'),
    ('HRGA', 'HRD & Umum')
ON CONFLICT (code) DO NOTHING;

INSERT INTO positions (code, name, level) VALUES
    ('OPR', 'Operator Produksi', 1),
    ('LDR', 'Leader / Kepala Regu', 2),
    ('SPV', 'Supervisor Shift', 3),
    ('MGR', 'Manager Pabrik', 4),
    ('HR', 'HR & Payroll Staff', 3)
ON CONFLICT (code) DO NOTHING;

-- 3. Master Multi-Shift (termasuk Shift 3 lintas tengah malam)
INSERT INTO shifts (code, name, start_time, end_time, is_overnight, break_minutes, late_tolerance_minutes, shift_allowance_amount) VALUES
    ('S1', 'Shift 1 (Pagi)', '06:00:00', '14:00:00', FALSE, 60, 5, 0),
    ('S2', 'Shift 2 (Sore)', '14:00:00', '22:00:00', FALSE, 60, 5, 10000),
    ('S3', 'Shift 3 (Malam)', '22:00:00', '06:00:00', TRUE, 60, 5, 25000),
    ('NS', 'Non-Shift (Office)', '08:00:00', '17:00:00', FALSE, 60, 10, 0)
ON CONFLICT (code) DO NOTHING;

-- 4. Jenis Ketidakhadiran
INSERT INTO leave_types (code, name, is_paid, deducts_quota, affects_daily_allowance, requires_attachment, max_days_per_year) VALUES
    ('CT', 'Cuti Tahunan', TRUE, TRUE, TRUE, FALSE, 12),
    ('SKT', 'Sakit (Surat Dokter)', TRUE, FALSE, TRUE, TRUE, NULL),
    ('IZN', 'Izin Pribadi (Potong Gaji)', FALSE, FALSE, TRUE, FALSE, NULL),
    ('IZK', 'Izin Khusus (Menikah/Duka/Melahirkan)', TRUE, FALSE, FALSE, TRUE, NULL)
ON CONFLICT (code) DO NOTHING;

-- 5. Master Komponen Gaji
INSERT INTO salary_components (code, name, category, calc_type, is_taxable, is_bpjs_base, is_prorated, sort_order) VALUES
    ('BASIC_SALARY', 'Gaji Pokok', 'EARNING', 'FIXED', TRUE, TRUE, TRUE, 10),
    ('FIXED_ALLOWANCE', 'Tunjangan Jabatan / Tetap', 'EARNING', 'FIXED', TRUE, TRUE, TRUE, 20),
    ('MEAL_ALLOWANCE', 'Uang Makan Harian', 'EARNING', 'DAILY_ATTENDANCE', TRUE, FALSE, FALSE, 30),
    ('TRANSPORT_ALLOWANCE', 'Uang Transport Harian', 'EARNING', 'DAILY_ATTENDANCE', TRUE, FALSE, FALSE, 40),
    ('SHIFT_ALLOWANCE', 'Tunjangan Shift', 'EARNING', 'DAILY_ATTENDANCE', TRUE, FALSE, FALSE, 50),
    ('OVERTIME_PAY', 'Upah Lembur', 'EARNING', 'SYSTEM_OVERTIME', TRUE, FALSE, FALSE, 60),
    ('PPH21_ALLOWANCE', 'Tunjangan Pajak PPh 21 (Gross-Up)', 'EARNING', 'SYSTEM_PPH21', TRUE, FALSE, FALSE, 70),
    ('BONUS_MANUAL', 'Bonus / Insentif Lainnya', 'EARNING', 'MANUAL', TRUE, FALSE, FALSE, 80),

    ('LATE_PENALTY', 'Potongan Keterlambatan', 'DEDUCTION', 'MANUAL', FALSE, FALSE, FALSE, 210),
    ('ABSENT_DEDUCTION', 'Potongan Alfa / Izin Tidak Dibayar', 'DEDUCTION', 'MANUAL', FALSE, FALSE, FALSE, 220),
    ('BPJS_KES_EMP', 'BPJS Kesehatan (Karyawan 1%)', 'DEDUCTION', 'SYSTEM_BPJS', FALSE, FALSE, FALSE, 230),
    ('BPJS_JHT_EMP', 'BPJS Ketenagakerjaan JHT (2%)', 'DEDUCTION', 'SYSTEM_BPJS', FALSE, FALSE, FALSE, 240),
    ('BPJS_JP_EMP', 'BPJS Ketenagakerjaan JP (1%)', 'DEDUCTION', 'SYSTEM_BPJS', FALSE, FALSE, FALSE, 250),
    ('LOAN_INSTALLMENT', 'Potongan Cicilan Kasbon', 'DEDUCTION', 'SYSTEM_LOAN', FALSE, FALSE, FALSE, 260),
    ('PPH21_DEDUCTION', 'Potongan PPh 21', 'DEDUCTION', 'SYSTEM_PPH21', FALSE, FALSE, FALSE, 270),

    ('BPJS_KES_COMP', 'BPJS Kesehatan (Perusahaan 4%)', 'EMPLOYER_CONTRIBUTION', 'SYSTEM_BPJS', TRUE, FALSE, FALSE, 310),
    ('BPJS_JHT_COMP', 'BPJS JHT (Perusahaan 3.7%)', 'EMPLOYER_CONTRIBUTION', 'SYSTEM_BPJS', FALSE, FALSE, FALSE, 320),
    ('BPJS_JP_COMP', 'BPJS JP (Perusahaan 2%)', 'EMPLOYER_CONTRIBUTION', 'SYSTEM_BPJS', FALSE, FALSE, FALSE, 330),
    ('BPJS_JKK_COMP', 'BPJS JKK (Perusahaan)', 'EMPLOYER_CONTRIBUTION', 'SYSTEM_BPJS', TRUE, FALSE, FALSE, 340),
    ('BPJS_JKM_COMP', 'BPJS JKM (Perusahaan 0.3%)', 'EMPLOYER_CONTRIBUTION', 'SYSTEM_BPJS', TRUE, FALSE, FALSE, 350)
ON CONFLICT (code) DO NOTHING;

-- 6. Default Payroll Policy Fleksibel + Tier Kepmenaker + Contoh Rule Telat
WITH ins_policy AS (
    INSERT INTO payroll_policies (
        code, name, effective_from,
        overtime_calc_method, overtime_salary_basis, overtime_custom_divisor, overtime_rounding_mode, overtime_min_minutes,
        absent_deduction_method, absent_deduction_divisor, prorate_method,
        pph21_enabled, pph21_scheme, pph21_use_ter
    ) VALUES (
        'DEFAULT_FACTORY', 'Kebijakan Standar Pabrik (Kepmenaker + TER)', '2026-01-01',
        'KEPMENAKER_173', 'BASE_PLUS_FIXED', 173, 'FLOOR_30_MIN', 30,
        'DIVISOR_FIXED', 21, 'ACTUAL_WORKDAYS',
        TRUE, 'EMPLOYEE_BORNE', TRUE
    )
    ON CONFLICT (code) DO NOTHING
    RETURNING id
)
INSERT INTO overtime_rule_tiers (policy_id, day_type, from_hour, to_hour, multiplier)
SELECT id, v.day_type, v.from_hour, v.to_hour, v.multiplier
FROM ins_policy,
(VALUES
    ('WORKDAY', 0, 1, 1.5),
    ('WORKDAY', 1, NULL, 2.0),
    ('OFFDAY', 0, 8, 2.0),
    ('OFFDAY', 8, 9, 3.0),
    ('OFFDAY', 9, NULL, 4.0),
    ('HOLIDAY', 0, 8, 2.0),
    ('HOLIDAY', 8, 9, 3.0),
    ('HOLIDAY', 9, NULL, 4.0)
) AS v(day_type, from_hour, to_hour, multiplier);

INSERT INTO late_penalty_rules (policy_id, rule_target, calc_mode, min_minutes, max_minutes, block_minutes, penalty_amount, forfeit_component_code)
SELECT id, 'LATE', 'PER_MINUTE_FIXED', 1, 60, 1, 1000, NULL
FROM payroll_policies WHERE code = 'DEFAULT_FACTORY'
AND NOT EXISTS (
    SELECT 1 FROM late_penalty_rules r JOIN payroll_policies p ON p.id = r.policy_id WHERE p.code = 'DEFAULT_FACTORY'
);

-- 7. Dua Pay Group Default (Bulanan & Mingguan)
INSERT INTO pay_groups (code, name, pay_frequency, cutoff_start_day, cutoff_end_day, weekly_cutoff_day, payment_day_offset, default_policy_id)
SELECT 'STAFF_MONTHLY', 'Karyawan Bulanan (Cut-off 21-20)', 'MONTHLY', 21, 20, NULL, 5, id
FROM payroll_policies WHERE code = 'DEFAULT_FACTORY'
ON CONFLICT (code) DO NOTHING;

INSERT INTO pay_groups (code, name, pay_frequency, cutoff_start_day, cutoff_end_day, weekly_cutoff_day, payment_day_offset, default_policy_id)
SELECT 'OPERATOR_WEEKLY', 'Operator Mingguan (Cut-off Jumat)', 'WEEKLY', NULL, NULL, 5, 1, id
FROM payroll_policies WHERE code = 'DEFAULT_FACTORY'
ON CONFLICT (code) DO NOTHING;

-- 8. Contoh Bracket Awal PPh 21 TER (PP 58/2023) - lengkapi seluruh lapisan via seed/import CSV
INSERT INTO pph21_ter_rates (ter_category, min_gross, max_gross, effective_rate) VALUES
    ('A', 0, 5400000, 0.0000),
    ('A', 5400001, 5650000, 0.0025),
    ('A', 5650001, 5950000, 0.0050),
    ('A', 5950001, 6300000, 0.0075),
    ('A', 6300001, 6750000, 0.0100),
    ('A', 6750001, 7500000, 0.0125),
    ('A', 7500001, 8550000, 0.0150),
    ('A', 8550001, 9650000, 0.0175),
    ('A', 9650001, 10050000, 0.0200),
    ('A', 10050001, 10350000, 0.0225),
    ('B', 0, 6200000, 0.0000),
    ('B', 6200001, 6500000, 0.0025),
    ('B', 6500001, 6850000, 0.0050),
    ('B', 6850001, 7300000, 0.0075),
    ('B', 7300001, 9200000, 0.0100),
    ('B', 9200001, 10750000, 0.0150),
    ('C', 0, 6600000, 0.0000),
    ('C', 6600001, 6950000, 0.0025),
    ('C', 6950001, 7350000, 0.0050),
    ('C', 7350001, 7800000, 0.0075),
    ('C', 7800001, 8850000, 0.0100),
    ('C', 8850001, 9800000, 0.0125);
