# Factory Attendance & Payroll Backend (Golang)

Backend modular monolith dengan **Golang**, **PostgreSQL 16**, **Redis**, dan **MinIO / Local Storage** untuk sistem absensi multi-shift pabrik (Android selfie + GPS lock `FLAGGED`) dan engine payroll fleksibel.

## Struktur Project

```text
factory-payroll/
├── cmd/
│   ├── api/main.go                      # Entrypoint HTTP server & graceful shutdown
│   └── seed-admin/main.go               # CLI bootstrap akun SUPER_ADMIN
├── migrations/
│   ├── 000001_init_schema.up.sql        # DDL lengkap 30 tabel PostgreSQL
│   ├── 000001_init_schema.down.sql
│   ├── 000002_seed_defaults.up.sql      # Seed shift, komponen gaji, policy fleksibel, pay groups, contoh TER
│   └── 000002_seed_defaults.down.sql
├── internal/
│   ├── auth/
│   │   ├── jwt.go                       # JWT access/refresh token + bcrypt password hashing
│   │   └── jwt_test.go
│   ├── config/config.go                 # Loader environment variable
│   ├── database/postgres.go             # Pool koneksi pgx/v5
│   ├── domain/                          # Model & konstanta bisnis (Attendance, Shift, Payroll)
│   ├── repository/
│   │   ├── errors.go
│   │   ├── auth_repo.go                 # Login, device binding, reset device + audit log
│   │   ├── attendance_repo.go           # Overnight shift resolver, clock-in/out, review FLAGGED
│   │   └── payroll_repo.go              # Load policy/tiers/TER, simpan snapshot payslip, approve, export bank
│   ├── service/
│   │   ├── attendance_service.go        # Haversine geofence, FLAGGED evaluator, overnight shift window
│   │   ├── attendance_service_test.go
│   │   ├── payroll_engine.go            # Tier lembur, denda telat fleksibel, PPh 21 TER (Employee Borne & Gross-Up)
│   │   ├── payroll_engine_test.go
│   │   ├── payroll_runner.go            # Batch kalkulasi payroll & streaming CSV transfer bank
│   │   └── payroll_runner_test.go
│   ├── storage/
│   │   └── storage.go                   # Abstraksi ObjectStorage & LocalStorage (validasi JPEG/PNG max 5MB)
│   └── transport/http/
│       ├── middleware.go                # AuthMiddleware, RequireRoles (RBAC), RequireMobileDevice
│       ├── response.go                  # Standar wrapper JSON API
│       ├── handlers.go                  # Handler Auth, Clock-In/Out, Review FLAGGED, Calculate/Approve/Export Payroll
│       └── router.go                    # Route mapping /api/v1/auth, /mobile, /admin
├── docker-compose.yml                   # PostgreSQL 16 + Redis + MinIO
├── Makefile
├── .env.example
└── go.mod
```

## Endpoint yang Sudah Aktif (Wired ke PostgreSQL)
- `GET /healthz`
- `POST /api/v1/auth/login`, `POST /api/v1/auth/refresh`, `GET /api/v1/auth/me`
- `POST /api/v1/mobile/attendance/clock-in`, `POST /api/v1/mobile/attendance/clock-out`
- `POST /api/v1/admin/employees/{id}/reset-device`
- `GET /api/v1/admin/attendance/logs`, `POST /api/v1/admin/attendance/logs/{id}/review`
- `POST /api/v1/admin/payroll/periods/{id}/calculate`, `POST /api/v1/admin/payroll/periods/{id}/approve`, `GET /api/v1/admin/payroll/periods/{id}/export/bank-csv`

## Cara Menjalankan (di Mesin dengan Go, Docker & golang-migrate)

1. Salin environment config:
   ```bash
   cp .env.example .env
   ```
2. Jalankan PostgreSQL, Redis, dan MinIO:
   ```bash
   docker compose up -d
   ```
3. Jalankan migrasi & seed database:
   ```bash
   migrate -path migrations -database "postgres://payroll:payroll_secret@localhost:5432/factory_payroll?sslmode=disable" up
   ```
4. Buat akun `SUPER_ADMIN` awal:
   ```bash
   ADMIN_USERNAME=admin ADMIN_PASSWORD=GantiPassword123! go run ./cmd/seed-admin
   ```
5. Download dependency Go & jalankan unit test:
   ```bash
   go mod tidy
   go test -v ./...
   ```
6. Jalankan API server:
   ```bash
   go run ./cmd/api
   ```
