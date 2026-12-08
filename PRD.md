# Product Requirements Document (PRD) & Panduan Instalasi Server
## PabrikHR — Sistem Absensi Multi-Shift & Payroll Pabrik

- **Versi Dokumen:** 1.0
- **Target Operasional:** Pabrik 1 lokasi dengan pola kerja multi-shift (termasuk shift malam lintas hari) & kapasitas 700+ karyawan
- **Stack Teknologi:** Golang 1.22 (`chi/v5`, `pgx/v5`, `shopspring/decimal`, `fpdf`, `excelize`), React 18 + TypeScript + Vite + Tailwind CSS v4, PostgreSQL 13–18, Redis, Docker, Nginx

---

## 1. Latar Belakang & Tujuan Produk

Operasional pabrik memiliki kebutuhan khusus yang sering tidak tertangani oleh aplikasi absensi kantor biasa:
1. **Multi-Shift Lintas Tengah Malam:** Shift malam (mis. `22:00–06:00`) melewati pergantian tanggal, sehingga absen masuk dan absen pulang harus terikat ke `work_date` shift tersebut, bukan tanggal kalender mentah.
2. **Kontrol Kehadiran Lapangan (Android Selfie + GPS Lock):** Mencegah titip absen melalui penguncian perangkat (*device binding*), foto selfie kamera langsung, dan deteksi koordinat GPS pabrik serta deteksi lokasi palsu (*mock location*).
3. **Anomali Tidak Dibuang (`FLAGGED`):** Jika GPS meleset di luar radius atau terdeteksi *mock location*, absensi tetap dicatat dengan status `FLAGGED` beserta alasan flag (`OUT_OF_GEOFENCE`, `MOCK_LOCATION`, `LOW_GPS_ACCURACY`, `DEVICE_MISMATCH`) agar dapat diverifikasi Supervisor/HR.
4. **Aturan Payroll Fleksibel via Menu Aplikasi:** Siklus gaji (bulanan/mingguan/harian), rumus lembur, aturan denda telat, potongan alfa, BPJS, hingga skema PPh 21 (`EMPLOYEE_BORNE` vs `GROSS_UP`) dapat dikonfigurasi tanpa mengubah kode program.

---

## 2. Role Pengguna (RBAC)

| Role | Hak Akses Utama |
|---|---|
| `EMPLOYEE` | Akses API Mobile Android: absen masuk/pulang (selfie + GPS), lihat jadwal shift, ajukan cuti/izin/sakit, lembur, koreksi absen, tukar shift, lihat & unduh PDF slip gaji. |
| `SUPERVISOR` | Akses Web Admin operasional: monitoring absensi harian, review antrean `FLAGGED`, approval cuti/lembur/koreksi absen, penjadwalan shift. |
| `HR_ADMIN` | Seluruh hak `SUPERVISOR` + kelola master lokasi pabrik, karyawan, reset *device binding*, struktur gaji, dan konfigurasi aturan payroll. |
| `PAYROLL_ADMIN` | Kelola `pay_groups`, `payroll_policies`, kasbon, jalankan kalkulasi payroll, penyesuaian slip gaji, approve/lock, mark paid, export CSV bank & Rekap XLSX. |
| `SUPER_ADMIN` | Akses penuh seluruh sistem. |

---

## 3. Ruang Lingkup Fitur (Functional Requirements)

### 3.1 Manajemen Pabrik, Karyawan & Multi-Shift
- Pengaturan koordinat pabrik (`latitude`, `longitude`, `allowed_radius_meters`, `max_gps_accuracy_meters`, `timezone`).
- Master Departemen, Jabatan, dan Data Karyawan (NIK, NPWP, PTKP, status BPJS, rekening bank, `pay_group_id`).
- *Device Binding* otomatis saat login pertama karyawan di Android + fitur **Reset HP** oleh HR dengan pencatatan ke `audit_logs`.
- Master Shift (`start_time`, `end_time`, `is_overnight`, toleransi telat, jendela tap masuk/pulang, tunjangan shift) dan penjadwalan massal (*bulk assign*).

