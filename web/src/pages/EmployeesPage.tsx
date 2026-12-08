import { FormEvent, useEffect, useState } from 'react'
import { Smartphone, UserPlus, MapPin, DollarSign } from 'lucide-react'
import { api } from '../lib/api'
import type { Department, Employee, FactoryLocation, PayGroup, Position, SalaryComponent } from '../types'

export default function EmployeesPage() {
  const [employees, setEmployees] = useState<Employee[]>([])
  const [departments, setDepartments] = useState<Department[]>([])
  const [positions, setPositions] = useState<Position[]>([])
  const [payGroups, setPayGroups] = useState<PayGroup[]>([])
  const [components, setComponents] = useState<SalaryComponent[]>([])
  const [location, setLocation] = useState<FactoryLocation | null>(null)
  const [msg, setMsg] = useState('')
  const [err, setErr] = useState('')

  const [showAdd, setShowAdd] = useState(false)
  const [form, setForm] = useState({
    username: '',
    password: '',
    employee_no: '',
    full_name: '',
    ptkp_status: 'TK/0',
    department_id: '',
    position_id: '',
    pay_group_id: '',
    employment_type: 'PKWTT',
    hire_date: new Date().toISOString().slice(0, 10),
    bpjs_kes_active: true,
    bpjs_tk_active: true,
    bank_name: 'BCA',
    bank_account_number: '',
    bank_account_holder: '',
  })

  const [salaryTarget, setSalaryTarget] = useState<Employee | null>(null)
  const [baseSalary, setBaseSalary] = useState('5000000')
  const [pph21Override, setPph21Override] = useState('')
  const [itemAmounts, setItemAmounts] = useState<Record<string, string>>({})

  const loadAll = async () => {
    const [emps, depts, poss, pgs, comps, loc] = await Promise.all([
      api.get<Employee[]>('/api/v1/admin/employees'),
      api.get<Department[]>('/api/v1/admin/departments'),
      api.get<Position[]>('/api/v1/admin/positions'),
      api.get<PayGroup[]>('/api/v1/admin/pay-groups'),
      api.get<SalaryComponent[]>('/api/v1/admin/salary-components'),
      api.get<FactoryLocation>('/api/v1/admin/factory-location'),
    ])
    setEmployees(emps ?? [])
    setDepartments(depts ?? [])
    setPositions(poss ?? [])
    setPayGroups(pgs ?? [])
    setComponents((comps ?? []).filter((c) => c.calc_type === 'FIXED' || c.calc_type === 'DAILY_ATTENDANCE'))
    setLocation(loc)
    setForm((prev) => ({
      ...prev,
      department_id: prev.department_id || depts?.[0]?.id || '',
      position_id: prev.position_id || poss?.[0]?.id || '',
      pay_group_id: prev.pay_group_id || pgs?.[0]?.id || '',
    }))
  }

  useEffect(() => {
    loadAll()
  }, [])

  const saveLocation = async (e: FormEvent) => {
    e.preventDefault()
    if (!location) return
    await api.put('/api/v1/admin/factory-location', location)
    setMsg('Koordinat dan radius GPS pabrik diperbarui.')
  }

  const createEmployee = async (e: FormEvent) => {
    e.preventDefault()
    setErr('')
    try {
      await api.post('/api/v1/admin/employees', {
        ...form,
        role: 'EMPLOYEE',
        department_id: form.department_id || null,
        position_id: form.position_id || null,
      })
      setShowAdd(false)
      setMsg('Karyawan berhasil ditambahkan.')
      await loadAll()
    } catch (ex) {
      setErr(ex instanceof Error ? ex.message : 'Gagal menambah karyawan')
    }
  }

  const resetDevice = async (id: string) => {
    await api.post(`/api/v1/admin/employees/${id}/reset-device`)
    setMsg('Device binding HP karyawan berhasil direset.')
    await loadAll()
  }

  const saveSalary = async (e: FormEvent) => {
    e.preventDefault()
    if (!salaryTarget) return
    const items = Object.entries(itemAmounts)
      .filter(([, v]) => Number(v) > 0)
      .map(([component_id, amount]) => ({ component_id, amount }))
    await api.put(`/api/v1/admin/employees/${salaryTarget.id}/salary-structure`, {
      effective_from: new Date().toISOString().slice(0, 10),
      base_salary: baseSalary,
      salary_basis: 'MONTHLY',
      pph21_override: pph21Override || null,
      items,
    })
    setMsg(`Struktur gaji ${salaryTarget.full_name} berhasil disimpan.`)
    setSalaryTarget(null)
  }

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-2xl font-bold text-slate-900">Karyawan & Lokasi Pabrik</h1>
          <p className="text-sm text-slate-500">Kelola data karyawan, reset device binding Android, struktur gaji, dan koordinat geofence.</p>
        </div>
        <button
          onClick={() => setShowAdd(!showAdd)}
          className="flex items-center gap-2 px-4 py-2 bg-emerald-600 hover:bg-emerald-700 text-white rounded-lg text-sm font-semibold cursor-pointer"
        >
          <UserPlus className="w-4 h-4" /> Tambah Karyawan
        </button>
      </div>

      {msg && <div className="p-3 rounded-lg bg-emerald-50 border border-emerald-200 text-emerald-800 text-sm">{msg}</div>}
      {err && <div className="p-3 rounded-lg bg-rose-50 border border-rose-200 text-rose-700 text-sm">{err}</div>}

      {location && (
        <form onSubmit={saveLocation} className="bg-white rounded-xl border border-slate-200 p-4 space-y-3">
          <div className="font-semibold flex items-center gap-2"><MapPin className="w-4 h-4 text-emerald-600" /> Pengaturan GPS Lock Pabrik ({location.code})</div>
          <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-5 gap-3">
            <input value={location.name} onChange={(e) => setLocation({ ...location, name: e.target.value })} placeholder="Nama Pabrik" className="px-3 py-2 border border-slate-300 rounded-lg text-sm" />
            <input type="number" step="0.0000001" value={location.latitude} onChange={(e) => setLocation({ ...location, latitude: Number(e.target.value) })} placeholder="Latitude" className="px-3 py-2 border border-slate-300 rounded-lg text-sm" />
            <input type="number" step="0.0000001" value={location.longitude} onChange={(e) => setLocation({ ...location, longitude: Number(e.target.value) })} placeholder="Longitude" className="px-3 py-2 border border-slate-300 rounded-lg text-sm" />
            <input type="number" value={location.allowed_radius_meters} onChange={(e) => setLocation({ ...location, allowed_radius_meters: Number(e.target.value) })} placeholder="Radius (m)" className="px-3 py-2 border border-slate-300 rounded-lg text-sm" />
            <button type="submit" className="px-4 py-2 bg-slate-900 text-white rounded-lg text-sm font-semibold cursor-pointer">Simpan GPS</button>
          </div>
        </form>
      )}

      {showAdd && (
        <form onSubmit={createEmployee} className="bg-white rounded-xl border border-slate-200 p-5 space-y-4">
          <div className="font-semibold text-slate-900">Form Karyawan Baru</div>
          <div className="grid grid-cols-1 md:grid-cols-3 gap-3">
            <input required placeholder="NIK Karyawan (EMP001)" value={form.employee_no} onChange={(e) => setForm({ ...form, employee_no: e.target.value })} className="px-3 py-2 border border-slate-300 rounded-lg text-sm" />
            <input required placeholder="Nama Lengkap" value={form.full_name} onChange={(e) => setForm({ ...form, full_name: e.target.value })} className="px-3 py-2 border border-slate-300 rounded-lg text-sm" />
            <input required placeholder="Username Login Android" value={form.username} onChange={(e) => setForm({ ...form, username: e.target.value })} className="px-3 py-2 border border-slate-300 rounded-lg text-sm" />
            <input type="password" placeholder="Password Awal (default=NIK)" value={form.password} onChange={(e) => setForm({ ...form, password: e.target.value })} className="px-3 py-2 border border-slate-300 rounded-lg text-sm" />
            <select value={form.department_id} onChange={(e) => setForm({ ...form, department_id: e.target.value })} className="px-3 py-2 border border-slate-300 rounded-lg text-sm">
              {departments.map((d) => <option key={d.id} value={d.id}>{d.name}</option>)}
            </select>
            <select value={form.position_id} onChange={(e) => setForm({ ...form, position_id: e.target.value })} className="px-3 py-2 border border-slate-300 rounded-lg text-sm">
              {positions.map((p) => <option key={p.id} value={p.id}>{p.name}</option>)}
            </select>
            <select value={form.pay_group_id} onChange={(e) => setForm({ ...form, pay_group_id: e.target.value })} className="px-3 py-2 border border-slate-300 rounded-lg text-sm">
              {payGroups.map((pg) => <option key={pg.id} value={pg.id}>{pg.name}</option>)}
            </select>
            <select value={form.ptkp_status} onChange={(e) => setForm({ ...form, ptkp_status: e.target.value })} className="px-3 py-2 border border-slate-300 rounded-lg text-sm">
              {['TK/0','TK/1','TK/2','TK/3','K/0','K/1','K/2','K/3'].map((p) => <option key={p} value={p}>PTKP {p}</option>)}
            </select>
            <input type="date" value={form.hire_date} onChange={(e) => setForm({ ...form, hire_date: e.target.value })} className="px-3 py-2 border border-slate-300 rounded-lg text-sm" />
            <input placeholder="Bank (BCA/BRI/Mandiri)" value={form.bank_name} onChange={(e) => setForm({ ...form, bank_name: e.target.value })} className="px-3 py-2 border border-slate-300 rounded-lg text-sm" />
            <input placeholder="No Rekening" value={form.bank_account_number} onChange={(e) => setForm({ ...form, bank_account_number: e.target.value })} className="px-3 py-2 border border-slate-300 rounded-lg text-sm" />
            <input placeholder="Nama Pemilik Rekening" value={form.bank_account_holder} onChange={(e) => setForm({ ...form, bank_account_holder: e.target.value })} className="px-3 py-2 border border-slate-300 rounded-lg text-sm" />
          </div>
          <div className="flex gap-2">
            <button type="submit" className="px-4 py-2 bg-emerald-600 text-white rounded-lg text-sm font-semibold cursor-pointer">Simpan</button>
            <button type="button" onClick={() => setShowAdd(false)} className="px-4 py-2 bg-slate-200 text-slate-700 rounded-lg text-sm cursor-pointer">Batal</button>
          </div>
        </form>
      )}

      {salaryTarget && (
        <form onSubmit={saveSalary} className="bg-white rounded-xl border border-emerald-300 p-5 space-y-4">
          <div className="font-semibold text-slate-900">Atur Struktur Gaji: {salaryTarget.full_name} ({salaryTarget.employee_no})</div>
          <div className="grid grid-cols-1 md:grid-cols-2 gap-3">
            <div>
              <label className="text-xs text-slate-500">Gaji Pokok (Rp)</label>
              <input type="number" required value={baseSalary} onChange={(e) => setBaseSalary(e.target.value)} className="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm" />
            </div>
            <div>
              <label className="text-xs text-slate-500">Override Skema PPh 21</label>
              <select value={pph21Override} onChange={(e) => setPph21Override(e.target.value)} className="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm">
                <option value="">Ikut Policy Pabrik</option>
                <option value="EMPLOYEE_BORNE">Potong Karyawan (TER Net)</option>
                <option value="GROSS_UP">Ditanggung Perusahaan (Gross-Up)</option>
              </select>
            </div>
          </div>
          <div className="grid grid-cols-1 md:grid-cols-2 gap-3">
            {components.filter((c) => c.code !== 'BASIC_SALARY').map((c) => (
              <div key={c.id}>
                <label className="text-xs text-slate-500">{c.name} ({c.calc_type})</label>
                <input
                  type="number"
                  placeholder="0"
                  value={itemAmounts[c.id] || ''}
                  onChange={(e) => setItemAmounts({ ...itemAmounts, [c.id]: e.target.value })}
                  className="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm"
                />
              </div>
            ))}
          </div>
          <div className="flex gap-2">
            <button type="submit" className="px-4 py-2 bg-emerald-600 text-white rounded-lg text-sm font-semibold cursor-pointer">Simpan Gaji</button>
            <button type="button" onClick={() => setSalaryTarget(null)} className="px-4 py-2 bg-slate-200 text-slate-700 rounded-lg text-sm cursor-pointer">Tutup</button>
          </div>
        </form>
      )}

      <div className="bg-white rounded-xl border border-slate-200 overflow-x-auto">
        <table className="w-full text-sm">
          <thead className="bg-slate-50 text-xs uppercase text-slate-600">
            <tr>
              <th className="px-4 py-3 text-left">NIK / Nama</th>
              <th className="px-4 py-3 text-left">Bagian / Jabatan</th>
              <th className="px-4 py-3 text-left">PTKP</th>
              <th className="px-4 py-3 text-left">Device Android</th>
              <th className="px-4 py-3 text-right">Aksi</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-slate-100">
            {employees.map((emp) => (
              <tr key={emp.id}>
                <td className="px-4 py-3">
                  <div className="font-semibold">{emp.full_name}</div>
                  <div className="text-xs text-slate-500">{emp.employee_no} • @{emp.username}</div>
                </td>
                <td className="px-4 py-3 text-xs">{emp.department_name || '-'} / {emp.position_name || '-'}</td>
                <td className="px-4 py-3 text-xs font-mono">{emp.ptkp_status}</td>
                <td className="px-4 py-3 text-xs font-mono">{emp.bound_device_id || <span className="text-slate-400">Belum terikat</span>}</td>
                <td className="px-4 py-3 text-right space-x-2">
                  <button
                    onClick={() => { setSalaryTarget(emp); setItemAmounts({}) }}
                    className="inline-flex items-center gap-1 px-2.5 py-1 bg-emerald-50 text-emerald-700 rounded text-xs font-semibold cursor-pointer"
                  >
                    <DollarSign className="w-3.5 h-3.5" /> Gaji
                  </button>
                  {emp.bound_device_id && (
                    <button
                      onClick={() => resetDevice(emp.id)}
                      className="inline-flex items-center gap-1 px-2.5 py-1 bg-amber-50 text-amber-700 rounded text-xs font-semibold cursor-pointer"
                    >
                      <Smartphone className="w-3.5 h-3.5" /> Reset HP
                    </button>
                  )}
                </td>
              </tr>
            ))}
            {employees.length === 0 && (
              <tr><td colSpan={5} className="px-4 py-8 text-center text-slate-500">Belum ada karyawan terdaftar.</td></tr>
            )}
          </tbody>
        </table>
      </div>
    </div>
  )
}
