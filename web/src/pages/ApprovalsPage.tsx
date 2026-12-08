import { useEffect, useState } from 'react'
import { Check, X } from 'lucide-react'
import { api } from '../lib/api'
import type { CorrectionRequest, LeaveRequest, OvertimeRequest } from '../types'

export default function ApprovalsPage() {
  const [tab, setTab] = useState<'leaves' | 'overtimes' | 'corrections'>('leaves')
  const [leaves, setLeaves] = useState<LeaveRequest[]>([])
  const [overtimes, setOvertimes] = useState<OvertimeRequest[]>([])
  const [corrections, setCorrections] = useState<CorrectionRequest[]>([])
  const [otMinutes, setOtMinutes] = useState<Record<string, string>>({})
  const [msg, setMsg] = useState('')

  const loadAll = async () => {
    const [l, o, c] = await Promise.all([
      api.get<LeaveRequest[]>('/api/v1/admin/approvals/leaves'),
      api.get<OvertimeRequest[]>('/api/v1/admin/approvals/overtimes'),
      api.get<CorrectionRequest[]>('/api/v1/admin/approvals/corrections'),
    ])
    setLeaves(l ?? [])
    setOvertimes(o ?? [])
    setCorrections(c ?? [])
  }

  useEffect(() => {
    loadAll()
  }, [])

  const decideLeave = async (id: string, decision: 'APPROVED' | 'REJECTED') => {
    await api.post(`/api/v1/admin/approvals/leaves/${id}/decide`, { decision, reason: '' })
    setMsg(`Pengajuan cuti/izin ditandai ${decision}.`)
    await loadAll()
  }

  const decideOvertime = async (id: string, decision: 'APPROVED' | 'REJECTED', planned: number) => {
    const approved_minutes = decision === 'APPROVED' ? Number(otMinutes[id] || planned) : undefined
    await api.post(`/api/v1/admin/approvals/overtimes/${id}/decide`, { decision, approved_minutes, reason: '' })
    setMsg(`Pengajuan lembur ditandai ${decision}.`)
    await loadAll()
  }

  const decideCorrection = async (id: string, decision: 'APPROVED' | 'REJECTED') => {
    await api.post(`/api/v1/admin/approvals/corrections/${id}/decide`, { decision, reason: '' })
    setMsg(`Koreksi absensi ditandai ${decision}.`)
    await loadAll()
  }

  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-2xl font-bold text-slate-900">Approval Ketidakhadiran, Lembur & Koreksi</h1>
          <p className="text-sm text-slate-500">Persetujuan langsung tersinkron ke rekap harian dan saldo cuti.</p>
        </div>
        <div className="flex bg-white border border-slate-200 rounded-lg p-1">
          {([
            ['leaves', `Cuti/Izin (${leaves.filter((x) => x.status === 'PENDING').length})`],
            ['overtimes', `Lembur (${overtimes.filter((x) => x.status === 'PENDING').length})`],
            ['corrections', `Koreksi (${corrections.filter((x) => x.status === 'PENDING').length})`],
          ] as const).map(([key, label]) => (
            <button
              key={key}
              onClick={() => setTab(key)}
              className={`px-3 py-1.5 rounded-md text-sm font-medium cursor-pointer ${
                tab === key ? 'bg-slate-900 text-white' : 'text-slate-600'
              }`}
            >
              {label}
            </button>
          ))}
        </div>
      </div>

      {msg && <div className="p-3 rounded-lg bg-emerald-50 border border-emerald-200 text-emerald-800 text-sm">{msg}</div>}

      <div className="bg-white rounded-xl border border-slate-200 overflow-x-auto">
        {tab === 'leaves' && (
          <table className="w-full text-sm">
            <thead className="bg-slate-50 text-xs uppercase text-slate-600">
              <tr>
                <th className="px-4 py-3 text-left">Karyawan</th>
                <th className="px-4 py-3 text-left">Jenis</th>
                <th className="px-4 py-3 text-left">Tanggal</th>
                <th className="px-4 py-3 text-left">Alasan</th>
                <th className="px-4 py-3 text-center">Status</th>
                <th className="px-4 py-3 text-right">Aksi</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-100">
              {leaves.map((l) => (
                <tr key={l.id}>
                  <td className="px-4 py-3 font-medium">{l.employee_no} — {l.full_name}</td>
                  <td className="px-4 py-3">{l.leave_type_name}</td>
                  <td className="px-4 py-3 text-xs font-mono">{l.start_date} s/d {l.end_date} ({l.total_days} hr)</td>
                  <td className="px-4 py-3 text-xs text-slate-600">{l.reason}</td>
                  <td className="px-4 py-3 text-center text-xs font-semibold">{l.status}</td>
                  <td className="px-4 py-3 text-right space-x-1">
                    {l.status === 'PENDING' && (
                      <>
                        <button onClick={() => decideLeave(l.id, 'APPROVED')} className="inline-flex items-center gap-1 px-2.5 py-1 bg-emerald-600 text-white rounded text-xs cursor-pointer"><Check className="w-3 h-3" /> Approve</button>
                        <button onClick={() => decideLeave(l.id, 'REJECTED')} className="inline-flex items-center gap-1 px-2.5 py-1 bg-rose-600 text-white rounded text-xs cursor-pointer"><X className="w-3 h-3" /> Tolak</button>
                      </>
                    )}
                  </td>
                </tr>
              ))}
              {leaves.length === 0 && <tr><td colSpan={6} className="px-4 py-8 text-center text-slate-500">Belum ada pengajuan cuti/izin.</td></tr>}
            </tbody>
          </table>
        )}

        {tab === 'overtimes' && (
          <table className="w-full text-sm">
            <thead className="bg-slate-50 text-xs uppercase text-slate-600">
              <tr>
                <th className="px-4 py-3 text-left">Karyawan</th>
                <th className="px-4 py-3 text-left">Tanggal / Tipe</th>
                <th className="px-4 py-3 text-left">Rencana</th>
                <th className="px-4 py-3 text-left">Alasan</th>
                <th className="px-4 py-3 text-center">Status</th>
                <th className="px-4 py-3 text-right">Menit Disetujui & Aksi</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-100">
              {overtimes.map((o) => (
                <tr key={o.id}>
                  <td className="px-4 py-3 font-medium">{o.employee_no} — {o.full_name}</td>
                  <td className="px-4 py-3 text-xs">{o.work_date} ({o.overtime_day_type})</td>
                  <td className="px-4 py-3 text-xs">{o.planned_minutes} menit</td>
                  <td className="px-4 py-3 text-xs text-slate-600">{o.reason}</td>
                  <td className="px-4 py-3 text-center text-xs font-semibold">{o.status}</td>
                  <td className="px-4 py-3 text-right space-x-1">
                    {o.status === 'PENDING' && (
                      <div className="inline-flex items-center gap-1">
                        <input
                          type="number"
                          className="w-20 px-2 py-1 border border-slate-300 rounded text-xs"
                          placeholder={String(o.planned_minutes)}
                          value={otMinutes[o.id] || ''}
                          onChange={(e) => setOtMinutes({ ...otMinutes, [o.id]: e.target.value })}
                        />
                        <button onClick={() => decideOvertime(o.id, 'APPROVED', o.planned_minutes)} className="px-2.5 py-1 bg-emerald-600 text-white rounded text-xs cursor-pointer">Approve</button>
                        <button onClick={() => decideOvertime(o.id, 'REJECTED', o.planned_minutes)} className="px-2.5 py-1 bg-rose-600 text-white rounded text-xs cursor-pointer">Tolak</button>
                      </div>
                    )}
                  </td>
                </tr>
              ))}
              {overtimes.length === 0 && <tr><td colSpan={6} className="px-4 py-8 text-center text-slate-500">Belum ada pengajuan lembur.</td></tr>}
            </tbody>
          </table>
        )}

        {tab === 'corrections' && (
          <table className="w-full text-sm">
            <thead className="bg-slate-50 text-xs uppercase text-slate-600">
              <tr>
                <th className="px-4 py-3 text-left">Karyawan</th>
                <th className="px-4 py-3 text-left">Tanggal</th>
                <th className="px-4 py-3 text-left">Alasan</th>
                <th className="px-4 py-3 text-center">Status</th>
                <th className="px-4 py-3 text-right">Aksi</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-100">
              {corrections.map((c) => (
                <tr key={c.id}>
                  <td className="px-4 py-3 font-medium">{c.employee_no} — {c.full_name}</td>
                  <td className="px-4 py-3 text-xs font-mono">{c.work_date}</td>
                  <td className="px-4 py-3 text-xs text-slate-600">{c.reason}</td>
                  <td className="px-4 py-3 text-center text-xs font-semibold">{c.status}</td>
                  <td className="px-4 py-3 text-right space-x-1">
                    {c.status === 'PENDING' && (
                      <>
                        <button onClick={() => decideCorrection(c.id, 'APPROVED')} className="px-2.5 py-1 bg-emerald-600 text-white rounded text-xs cursor-pointer">Approve</button>
                        <button onClick={() => decideCorrection(c.id, 'REJECTED')} className="px-2.5 py-1 bg-rose-600 text-white rounded text-xs cursor-pointer">Tolak</button>
                      </>
                    )}
                  </td>
                </tr>
              ))}
              {corrections.length === 0 && <tr><td colSpan={5} className="px-4 py-8 text-center text-slate-500">Belum ada koreksi absensi.</td></tr>}
            </tbody>
          </table>
        )}
      </div>
    </div>
  )
}