### 3.2 Absensi, Ketidakhadiran & Lembur
- Endpoint `clock-in` dan `clock-out` berbasis `multipart/form-data` (validasi JPEG/PNG maks 5 MB).
- Pencatatan `attendance_logs` (`VALID`, `FLAGGED`, `REJECTED`) dan rekap otomatis ke `daily_attendances` (`PRESENT`, `LATE`, `ABSENT`, `LEAVE`, `SICK`, `PERMIT`, `OFF`, `INCOMPLETE`).
- Pengajuan & approval Cuti/Sakit/Izin (termasuk pemotongan saldo `leave_balances` otomatis), Lembur, Koreksi Absensi, dan Tukar Shift.

### 3.3 Payroll Engine Fleksibel & Pelaporan
- **Multi Pay Group:** Bulanan (mis. cut-off tgl 21–20), Mingguan, Dua Mingguan, atau Harian.
- **Rumus Lembur:** `KEPMENAKER_173` (`upah / 173`), `CUSTOM_DIVISOR`, atau `FIXED_HOURLY`, dengan pembulatan (`EXACT_MINUTE`, `FLOOR_15_MIN`, `FLOOR_30_MIN`, `ROUND_30_MIN`) serta tier pengali per `WORKDAY`/`OFFDAY`/`HOLIDAY`.
- **Aturan Telat & Pulang Cepat:** Per menit, per blok menit, flat tier, proporsional gaji, atau menggugurkan tunjangan harian (`FORFEIT_ALLOWANCE`, misal hangus uang makan).
- **BPJS Kesehatan & Ketenagakerjaan:** Rate karyawan & perusahaan serta batas atas upah (*salary cap*) dapat diatur di policy.
- **PPh 21 (2 Pilihan):** `EMPLOYEE_BORNE` (potong karyawan via TER PP 58/2023) dan `GROSS_UP` (tunjangan pajak ditanggung perusahaan dengan iterasi konvergensi).
- **Kasbon Karyawan:** Potongan cicilan otomatis saat `Mark Paid`.
- **Immutable Payslip & Export:** Snapshot karyawan & absensi disimpan di `payslips`, tersedia unduh **PDF Slip Gaji**, **CSV Transfer Bank**, dan **Rekap Excel (`.xlsx`)**.

---

## 4. Spesifikasi Server Minimum (untuk ~700 Karyawan)

