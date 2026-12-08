import { FormEvent, useEffect, useState } from 'react'
import { Save, Plus } from 'lucide-react'
import { api } from '../lib/api'
import type { PayGroup, PayrollPolicy } from '../types'

export default function PoliciesPage() {
  const [policies, setPolicies] = useState<PayrollPolicy[]>([])
  const [payGroups, setPayGroups] = useState<PayGroup[]>([])
  const [selected, setSelected] = useState<PayrollPolicy | null>(null)
  const [msg, setMsg] = useState('')

  const [newGroup, setNewGroup] = useState({
    code: '',
    name: '',
    pay_frequency: 'MONTHLY' as PayGroup['pay_frequency'],
    cutoff_start_day: 21,
    cutoff_end_day: 20,
    weekly_cutoff_day: 5,
    payment_day_offset: 5,
    default_policy_id: '',
  })

  const [tiers, setTiers] = useState([
    { DayType: 'WORKDAY', FromHour: '0', ToHour: '1', Multiplier: '1.5' },
    { DayType: 'WORKDAY', FromHour: '1', ToHour: '', Multiplier: '2.0' },
    { DayType: 'HOLIDAY', FromHour: '0', ToHour: '8', Multiplier: '2.0' },
    { DayType: 'HOLIDAY', FromHour: '8', ToHour: '9', Multiplier: '3.0' },
    { DayType: 'HOLIDAY', FromHour: '9', ToHour: '', Multiplier: '4.0' },
  ])

  const [lateRules, setLateRules] = useState([
    { RuleTarget: 'LATE', CalcMode: 'PER_MINUTE_FIXED', MinMinutes: 1, MaxMinutes: 60, BlockMinutes: 1, PenaltyAmount: '1000', ForfeitComponentCode: '', IsActive: true },
  ])

  const loadAll = async () => {
    const [pols, pgs] = await Promise.all([
      api.get<PayrollPolicy[]>('/api/v1/admin/payroll-policies'),
      api.get<PayGroup[]>('/api/v1/admin/pay-groups'),
    ])
    setPolicies(pols ?? [])
    setPayGroups(pgs ?? [])
    if (pols?.length) {
      setSelected((prev) => prev ?? pols[0])
      setNewGroup((g) => ({ ...g, default_policy_id: g.default_policy_id || pols[0].id }))
    }
  }

  useEffect(() => {
    loadAll()
  }, [])

  const savePolicy = async (e: FormEvent) => {
    e.preventDefault()
    if (!selected) return
    await api.put(`/api/v1/admin/payroll-policies/${selected.id}`, selected)
    setMsg('Kebijakan payroll berhasil disimpan.')
    await loadAll()
  }

  const saveTiers = async () => {
    if (!selected) return
    await api.put(`/api/v1/admin/payroll-policies/${selected.id}/overtime-tiers`, {
      tiers: tiers.map((t) => ({
        DayType: t.DayType,
        FromHour: t.FromHour,
        ToHour: t.ToHour ? t.ToHour : null,
        Multiplier: t.Multiplier,
      })),
    })
    setMsg('Tier pengali lembur diperbarui.')
  }

  const saveLateRules = async () => {
    if (!selected) return
    await api.put(`/api/v1/admin/payroll-policies/${selected.id}/late-rules`, {
      rules: lateRules.map((r) => ({
        ...r,
        MaxMinutes: r.MaxMinutes || null,
      })),
    })
    setMsg('Aturan denda telat diperbarui.')
  }

  const createGroup = async (e: FormEvent) => {
    e.preventDefault()
    await api.post('/api/v1/admin/pay-groups', newGroup)
    setNewGroup({ ...newGroup, code: '', name: '' })
    setMsg('Pay Group baru ditambahkan.')
    await loadAll()
  }

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-bold text-slate-900">Menu Konfigurasi Fleksibel Payroll</h1>
        <p className="text-sm text-slate-500">Atur siklus cut-off (Pay Group), rumus lembur, aturan telat, BPJS, serta pilihan PPh 21 langsung dari aplikasi.</p>
      </div>

      {msg && <div className="p-3 rounded-lg bg-emerald-50 border border-emerald-200 text-emerald-800 text-sm">{msg}</div>}

      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
        <div className="lg:col-span-2 bg-white rounded-xl border border-slate-200 overflow-hidden">
          <div className="p-4 border-b border-slate-200 font-semibold">Pay Group (Siklus Gajian & Cut-Off)</div>
          <table className="w-full text-sm">
            <thead className="bg-slate-50 text-xs uppercase text-slate-600">
              <tr>
                <th className="px-4 py-2.5 text-left">Kode</th>
                <th className="px-4 py-2.5 text-left">Nama</th>
                <th className="px-4 py-2.5 text-left">Frekuensi</th>
                <th className="px-4 py-2.5 text-left">Cut-Off</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-100">
              {payGroups.map((pg) => (
                <tr key={pg.id}>
                  <td className="px-4 py-2.5 font-mono font-semibold">{pg.code}</td>
                  <td className="px-4 py-2.5">{pg.name}</td>
                  <td className="px-4 py-2.5"><span className="px-2 py-0.5 rounded bg-slate-100 text-xs font-semibold">{pg.pay_frequency}</span></td>
                  <td className="px-4 py-2.5 text-xs">
                    {pg.pay_frequency === 'MONTHLY'
                      ? `Tgl ${pg.cutoff_start_day} s/d ${pg.cutoff_end_day} (+${pg.payment_day_offset} hr bayar)`
                      : `Hari ke-${pg.weekly_cutoff_day} (+${pg.payment_day_offset} hr bayar)`}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>

        <form onSubmit={createGroup} className="bg-white rounded-xl border border-slate-200 p-4 space-y-3">
          <div className="font-semibold flex items-center gap-2"><Plus className="w-4 h-4 text-emerald-600" /> Tambah Pay Group</div>
          <input required placeholder="Kode (HARIAN_PACKING)" value={newGroup.code} onChange={(e) => setNewGroup({ ...newGroup, code: e.target.value })} className="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm" />
          <input required placeholder="Nama Grup" value={newGroup.name} onChange={(e) => setNewGroup({ ...newGroup, name: e.target.value })} className="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm" />
          <select value={newGroup.pay_frequency} onChange={(e) => setNewGroup({ ...newGroup, pay_frequency: e.target.value as PayGroup['pay_frequency'] })} className="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm">
            <option value="MONTHLY">MONTHLY (Bulanan)</option>
            <option value="BIWEEKLY">BIWEEKLY (2 Mingguan)</option>
            <option value="WEEKLY">WEEKLY (Mingguan)</option>
            <option value="DAILY">DAILY (Harian)</option>
          </select>
          <div className="grid grid-cols-2 gap-2">
            <input type="number" placeholder="Cut-off Mulai" value={newGroup.cutoff_start_day} onChange={(e) => setNewGroup({ ...newGroup, cutoff_start_day: Number(e.target.value) })} className="px-3 py-2 border border-slate-300 rounded-lg text-sm" />
            <input type="number" placeholder="Cut-off Selesai" value={newGroup.cutoff_end_day} onChange={(e) => setNewGroup({ ...newGroup, cutoff_end_day: Number(e.target.value) })} className="px-3 py-2 border border-slate-300 rounded-lg text-sm" />
          </div>
          <button type="submit" className="w-full py-2 bg-emerald-600 text-white rounded-lg text-sm font-semibold cursor-pointer">Simpan Pay Group</button>
        </form>
      </div>

      {selected && (
        <form onSubmit={savePolicy} className="bg-white rounded-xl border border-slate-200 p-5 space-y-4">
          <div className="flex flex-wrap items-center justify-between gap-3">
            <div className="font-semibold text-lg">Kebijakan Aktif: {selected.name}</div>
            <select value={selected.id} onChange={(e) => setSelected(policies.find((p) => p.id === e.target.value) || null)} className="px-3 py-1.5 border border-slate-300 rounded-lg text-sm">
              {policies.map((p) => <option key={p.id} value={p.id}>{p.code} — {p.name}</option>)}
            </select>
          </div>

          <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
            <div>
              <label className="block text-xs font-medium text-slate-600 mb-1">Metode Hitung Lembur</label>
              <select value={selected.overtime_calc_method} onChange={(e) => setSelected({ ...selected, overtime_calc_method: e.target.value as PayrollPolicy['overtime_calc_method'] })} className="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm">
                <option value="KEPMENAKER_173">KEPMENAKER_173 (Upah / 173)</option>
                <option value="CUSTOM_DIVISOR">CUSTOM_DIVISOR (Upah / N)</option>
                <option value="FIXED_HOURLY">FIXED_HOURLY (Tarif Flat / Jam)</option>
              </select>
            </div>
            <div>
              <label className="block text-xs font-medium text-slate-600 mb-1">Pembulatan Menit Lembur</label>
              <select value={selected.overtime_rounding_mode} onChange={(e) => setSelected({ ...selected, overtime_rounding_mode: e.target.value as PayrollPolicy['overtime_rounding_mode'] })} className="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm">
                <option value="EXACT_MINUTE">Menit Persis</option>
                <option value="FLOOR_15_MIN">Bulatkan Bawah 15 Menit</option>
                <option value="FLOOR_30_MIN">Bulatkan Bawah 30 Menit</option>
                <option value="ROUND_30_MIN">Pembulatan Terdekat 30 Menit</option>
              </select>
            </div>
            <div>
              <label className="block text-xs font-medium text-slate-600 mb-1">Skema PPh 21 (2 Pilihan)</label>
              <select value={selected.pph21_scheme} onChange={(e) => setSelected({ ...selected, pph21_scheme: e.target.value as PayrollPolicy['pph21_scheme'] })} className="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm">
                <option value="EMPLOYEE_BORNE">Potong Karyawan (TER Net)</option>
                <option value="GROSS_UP">Ditanggung Perusahaan (Gross-Up)</option>
              </select>
            </div>
            <div>
              <label className="block text-xs font-medium text-slate-600 mb-1">Divisor Custom / Tarif Flat Lembur</label>
              <input
                type="number"
                value={selected.overtime_calc_method === 'FIXED_HOURLY' ? selected.fixed_overtime_hourly_rate : selected.overtime_custom_divisor}
                onChange={(e) => setSelected(
                  selected.overtime_calc_method === 'FIXED_HOURLY'
                    ? { ...selected, fixed_overtime_hourly_rate: e.target.value }
                    : { ...selected, overtime_custom_divisor: e.target.value }
                )}
                className="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm"
              />
            </div>
            <div>
              <label className="block text-xs font-medium text-slate-600 mb-1">Metode Potongan Alfa</label>
              <select value={selected.absent_deduction_method} onChange={(e) => setSelected({ ...selected, absent_deduction_method: e.target.value as PayrollPolicy['absent_deduction_method'] })} className="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm">
                <option value="DIVISOR_FIXED">Gaji / Pembagi Tetap (mis. 21/25)</option>
                <option value="FIXED_AMOUNT">Nominal Flat per Hari</option>
                <option value="NONE">Tidak Dipotong</option>
              </select>
            </div>
            <div>
              <label className="block text-xs font-medium text-slate-600 mb-1">Pembagi Hari Alfa</label>
              <input type="number" value={selected.absent_deduction_divisor} onChange={(e) => setSelected({ ...selected, absent_deduction_divisor: Number(e.target.value) })} className="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm" />
            </div>
          </div>

          <div className="flex flex-wrap gap-6 text-sm">
            <label className="flex items-center gap-2"><input type="checkbox" checked={selected.bpjs_kes_enabled} onChange={(e) => setSelected({ ...selected, bpjs_kes_enabled: e.target.checked })} /> Aktifkan BPJS Kesehatan</label>
            <label className="flex items-center gap-2"><input type="checkbox" checked={selected.bpjs_tk_enabled} onChange={(e) => setSelected({ ...selected, bpjs_tk_enabled: e.target.checked })} /> Aktifkan BPJS Ketenagakerjaan</label>
            <label className="flex items-center gap-2"><input type="checkbox" checked={selected.pph21_enabled} onChange={(e) => setSelected({ ...selected, pph21_enabled: e.target.checked })} /> Aktifkan PPh 21</label>
          </div>

          <button type="submit" className="inline-flex items-center gap-2 px-4 py-2 bg-emerald-600 hover:bg-emerald-700 text-white rounded-lg text-sm font-semibold cursor-pointer">
            <Save className="w-4 h-4" /> Simpan Kebijakan Payroll
          </button>
        </form>
      )}

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <div className="bg-white rounded-xl border border-slate-200 p-4 space-y-3">
          <div className="flex items-center justify-between">
            <div className="font-semibold">Tier Pengali Lembur</div>
            <button onClick={() => setTiers([...tiers, { DayType: 'WORKDAY', FromHour: '0', ToHour: '', Multiplier: '1.5' }])} className="text-xs text-emerald-600 font-semibold cursor-pointer">+ Baris</button>
          </div>
          {tiers.map((t, i) => (
            <div key={i} className="grid grid-cols-4 gap-2 text-xs">
              <select value={t.DayType} onChange={(e) => setTiers(tiers.map((x, idx) => idx === i ? { ...x, DayType: e.target.value } : x))} className="px-2 py-1.5 border border-slate-300 rounded">
                <option value="WORKDAY">WORKDAY</option>
                <option value="OFFDAY">OFFDAY</option>
                <option value="HOLIDAY">HOLIDAY</option>
              </select>
              <input placeholder="Dari Jam" value={t.FromHour} onChange={(e) => setTiers(tiers.map((x, idx) => idx === i ? { ...x, FromHour: e.target.value } : x))} className="px-2 py-1.5 border border-slate-300 rounded" />
              <input placeholder="Sampai (kosong=∞)" value={t.ToHour} onChange={(e) => setTiers(tiers.map((x, idx) => idx === i ? { ...x, ToHour: e.target.value } : x))} className="px-2 py-1.5 border border-slate-300 rounded" />
              <input placeholder="Pengali" value={t.Multiplier} onChange={(e) => setTiers(tiers.map((x, idx) => idx === i ? { ...x, Multiplier: e.target.value } : x))} className="px-2 py-1.5 border border-slate-300 rounded" />
            </div>
          ))}
          <button onClick={saveTiers} className="px-4 py-2 bg-slate-900 text-white rounded-lg text-xs font-semibold cursor-pointer">Simpan Tier Lembur</button>
        </div>

        <div className="bg-white rounded-xl border border-slate-200 p-4 space-y-3">
          <div className="flex items-center justify-between">
            <div className="font-semibold">Aturan Denda Telat / Hangus Tunjangan</div>
            <button onClick={() => setLateRules([...lateRules, { RuleTarget: 'LATE', CalcMode: 'FORFEIT_ALLOWANCE', MinMinutes: 30, MaxMinutes: 999, BlockMinutes: 1, PenaltyAmount: '0', ForfeitComponentCode: 'MEAL_ALLOWANCE', IsActive: true }])} className="text-xs text-emerald-600 font-semibold cursor-pointer">+ Aturan</button>
          </div>
          {lateRules.map((r, i) => (
            <div key={i} className="grid grid-cols-5 gap-2 text-xs">
              <select value={r.CalcMode} onChange={(e) => setLateRules(lateRules.map((x, idx) => idx === i ? { ...x, CalcMode: e.target.value } : x))} className="col-span-2 px-2 py-1.5 border border-slate-300 rounded">
                <option value="PER_MINUTE_FIXED">Per Menit (Rp)</option>
                <option value="PER_BLOCK_FIXED">Per Blok Menit</option>
                <option value="TIER_FLAT">Flat Tier (Rp)</option>
                <option value="SALARY_DIVISOR_MINUTE">Proposional Gaji</option>
                <option value="FORFEIT_ALLOWANCE">Hangus Tunjangan</option>
              </select>
              <input type="number" placeholder="Min Mnt" value={r.MinMinutes} onChange={(e) => setLateRules(lateRules.map((x, idx) => idx === i ? { ...x, MinMinutes: Number(e.target.value) } : x))} className="px-2 py-1.5 border border-slate-300 rounded" />
              <input type="number" placeholder="Max Mnt" value={r.MaxMinutes} onChange={(e) => setLateRules(lateRules.map((x, idx) => idx === i ? { ...x, MaxMinutes: Number(e.target.value) } : x))} className="px-2 py-1.5 border border-slate-300 rounded" />
              <input placeholder={r.CalcMode === 'FORFEIT_ALLOWANCE' ? 'MEAL_ALLOWANCE' : 'Nominal'} value={r.CalcMode === 'FORFEIT_ALLOWANCE' ? r.ForfeitComponentCode : r.PenaltyAmount} onChange={(e) => setLateRules(lateRules.map((x, idx) => idx === i ? (r.CalcMode === 'FORFEIT_ALLOWANCE' ? { ...x, ForfeitComponentCode: e.target.value } : { ...x, PenaltyAmount: e.target.value }) : x))} className="px-2 py-1.5 border border-slate-300 rounded" />
            </div>
          ))}
          <button onClick={saveLateRules} className="px-4 py-2 bg-slate-900 text-white rounded-lg text-xs font-semibold cursor-pointer">Simpan Aturan Telat</button>
        </div>
      </div>
    </div>
  )
}
