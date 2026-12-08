import { useEffect, useState } from 'react'
import { Check, X, AlertTriangle, MapPin } from 'lucide-react'
import { api } from '../lib/api'
import type { AttendanceLog, DailyAttendance } from '../types'

export default function AttendancePage() {
  const [tab, setTab] = useState<'flagged' | 'daily'>('flagged')
  const [statusFilter, setStatusFilter] = useState('FLAGGED')
  const [logs, setLogs] = useState<AttendanceLog[]>([])
  const [daily, setDaily] = useState<DailyAttendance[]>([])
  const [from, setFrom] = useState(() => new Date(new Date().setDate(1)).toISOString().slice(0, 10))
  const [to, setTo] = useState(() => new Date().toISOString().slice(0, 10))
  const [notes, setNotes] = useState<Record<string, string>>({})
  const [msg, setMsg] = useState('')

  const loadLogs = async (status = statusFilter) => {
    const res = await api.get<AttendanceLog[]>(`/api/v1/admin/attendance/logs?status=${status}&limit=100`)
    setLogs(res ?? [])
  }

  const loadDaily = async () => {
    const res = await api.get<DailyAttendance[]>(`/api/v1/admin/attendance/daily?from=${from}&to=${to}`)
    setDaily(res ?? [])
  }

  useEffect(() => {
    if (tab === 'flagged') loadLogs(statusFilter)
    else loadDaily()
  }, [tab, statusFilter])

  const reviewLog = async (id: string, decision: 'VALID' | 'REJECTED') => {
    setMsg('')
    await api.post(`/api/v1/admin/attendance/logs/${id}/review`, {
      decision,
      review_notes: notes[id] || '',
    })
    setMsg(`Log absensi berhasil ditandai ${decision}.`)
    await loadLogs(statusFilter)
  }

  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-2xl font-bold text-slate-900">Monitoring Absensi & Review FLAGGED</h1>
          <p className="text-sm text-slate-500">Verifikasi selfie & GPS lock karyawan serta pantau rekap harian.</p>
        </div>
        <div className="flex bg-white border border-slate-200 rounded-lg p-1">
          <button
            onClick={() => setTab('flagged')}
            className={`px-3 py-1.5 rounded-md text-sm font-medium cursor-pointer ${
              tab === 'flagged' ? 'bg-slate-900 text-white' : 'text-slate-600'
            }`}
          >
            Log Selfie & GPS
          </button>
          <button
            onClick={() => setTab('daily')}
            className={`px-3 py-1.5 rounded-md text-sm font-medium cursor-pointer ${
              tab === 'daily' ? 'bg-slate-900 text-white' : 'text-slate-600'
            }`}
          >
            Rekap Harian
          </button>
        </div>
      </div>

      {msg && <div className="p-3 rounded-lg bg-emerald-50 border border-emerald-200 text-emerald-800 text-sm">{msg}</div>}

      {tab === 'flagged' ? (
        <div className="space-y-4">
          <div className="flex items-center gap-2">
            {['FLAGGED', 'VALID', 'REJECTED', ''].map((st) => (
              <button
                key={st || 'ALL'}
                onClick={() => setStatusFilter(st)}
                className={`px-3 py-1.5 rounded-lg text-xs font-semibold border cursor-pointer ${
                  statusFilter === st
                    ? 'bg-emerald-600 text-white border-emerald-600'
                    : 'bg-white text-slate-700 border-slate-200'
                }`}
              >
                {st || 'SEMUA'}
              </button>
            ))}
          </div>

          {logs.length === 0 ? (
            <div className="bg-white rounded-xl border border-slate-200 p-8 text-center text-sm text-slate-500">
              Tidak ada data log untuk filter ini.
            </div>
          ) : (
            <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
              {logs.map((l) => (
                <div key={l.id} className="bg-white rounded-xl border border-slate-200 p-4 flex gap-4">
                  <img
                    src={l.selfie_url}
                    alt={l.employee_name}
                    className="w-24 h-28 object-cover rounded-lg bg-slate-100 shrink-0"
                  />
                  <div className="flex-1 min-w-0 space-y-2">
                    <div className="flex items-start justify-between gap-2">
                      <div>
                        <div className="font-semibold text-slate-900">{l.employee_name}</div>
                        <div className="text-xs text-slate-500">{l.employee_no} • Shift {l.shift_code || '-'} • {l.log_type}</div>
                      </div>
                      <span
                        className={`text-[11px] font-bold px-2 py-0.5 rounded-full ${
                          l.verification_status === 'FLAGGED'
                            ? 'bg-amber-100 text-amber-800'
                            : l.verification_status === 'VALID'
                              ? 'bg-emerald-100 text-emerald-800'
                              : 'bg-rose-100 text-rose-800'
                        }`}
                      >
                        {l.verification_status}
                      </span>
                    </div>

                    <div className="text-xs text-slate-600 flex items-center gap-1">
                      <MapPin className="w-3.5 h-3.5 text-slate-400" />
                      Jarak {Math.round(l.distance_meters)} m ({l.latitude.toFixed(5)}, {l.longitude.toFixed(5)})
                    </div>

                    {l.flag_reasons?.length > 0 && (
                      <div className="flex flex-wrap gap-1">
                        {l.flag_reasons.map((f) => (
                          <span key={f} className="inline-flex items-center gap-1 text-[11px] px-2 py-0.5 rounded bg-amber-50 text-amber-800 border border-amber-200">
                            <AlertTriangle className="w-3 h-3" /> {f}
                          </span>
                        ))}
                      </div>
                    )}

                    {l.verification_status === 'FLAGGED' && (
                      <div className="pt-1 space-y-2">
                        <input
                          type="text"
                          placeholder="Catatan review (opsional)"
                          value={notes[l.id] || ''}
                          onChange={(e) => setNotes({ ...notes, [l.id]: e.target.value })}
                          className="w-full px-2.5 py-1.5 text-xs border border-slate-300 rounded-md"
                        />
                        <div className="flex gap-2">
                          <button
                            onClick={() => reviewLog(l.id, 'VALID')}
                            className="flex-1 flex items-center justify-center gap-1 py-1.5 bg-emerald-600 hover:bg-emerald-700 text-white rounded-md text-xs font-semibold cursor-pointer"
                          >
                            <Check className="w-3.5 h-3.5" /> Terima (VALID)
                          </button>
                          <button
                            onClick={() => reviewLog(l.id, 'REJECTED')}
                            className="flex-1 flex items-center justify-center gap-1 py-1.5 bg-rose-600 hover:bg-rose-700 text-white rounded-md text-xs font-semibold cursor-pointer"
                          >
                            <X className="w-3.5 h-3.5" /> Tolak (REJECTED)
                          </button>
                        </div>
                      </div>
                    )}
                  </div>
                </div>
              ))}
            </div>
          )}
        </div>
      ) : (
        <div className="bg-white rounded-xl border border-slate-200 overflow-hidden">
          <div className="p-4 border-b border-slate-200 flex flex-wrap items-center gap-3">
            <input type="date" value={from} onChange={(e) => setFrom(e.target.value)} className="px-3 py-1.5 border border-slate-300 rounded-lg text-sm" />
            <span className="text-sm text-slate-400">s/d</span>
            <input type="date" value={to} onChange={(e) => setTo(e.target.value)} className="px-3 py-1.5 border border-slate-300 rounded-lg text-sm" />
            <button onClick={loadDaily} className="px-4 py-1.5 bg-slate-900 text-white rounded-lg text-sm font-medium cursor-pointer">
              Tampilkan
            </button>
          </div>
          <div className="overflow-x-auto">
            <table className="w-full text-sm">
              <thead className="bg-slate-50 text-slate-600 text-xs uppercase">
                <tr>
                  <th className="px-4 py-3 text-left">Tanggal</th>
                  <th className="px-4 py-3 text-left">Karyawan</th>
                  <th className="px-4 py-3 text-left">Shift</th>
                  <th className="px-4 py-3 text-left">Status</th>
                  <th className="px-4 py-3 text-right">Telat</th>
                  <th className="px-4 py-3 text-right">Lembur</th>
                  <th className="px-4 py-3 text-center">Flag / Lock</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-100">
                {daily.map((d) => (
                  <tr key={d.id}>
                    <td className="px-4 py-3 font-mono text-xs">{d.work_date}</td>
                    <td className="px-4 py-3">
                      <div className="font-medium">{d.full_name}</div>
                      <div className="text-xs text-slate-500">{d.employee_no}</div>
                    </td>
                    <td className="px-4 py-3">{d.shift_code || '-'}</td>
                    <td className="px-4 py-3">
                      <span className="px-2 py-0.5 rounded-full text-xs font-semibold bg-slate-100 text-slate-800">
                        {d.attendance_status}
                      </span>
                    </td>
                    <td className="px-4 py-3 text-right">{d.late_minutes} mnt</td>
                    <td className="px-4 py-3 text-right">{d.approved_overtime_minutes} mnt</td>
                    <td className="px-4 py-3 text-center text-xs">
                      {d.has_flagged_logs && <span className="text-amber-700 font-semibold mr-2">FLAGGED</span>}
                      {d.is_locked_for_payroll ? <span className="text-emerald-700 font-semibold">LOCKED</span> : '-'}
                    </td>
                  </tr>
                ))}
                {daily.length === 0 && (
                  <tr><td colSpan={7} className="px-4 py-8 text-center text-slate-500">Belum ada data absensi pada rentang ini.</td></tr>
                )}
              </tbody>
            </table>
          </div>
        </div>
      )}
    </div>
  )
}