| Komponen | Minimum | Rekomendasi (700 Karyawan) |
|---|---|---|
| **CPU** | 2 vCPU | 4–6 vCPU |
| **RAM** | 2 GB | 4–8 GB |
| **Disk** | 20 GB SSD | 40+ GB SSD *(asumsi selfie dikompresi 60–150 KB di HP)* |
| **OS** | Linux (AlmaLinux / Ubuntu / Debian) | Ubuntu 22.04/24.04 atau AlmaLinux 9 |
| **Software** | Docker + Docker Compose v2 | Docker + Nginx + SSL (Let's Encrypt) |

---

## 5. Panduan Instalasi di Server Baru

Tersedia **2 metode instalasi**: **Opsi A (Standalone Docker Compose)** untuk server Linux bersih, atau **Opsi B (aaPanel + PostgreSQL + Nginx)** jika server memakai panel aaPanel.

### Opsi A — Instalasi Cepat via Docker Compose (Direkomendasikan untuk Server Baru)

1. **Install Docker & Docker Compose** di server Linux Anda, lalu clone repository:
   ```bash
   git clone https://github.com/karimwafa/hris.git
   cd hris
   ```

2. **Siapkan file environment (`.env`):**
   ```bash
   cp .env.example .env
   nano .env
   ```
   Pastikan mengubah nilai berikut dengan password/secret acak yang kuat:
   - `POSTGRES_PASSWORD` dan password pada `DATABASE_URL` (gunakan host `postgres`, mis. `postgres://payroll_app:PASSWORD_ANDA@postgres:5432/factory_payroll?sslmode=disable`)
   - `JWT_SECRET` (minimal 32 karakter acak)
   - `ADMIN_USERNAME` dan `ADMIN_PASSWORD`

3. **Build dan jalankan seluruh service** (`postgres`, `redis`, `api`, `web`):
   ```bash
   docker compose up -d --build
   ```
   *PostgreSQL container (`postgres:16-alpine`) otomatis mengeksekusi `backend/migrations/000001_init_schema.up.sql` dan `000002_seed_defaults.up.sql` saat pertama kali dibuat.*

4. **Buat akun `SUPER_ADMIN` pertama:**
   ```bash
   docker compose exec api /app/seed-admin
   ```
   *(Command ini membaca `ADMIN_USERNAME` dan `ADMIN_PASSWORD` dari `.env`.)*

5. **Verifikasi instalasi:**
   ```bash
   curl http://127.0.0.1/healthz
   ```
   Harus merespons `{"success":true,"message":"OK","data":{"service":"factory-payroll-api","status":"healthy"}}`.
   Buka browser ke `http://<IP-SERVER>/` dan login dengan akun `SUPER_ADMIN` yang baru dibuat.

---

### Opsi B — Instalasi di Server aaPanel (PostgreSQL Host + Nginx Reverse Proxy)

1. **Di aaPanel:**
   - Install **Docker Manager**, **PostgreSQL** (disarankan v16–18), dan **Nginx**.
   - Buat database `factory_payroll` dan user `payroll_app` (atau lewat CLI `psql`).

2. **Clone repo & restore database:**
   ```bash
   git clone https://github.com/karimwafa/hris.git
   cd hris
   ```
   - Jika PostgreSQL aaPanel Anda versi **17/18**:
     ```bash
     /www/server/pgsql/bin/psql -h 127.0.0.1 -U payroll_app -d factory_payroll -f database/factory_payroll_dump.sql
     ```
   - Jika PostgreSQL versi **13–16**:
     ```bash
     psql -h 127.0.0.1 -U payroll_app -d factory_payroll \
       -f backend/migrations/000001_init_schema.up.sql \
       -f backend/migrations/000002_seed_defaults.up.sql
     ```

3. **Siapkan `.env` untuk koneksi host (`127.0.0.1`):**
   ```bash
   cp .env.example .env
   nano .env
   ```
   Set `DATABASE_URL=postgres://payroll_app:PASSWORD_ANDA@127.0.0.1:5432/factory_payroll?sslmode=disable` dan `REDIS_ADDR=127.0.0.1:6379`.

4. **Jalankan container `redis`, `api`, dan `web` dengan compose aaPanel:**
   ```bash
   docker compose -f docker-compose.aapanel.yml up -d --build
   docker exec -e ADMIN_USERNAME=superadmin -e ADMIN_PASSWORD='PasswordKuatAnda!' fp_api /app/seed-admin
   ```

5. **Pasang Reverse Proxy & SSL di aaPanel:**
   - Di menu **Website → Add Site**, tambahkan domain Anda (mis. `hris.pabrikanda.com`) dan aktifkan SSL Let's Encrypt.
   - Masuk ke konfigurasi Nginx site tersebut, masukkan blok lokasi dari [backend/deploy/aapanel-nginx.conf](backend/deploy/aapanel-nginx.conf).
   - **Penting:** Pastikan `proxy_cache off;` selalu terpasang pada blok `location /api/` dan `location /`, karena `/www/server/nginx/conf/proxy.conf` bawaan aaPanel mengaktifkan `proxy_cache cache_one;` secara global.

---

## 6. Checklist Konfigurasi Setelah Server Aktif

1. **Ganti Password Admin:** Login ke Web Admin atau panggil `PUT /api/v1/auth/password`.
2. **Atur Koordinat GPS Pabrik:** Buka menu **Karyawan & Pabrik** → ubah `latitude`, `longitude`, dan `allowed_radius_meters` sesuai titik gerbang/area absensi pabrik.
3. **Sesuaikan Shift & Kalender Kerja:** Buka menu **Multi-Shift & Jadwal** untuk menyesuaikan jam Shift 1/2/3 dan hari libur nasional di `work_calendars`.
4. **Lengkapi Tabel TER PPh 21:** `000002_seed_defaults.up.sql` menyertakan contoh bracket awal pada `pph21_ter_rates`; lengkapi seluruh lapisan kategori A, B, C sesuai PP 58/2023 sebelum menjalankan payroll produksi.
5. **Atur Pay Group & Kebijakan Payroll:** Buka menu **Aturan Fleksibel** untuk mengatur tanggal cut-off, pengali lembur, denda telat, rate BPJS, dan pilihan skema PPh 21 (`EMPLOYEE_BORNE` atau `GROSS_UP`).
6. **Kompresi Selfie di Client Android:** Saat menghubungkan aplikasi Android ke API `/api/v1/mobile/attendance/clock-in` dan `clock-out`, kompres foto selfie di sisi klien (~60–150 KB, JPEG) agar hemat bandwidth dan storage server.
