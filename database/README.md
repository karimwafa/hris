# Database Export (`factory_payroll`)

Folder ini berisi hasil export database PostgreSQL dari server produksi awal:

- `factory_payroll_dump.sql` — Hasil `pg_dump --no-owner --no-privileges --clean --if-exists --exclude-table-data=public.users` dari **PostgreSQL 18.7**.
  Berisi skema lengkap 30 tabel, seluruh indeks, serta seed master data (lokasi pabrik default, 4 shift termasuk Shift 3 overnight, jenis cuti, 20 komponen gaji, policy default Kepmenaker `/173`, 2 `pay_groups`, dan contoh bracket PPh 21 TER). Data tabel `users` sengaja dikosongkan demi keamanan; buat akun `SUPER_ADMIN` Anda setelah restore menggunakan CLI `seed-admin`.

## Cara Restore

### 1. Jika menggunakan PostgreSQL 17 / 18 (atau aaPanel PostgreSQL 18.7)
```bash
psql -h 127.0.0.1 -U payroll_app -d factory_payroll -f database/factory_payroll_dump.sql
```

### 2. Jika menggunakan PostgreSQL 13–16 (mis. `postgres:16-alpine` di Docker)
Karena `pg_dump` versi 18.7 menyertakan directive `\restrict` dan `SET transaction_timeout = 0;` yang hanya ada di PostgreSQL ≥ 17, gunakan file migrasi portabel di `backend/migrations/`:
```bash
psql -h 127.0.0.1 -U payroll_app -d factory_payroll \
  -f backend/migrations/000001_init_schema.up.sql \
  -f backend/migrations/000002_seed_defaults.up.sql
```
*(Jika menjalankan `docker compose up -d` dari root repo, kedua file migrasi tersebut otomatis dijalankan oleh `postgres:16-alpine` saat pertama kali dibuat.)*

### 3. Buat Akun `SUPER_ADMIN` Setelah Restore
```bash
docker compose exec api /app/seed-admin
```
*(atau `docker exec -e ADMIN_USERNAME=superadmin -e ADMIN_PASSWORD='PasswordKuat!' fp_api /app/seed-admin` pada mode aaPanel)*
