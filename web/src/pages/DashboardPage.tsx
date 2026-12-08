import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { AlertTriangle, Users, Clock, Wallet, CheckSquare, MapPin } from 'lucide-react'
import { api } from '../lib/api'
import type {
  AttendanceLog,
  Employee,
  FactoryLocation,
  LeaveRequest,
  OvertimeRequest,
  PayrollPeriod,
} from '../types'

export default function DashboardPage() {
  const [employees, setEmployees] = useState<Employee[]>([])
  const [flagged, setFlagged] = useState<AttendanceLog[]>([])
  const [leaves, setLeaves] = useState<LeaveRequest[]>([])
  const [overtimes, setOvertimes] = useState<OvertimeRequest[]>([])
  const [periods, setPeriods] = useState<PayrollPeriod[]>([])
  const [location, setLocation] = useState<FactoryLocation | null>(null)
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    Promise.all([
      api.get<Employee[]>('/api/v1/admin/employees').catch(() => []),
      api.get<AttendanceLog[]>('/api/v1/admin/attendance/logs?status=FLAGGED&limit=50').catch(() => []),
      api.get<LeaveRequest[]>('/api/v1/admin/approvals/leaves?status=PENDING').catch(() => []),
      api.get<OvertimeRequest[]>('/api/v1/admin/approvals/overtimes?status=PENDING').catch(() => []),
      api.get<PayrollPeriod[]>('/api/v1/admin/payroll/periods').catch(() => []),
      api.get<FactoryLocation>('/api/v1/admin/factory-location').catch(() => null),
    ]).then(([emp, flg, lvs, ots, per, loc]) => {
      setEmployees(emp ?? [])
      setFlagged(flg ?? [])
      setLeaves(lvs ?? [])
      setOvertimes(ots ?? [])
      setPeriods(per ?? [])
      setLocation(loc)
      setLoading(false)
    })
  }, [])

  const cards = [
    {
      label: 'Karyawan Aktif',
      value: employees.filter((e) => e.employment_status === 'ACTIVE').length,
      icon: Users,
      color: 'bg-blue-50 text-blue-700',
      to: '/employees',
    },
    {
      label: 'Absensi FLAGGED',
      value: flagged.length,
      icon: AlertTriangle,
      color: flagged.length > 0 ? 'bg-amber-50 text-amber-700' : 'bg-emerald-50 text-emerald-700',
      to: '/attendance',
    },
    {
      label: 'Approval Cuti / Lembur',
      value: leaves.length + overtimes.length,
      icon: CheckSquare,
      color: 'bg-purple-50 text-purple-700',
      to: '/approvals',
    },
    {
      label: 'Periode Payroll',
      value: periods.length,
      icon: Wallet,
      color: 'bg-emerald-50 text-emerald-700',
      to: '/payroll',
    },
  ]

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-bold text-slate-900">Dashboard Operasional Pabrik</h1>
        <p className="text-sm text-slate-500">Ringkasan absensi multi-shift, antrean review GPS/selfie, dan payroll.</p>
      </div>

      {loading ? (
        <div className="text-sm text-slate-500">Memuat data...</div>
      ) : (
        <>
          <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
            {cards.map((c) => {
              const Icon = c.icon
              return (
                <Link
                  key={c.label}
                  to={c.to}
                  className="bg-white rounded-xl border border-slate-200 p-5 hover:shadow-md transition flex items-center justify-between"
                >
                  <div>
                    <div className="text-xs font-medium text-slate-500">{c.label}</div>
                    <div className="text-3xl font-bold text-slate-900 mt-1">{c.value}</div>
                  </div>
                  <div className={`w-11 h-11 rounded-xl flex items-center justify-center ${c.color}`}>
                    <Icon className="w-5 h-5" />
                  </div>
                </Link>
              )
            })}
          </div>

          <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
            <div className="bg-white rounded-xl border border-slate-200 p-5">
              <div className="flex items-center justify-between mb-4">
                <h2 className="font-semibold text-slate-900 flex items-center gap-2">
                  <MapPin className="w-4 h-4 text-emerald-600" />
                  Geofence Lokasi Pabrik
                </h2>
                <Link to="/employees" className="text-xs text-emerald-600 font-medium hover:underline">
                  Ubah Lokasi
                </Link>
              </div>
              {location ? (
                <div className="text-sm space-y-1.5 text-slate-600">
                  <div>
                    <span className="font-medium text-slate-800">{location.name}</span> ({location.code})
                  </div>
                  <div>Koordinat: {location.latitude}, {location.longitude}</div>
                  <div>Radius Lock: {location.allowed_radius_meters} meter (Max akurasi {location.max_gps_accuracy_meters} m)</div>
                  <div>Zona Waktu: {location.timezone}</div>
                </div>
              ) : (
                <div className="text-sm text-slate-500">Lokasi pabrik belum tersedia.</div>
              )}
            </div>

            <div className="bg-white rounded-xl border border-slate-200 p-5">
              <div className="flex items-center justify-between mb-4">
                <h2 className="font-semibold text-slate-900 flex items-center gap-2">
                  <Clock className="w-4 h-4 text-amber-600" />
                  Antrean Review Absensi FLAGGED
                </h2>
                <Link to="/attendance" className="text-xs text-emerald-600 font-medium hover:underline">
                  Lihat Semua
                </Link>
              </div>
              {flagged.length === 0 ? (
                <div className="text-sm text-slate-500">Tidak ada absensi FLAGGED yang menunggu review.</div>
              ) : (
                <div className="space-y-2">
                  {flagged.slice(0, 5).map((item) => (
                    <div key={item.id} className="flex items-center justify-between text-sm py-2 border-b border-slate-100 last:border-0">
                      <div>
                        <div className="font-medium text-slate-800">{item.employee_name} ({item.employee_no})</div>
                        <div className="text-xs text-slate-500">
                          {item.work_date} • {item.log_type} • {item.flag_reasons.join(', ')}
                        </div>
                      </div>
                      <span className="text-xs px-2 py-0.5 rounded-full bg-amber-100 text-amber-800 font-medium">
                        {Math.round(item.distance_meters)} m
                      </span>
                    </div>
                  ))}
                </div>
              )}
            </div>
          </div>
        </>
      )}
    </div>
  )
}
