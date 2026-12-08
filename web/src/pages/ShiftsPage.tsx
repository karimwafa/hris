import { FormEvent, useEffect, useState } from 'react'
import { Plus, CalendarPlus } from 'lucide-react'
import { api, formatRp } from '../lib/api'
import type { Employee, ScheduleItem, Shift } from '../types'

export default function ShiftsPage() {
  const [shifts, setShifts] = useState<Shift[]>([])
  const [employees, setEmployees] = useState<Employee[]>([])
  const [schedules, setSchedules] = useState<ScheduleItem[]>([])
  const [from, setFrom] = useState(() => new Date().toISOString().slice(0, 10))
  const [to, setTo] = useState(() => new Date(Date.now() + 6 * 86400000).toISOString().slice(0, 10))
  const [msg, setMsg] = useState('')

  const [newShift, setNewShift] = useState({
    code: '',
    name: '',
    start_time: '06:00',
    end_time: '14:00',
    is_overnight: false,
    break_minutes: 60,
    late_tolerance_minutes: 5,
    early_in_window_minutes: 120,
    late_out_window_minutes: 360,
    shift_allowance_amount: '0',
  })

  const [selectedEmps, setSelectedEmps] = useState<string[]>([])
  const [assignShiftId, setAssignShiftId] = useState('')
  const [assignFrom, setAssignFrom] = useState(from)
  const [assignTo, setAssignTo] = useState(to)
  const [isDayOff, setIsDayOff] = useState(false)

  const loadAll = async () => {
    const [sh, emp, sch] = await Promise.all([
      api.get<Shift[]>('/api/v1/admin/shifts'),
      api.get<Employee[]>('/api/v1/admin/employees'),
      api.get<ScheduleItem[]>(`/api/v1/admin/schedules?from=${from}&to=${to}`),
    ])
    setShifts(sh ?? [])
    setEmployees(emp ?? [])
    setSchedules(sch ?? [])
    if (sh?.length && !assignShiftId) setAssignShiftId(sh[0].id)
  }

  useEffect(() => {
    loadAll()
  }, [])

  const createShift = async (e: FormEvent) => {
    e.preventDefault()
    await api.post('/api/v1/admin/shifts', newShift)
    setNewShift({ ...newShift, code: '', name: '' })
    setMsg('Shift baru berhasil ditambahkan.')
    await loadAll()
  }

  const bulkAssign = async (e: FormEvent) => {
    e.preventDefault()
    if (selectedEmps.length === 0) return
    const items: Array<{ employee_id: string; work_date: string; shift_id: string | null; is_day_off: boolean; source: string }> = []
    const start = new Date(assignFrom)
    const end = new Date(assignTo)
    for (let d = new Date(start); d <= end; d.setDate(d.getDate() + 1)) {
      const dateStr = d.toISOString().slice(0, 10)
      for (const empId of selectedEmps) {
        items.push({
          employee_id: empId,
          work_date: dateStr,
          shift_id: isDayOff ? null : assignShiftId,
          is_day_off: isDayOff,
          source: 'MANUAL',
        })
      }
    }
    const res = await api.post<{ assigned_count: number }>('/api/v1/admin/schedules/bulk-assign', { items })
    setMsg(`${res.assigned_count} jadwal shift berhasil disimpan.`)
    await loadAll()
  }

  const toggleEmp = (id: string) => {
    setSelectedEmps((prev) => (prev.includes(id) ? prev.filter((x) => x !== id) : [...prev, id]))
  }

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-bold text-slate-900">Multi-Shift & Penjadwalan Massal</h1>
        <p className="text-sm text-slate-500">Atur definisi shift pabrik (termasuk shift malam lintas hari) dan assign jadwal karyawan.</p>
      </div>

      {msg && <div className="p-3 rounded-lg bg-emerald-50 border border-emerald-200 text-emerald-800 text-sm">{msg}</div>}

      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
        <div className="lg:col-span-2 bg-white rounded-xl border border-slate-200 overflow-hidden">
          <div className="p-4 border-b border-slate-200 font-semibold">Daftar Master Shift</div>
          <table className="w-full text-sm">
            <thead className="bg-slate-50 text-xs uppercase text-slate-600">
              <tr>
                <th className="px-4 py-2.5 text-left">Kode</th>
                <th className="px-4 py-2.5 text-left">Nama</th>
                <th className="px-4 py-2.5 text-left">Jam</th>
                <th className="px-4 py-2.5 text-center">Lintas Hari</th>
                <th className="px-4 py-2.5 text-right">Tunjangan Shift</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-100">
              {shifts.map((s) => (
                <tr key={s.id}>
                  <td className="px-4 py-2.5 font-mono font-semibold">{s.code}</td>
                  <td className="px-4 py-2.5">{s.name}</td>
                  <td className="px-4 py-2.5">{s.start_time} – {s.end_time}</td>
                  <td className="px-4 py-2.5 text-center text-xs">
                    {s.is_overnight ? <span className="px-2 py-0.5 rounded bg-indigo-100 text-indigo-800 font-semibold">Overnight</span> : '-'}
                  </td>
                  <td className="px-4 py-2.5 text-right">{formatRp(s.shift_allowance_amount)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>

        <form onSubmit={createShift} className="bg-white rounded-xl border border-slate-200 p-4 space-y-3">
          <div className="font-semibold flex items-center gap-2"><Plus className="w-4 h-4 text-emerald-600" /> Tambah Shift</div>
          <div className="grid grid-cols-2 gap-2">
            <input required placeholder="Kode (S4)" value={newShift.code} onChange={(e) => setNewShift({ ...newShift, code: e.target.value })} className="px-3 py-2 border border-slate-300 rounded-lg text-sm" />
            <input required placeholder="Nama Shift" value={newShift.name} onChange={(e) => setNewShift({ ...newShift, name: e.target.value })} className="px-3 py-2 border border-slate-300 rounded-lg text-sm" />
          </div>
          <div className="grid grid-cols-2 gap-2">
            <input type="time" value={newShift.start_time} onChange={(e) => setNewShift({ ...newShift, start_time: e.target.value })} className="px-3 py-2 border border-slate-300 rounded-lg text-sm" />
            <input type="time" value={newShift.end_time} onChange={(e) => setNewShift({ ...newShift, end_time: e.target.value })} className="px-3 py-2 border border-slate-300 rounded-lg text-sm" />
          </div>
          <div className="grid grid-cols-2 gap-2">
            <input type="number" placeholder="Toleransi Telat (mnt)" value={newShift.late_tolerance_minutes} onChange={(e) => setNewShift({ ...newShift, late_tolerance_minutes: Number(e.target.value) })} className="px-3 py-2 border border-slate-300 rounded-lg text-sm" />
            <input type="number" placeholder="Tunjangan Shift" value={newShift.shift_allowance_amount} onChange={(e) => setNewShift({ ...newShift, shift_allowance_amount: e.target.value })} className="px-3 py-2 border border-slate-300 rounded-lg text-sm" />
          </div>
          <label className="flex items-center gap-2 text-sm text-slate-700">
            <input type="checkbox" checked={newShift.is_overnight} onChange={(e) => setNewShift({ ...newShift, is_overnight: e.target.checked })} />
            Shift Lintas Tengah Malam (Overnight)
          </label>
          <button type="submit" className="w-full py-2 bg-emerald-600 hover:bg-emerald-700 text-white rounded-lg text-sm font-semibold cursor-pointer">
            Simpan Shift
          </button>
        </form>
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
        <form onSubmit={bulkAssign} className="bg-white rounded-xl border border-slate-200 p-4 space-y-3">
          <div className="font-semibold flex items-center gap-2"><CalendarPlus className="w-4 h-4 text-emerald-600" /> Assign Jadwal Massal</div>
          <div className="grid grid-cols-2 gap-2">
            <input type="date" value={assignFrom} onChange={(e) => setAssignFrom(e.target.value)} className="px-3 py-2 border border-slate-300 rounded-lg text-sm" />
            <input type="date" value={assignTo} onChange={(e) => setAssignTo(e.target.value)} className="px-3 py-2 border border-slate-300 rounded-lg text-sm" />
          </div>
          <label className="flex items-center gap-2 text-sm">
            <input type="checkbox" checked={isDayOff} onChange={(e) => setIsDayOff(e.target.checked)} />
            Set sebagai Hari Libur (Day Off)
          </label>
          {!isDayOff && (
            <select value={assignShiftId} onChange={(e) => setAssignShiftId(e.target.value)} className="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm">
              {shifts.map((s) => (
                <option key={s.id} value={s.id}>{s.code} — {s.name} ({s.start_time}-{s.end_time})</option>
              ))}
            </select>
          )}
          <div className="border border-slate-200 rounded-lg max-h-44 overflow-y-auto p-2 space-y-1">
            {employees.map((emp) => (
              <label key={emp.id} className="flex items-center gap-2 text-xs py-1 cursor-pointer">
                <input type="checkbox" checked={selectedEmps.includes(emp.id)} onChange={() => toggleEmp(emp.id)} />
                <span>{emp.employee_no} — {emp.full_name}</span>
              </label>
            ))}
            {employees.length === 0 && <div className="text-xs text-slate-400">Belum ada karyawan.</div>}
          </div>
          <button type="submit" className="w-full py-2 bg-slate-900 hover:bg-slate-800 text-white rounded-lg text-sm font-semibold cursor-pointer">
            Terapkan Jadwal ({selectedEmps.length} Karyawan)
          </button>
        </form>

        <div className="lg:col-span-2 bg-white rounded-xl border border-slate-200 overflow-hidden">
          <div className="p-4 border-b border-slate-200 flex flex-wrap items-center justify-between gap-2">
            <span className="font-semibold">Jadwal Terpasang</span>
            <div className="flex items-center gap-2">
              <input type="date" value={from} onChange={(e) => setFrom(e.target.value)} className="px-2 py-1 border border-slate-300 rounded text-xs" />
              <input type="date" value={to} onChange={(e) => setTo(e.target.value)} className="px-2 py-1 border border-slate-300 rounded text-xs" />
              <button onClick={loadAll} className="px-3 py-1 bg-slate-900 text-white rounded text-xs cursor-pointer">Filter</button>
            </div>
          </div>
          <div className="max-h-96 overflow-y-auto">
            <table className="w-full text-sm">
              <thead className="bg-slate-50 text-xs uppercase text-slate-600">
                <tr>
                  <th className="px-4 py-2 text-left">Tanggal</th>
                  <th className="px-4 py-2 text-left">Karyawan</th>
                  <th className="px-4 py-2 text-left">Shift</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-100">
                {schedules.map((sc) => (
                  <tr key={sc.id}>
                    <td className="px-4 py-2 font-mono text-xs">{sc.work_date}</td>
                    <td className="px-4 py-2">{sc.employee_no} — {sc.full_name}</td>
                    <td className="px-4 py-2">
                      {sc.is_day_off ? (
                        <span className="text-xs px-2 py-0.5 rounded bg-slate-100 text-slate-600">LIBUR</span>
                      ) : (
                        <span className="text-xs px-2 py-0.5 rounded bg-emerald-100 text-emerald-800 font-semibold">{sc.shift_code}</span>
                      )}
                    </td>
                  </tr>
                ))}
                {schedules.length === 0 && (
                  <tr><td colSpan={3} className="px-4 py-8 text-center text-slate-500">Belum ada jadwal pada rentang tanggal ini.</td></tr>
                )}
              </tbody>
            </table>
          </div>
        </div>
      </div>
    </div>
  )
}
