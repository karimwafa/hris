# PabrikHR — Sistem Absensi Multi-Shift & Payroll Pabrik

Monorepo lengkap sistem HRIS, Absensi Multi-Shift (Selfie + GPS Lock `FLAGGED`), dan Payroll Fleksibel untuk operasional pabrik.

## Isi Repository
- [`backend/`](backend/) — Backend REST API & Payroll Engine (Golang 1.22, PostgreSQL, Redis, PDF & XLSX exporter)
- [`web/`](web/) — Web Admin Dashboard (React 18 + TypeScript + Vite + Tailwind CSS v4)
- [`database/`](database/) — Export database PostgreSQL (`factory_payroll_dump.sql`) & panduan restore
- [`PRD.md`](PRD.md) — Product Requirements Document & Panduan Instalasi Lengkap di Server Baru (Docker Compose & aaPanel)

## Quick Start (Docker Compose)

```bash
git clone https://github.com/karimwafa/hris.git
cd hris
cp .env.example .env
# Edit .env (ganti POSTGRES_PASSWORD, DATABASE_URL, JWT_SECRET, ADMIN_PASSWORD)
docker compose up -d --build
docker compose exec api /app/seed-admin
```

Lihat detail lengkap arsitektur, role, fitur, dan instalasi aaPanel di [`PRD.md`](PRD.md).
