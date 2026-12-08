import { FormEvent, useEffect, useState } from 'react'
import { Calculator, Lock, CheckCircle2, FileSpreadsheet, FileDown, Plus } from 'lucide-react'
import { api, formatRp } from '../lib/api'
import type { Employee, LoanItem, PayGroup, PayrollPeriod, PayrollPolicy, Payslip } from '../types'

export default function PayrollPage() {
  const [tab, setTab] = useState<'periods' | 'loans'>('periods')
  const [periods, setPeriods] = useState<PayrollPeriod[]>([])
  const [payGroups, setPayGroups] = useState<PayGroup[]>([])
  const [policies, setPolicies] = useState<PayrollPolicy[]>([])
  const [employees, setEmployees] = useState<Employee[]>([])
  const [loans, setLoans] = useState<LoanItem[]>([])
  const [selectedPeriod, setSelectedPeriod] = useState<PayrollPeriod | null>(null)
  const [payslips, setPayslips] = useState<Payslip[]>([])
  const [msg, setMsg] = useState('')

  const today = new Date().toISOString().slice(0, 10)
  const [newPeriod, setNewPeriod] = useState({
    pay_group_id: '',
    policy_id: '',
    period_code: new Date().toISOString().slice(0, 7) + '-MONTHLY',
    name: 'Payroll Bulan Berjalan',
    period_start_date: today,
    period_end_date: today,
    attendance_start_date: today,
    attendance_end_date: today,
    payment_date: today,
  })

  const [newLoan, setNewLoan] = useState({
    employee_id: '',
    loan_date: today,
    principal_amount: '1000000',
    total_installments: 4,
    notes: '',
  })

  const loadAll = async () => {
    const [prs, pgs, pols, emps, lns] = await Promise.all([
      api.get<PayrollPeriod[]>('/api/v1/admin/payroll/periods'),
      api.get<PayGroup[]>('/api/v1/admin/pay-groups'),
      api.get<PayrollPolicy[]>('/api/v1/admin/payroll-policies'),
      api.get<Employee[]>('/api/v1/admin/employees'),
      api.get<LoanItem[]>('/api/v1/admin/loans'),
    ])
    setPeriods(prs ?? [])
    setPayGroups(pgs ?? [])
    setPolicies(pols ?? [])
    setEmployees(emps ?? [])
    setLoans(lns ?? [])
    setNewPeriod((p) => ({
      ...p,
      pay_group_id: p.pay_group_id || pgs?.[0]?.id || '',
      policy_id: p.policy_id || pols?.[0]?.id || '',
    }))
    setNewLoan((l) => ({ ...l, employee_id: l.employee_id || emps?.[0]?.id || '' }))
    if (prs?.length && !selectedPeriod) {
      selectPeriod(prs[0])
    }
  }

  const selectPeriod = async (p: PayrollPeriod) => {
    setSelectedPeriod(p)
    const slips = await api.get<Payslip[]>(`/api/v1/admin/payroll/periods/${p.id}/payslips`)
    setPayslips(slips ?? [])
  }

  useEffect(() => {
    loadAll()
  }, [])

  const createPeriod = async (e: FormEvent) => {
    e.preventDefault()
    await api.post('/api/v1/admin/payroll/periods', newPeriod)
    setMsg('Periode payroll baru dibuat.')
    await loadAll()
  }

  const runCalculate = async (id: string) => {
    const res = await api.post<{ employee_count: number; flagged_warning_count: number; total_net_pay: string }>(
      `/api/v1/admin/payroll/periods/${id}/calculate`,
    )
    setMsg(`Kalkulasi selesai: ${res.employee_count} karyawan | Total Net: ${formatRp(res.total_net_pay)} | Warning FLAGGED: ${res.flagged_warning_count}`)
    const slips = await api.get<Payslip[]>(`/api/v1/admin/payroll/periods/${id}/payslips`)
    setPayslips(slips ?? [])
    await loadAll()
  }

  const runApprove = async (id: string) => {
    await api.post(`/api/v1/admin/payroll/periods/${id}/approve`)
    setMsg('Periode disetujui & absensi pada rentang cut-off dikunci.')
    await loadAll()
    if (selectedPeriod) await selectPeriod(selectedPeriod)
  }

  const runMarkPaid = async (id: string) => {
    await api.post(`/api/v1/admin/payroll/periods/${id}/mark-paid`)
    setMsg('Periode ditandai PAID & cicilan kasbon diperbarui.')
    await loadAll()
    if (selectedPeriod) await selectPeriod(selectedPeriod)
  }

  const createLoan = async (e: FormEvent) => {
    e.preventDefault()
    await api.post('/api/v1/admin/loans', newLoan)
    setMsg('Kasbon karyawan berhasil dicatat.')
    await loadAll()
  }

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-2xl font-bold text-slate-900">Proses Payroll & Kasbon</h1>
          <p className="text-sm text-slate-500">Hitung gaji, BPJS, lembur, PPh 21, lock periode, dan export transfer bank CSV / Excel.</p>
        </div>
        <div className="flex bg-white border border-slate-200 rounded-lg p-1">
          <button onClick={() => setTab('periods')} className={`px-3 py-1.5 rounded-md text-sm font-medium cursor-pointer ${tab === 'periods' ? 'bg-slate-900 text-white' : 'text-slate-600'}`}>Periode Payroll</button>
          <button onClick={() => setTab('loans')} className={`px-3 py-1.5 rounded-md text-sm font-medium cursor-pointer ${tab === 'loans' ? 'bg-slate-900 text-white' : 'text-slate-600'}`}>Kasbon Karyawan</button>
        </div>
      </div>

      {msg && <div className="p-3 rounded-lg bg-emerald-50 border border-emerald-200 text-emerald-800 text-sm">{msg}</div>}

      {tab === 'periods' ? (
        <>
          <form onSubmit={createPeriod} className="bg-white rounded-xl border border-slate-200 p-4 space-y-3">
            <div className="font-semibold flex items-center gap-2"><Plus className="w-4 h-4 text-emerald-600" /> Buat Periode Payroll Baru</div>
            <div className="grid grid-cols-1 md:grid-cols-4 gap-3">
              <select value={newPeriod.pay_group_id} onChange={(e) => setNewPeriod({ ...newPeriod, pay_group_id: e.target.value })} className="px-3 py-2 border border-slate-300 rounded-lg text-sm">
                {payGroups.map((pg) => <option key={pg.id} value={pg.id}>{pg.name}</option>)}
              </select>
              <select value={newPeriod.policy_id} onChange={(e) => setNewPeriod({ ...newPeriod, policy_id: e.target.value })} className="px-3 py-2 border border-slate-300 rounded-lg text-sm">
                {policies.map((p) => <option key={p.id} value={p.id}>{p.name}</option>)}
              </select>
              <input required placeholder="Kode Periode" value={newPeriod.period_code} onChange={(e) => setNewPeriod({ ...newPeriod, period_code: e.target.value })} className="px-3 py-2 border border-slate-300 rounded-lg text-sm" />
              <input required placeholder="Nama Periode" value={newPeriod.name} onChange={(e) => setNewPeriod({ ...newPeriod, name: e.target.value })} className="px-3 py-2 border border-slate-300 rounded-lg text-sm" />
            </div>
            <div className="grid grid-cols-2 md:grid-cols-5 gap-3 text-xs">
              <div><label className="text-slate-500">Periode Mulai</label><input type="date" value={newPeriod.period_start_date} onChange={(e) => setNewPeriod({ ...newPeriod, period_start_date: e.target.value })} className="w-full px-2 py-1.5 border border-slate-300 rounded" /></div>
              <div><label className="text-slate-500">Periode Selesai</label><input type="date" value={newPeriod.period_end_date} onChange={(e) => setNewPeriod({ ...newPeriod, period_end_date: e.target.value })} className="w-full px-2 py-1.5 border border-slate-300 rounded" /></div>
              <div><label className="text-slate-500">Cut-Off Absen Mulai</label><input type="date" value={newPeriod.attendance_start_date} onChange={(e) => setNewPeriod({ ...newPeriod, attendance_start_date: e.target.value })} className="w-full px-2 py-1.5 border border-slate-300 rounded" /></div>
              <div><label className="text-slate-500">Cut-Off Absen Selesai</label><input type="date" value={newPeriod.attendance_end_date} onChange={(e) => setNewPeriod({ ...newPeriod, attendance_end_date: e.target.value })} className="w-full px-2 py-1.5 border border-slate-300 rounded" /></div>
              <div className="flex items-end"><button type="submit" className="w-full py-2 bg-emerald-600 text-white rounded-lg text-sm font-semibold cursor-pointer">Buat Periode</button></div>
            </div>
          </form>

          <div className="bg-white rounded-xl border border-slate-200 overflow-x-auto">
            <table className="w-full text-sm">
              <thead className="bg-slate-50 text-xs uppercase text-slate-600">
                <tr>
                  <th className="px-4 py-3 text-left">Periode</th>
                  <th className="px-4 py-3 text-left">Cut-Off Absen</th>
                  <th className="px-4 py-3 text-center">Status</th>
                  <th className="px-4 py-3 text-right">Aksi</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-100">
                {periods.map((p) => (
                  <tr key={p.id} className={selectedPeriod?.id === p.id ? 'bg-emerald-50/40' : ''}>
                    <td className="px-4 py-3 cursor-pointer" onClick={() => selectPeriod(p)}>
                      <div className="font-semibold text-slate-900">{p.name}</div>
                      <div className="text-xs font-mono text-slate-500">{p.period_code}</div>
                    </td>
                    <td className="px-4 py-3 text-xs font-mono">{p.attendance_start_date} s/d {p.attendance_end_date}</td>
                    <td className="px-4 py-3 text-center">
                      <span className="px-2.5 py-0.5 rounded-full text-xs font-bold bg-slate-100">{p.status}</span>
                    </td>
                    <td className="px-4 py-3 text-right space-x-1.5">
                      {(p.status === 'DRAFT' || p.status === 'CALCULATED') && (
                        <button onClick={() => runCalculate(p.id)} className="inline-flex items-center gap-1 px-2.5 py-1 bg-slate-900 text-white rounded text-xs cursor-pointer"><Calculator className="w-3 h-3" /> Hitung</button>
                      )}
                      {p.status === 'CALCULATED' && (
                        <button onClick={() => runApprove(p.id)} className="inline-flex items-center gap-1 px-2.5 py-1 bg-amber-600 text-white rounded text-xs cursor-pointer"><Lock className="w-3 h-3" /> Approve & Lock</button>
                      )}
                      {p.status === 'APPROVED' && (
                        <button onClick={() => runMarkPaid(p.id)} className="inline-flex items-center gap-1 px-2.5 py-1 bg-emerald-600 text-white rounded text-xs cursor-pointer"><CheckCircle2 className="w-3 h-3" /> Mark Paid</button>
                      )}
                      <button onClick={() => api.download(`/api/v1/admin/payroll/periods/${p.id}/export/bank-csv`, `bank-${p.period_code}.csv`)} className="inline-flex items-center gap-1 px-2.5 py-1 bg-blue-50 text-blue-700 rounded text-xs font-semibold cursor-pointer"><FileDown className="w-3 h-3" /> CSV</button>
                      <button onClick={() => api.download(`/api/v1/admin/payroll/periods/${p.id}/export/rekap-xlsx`, `rekap-${p.period_code}.xlsx`)} className="inline-flex items-center gap-1 px-2.5 py-1 bg-emerald-50 text-emerald-700 rounded text-xs font-semibold cursor-pointer"><FileSpreadsheet className="w-3 h-3" /> XLSX</button>
                    </td>
                  </tr>
                ))}
                {periods.length === 0 && <tr><td colSpan={4} className="px-4 py-8 text-center text-slate-500">Belum ada periode payroll.</td></tr>}
              </tbody>
            </table>
          </div>

          {selectedPeriod && (
            <div className="bg-white rounded-xl border border-slate-200 overflow-x-auto">
              <div className="p-4 border-b border-slate-200 font-semibold">
                Daftar Slip Gaji — {selectedPeriod.name} ({payslips.length} karyawan)
              </div>
              <table className="w-full text-sm">
                <thead className="bg-slate-50 text-xs uppercase text-slate-600">
                  <tr>
                    <th className="px-4 py-2.5 text-left">Karyawan</th>
                    <th className="px-4 py-2.5 text-right">Bruto</th>
                    <th className="px-4 py-2.5 text-right">Potongan</th>
                    <th className="px-4 py-2.5 text-right">BPJS Emp</th>
                    <th className="px-4 py-2.5 text-right">PPh 21</th>
                    <th className="px-4 py-2.5 text-right">Take Home Pay</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-slate-100">
                  {payslips.map((s) => (
                    <tr key={s.id}>
                      <td className="px-4 py-2.5">
                        <div className="font-medium">{s.employee_snapshot.full_name}</div>
                        <div className="text-xs text-slate-500">{s.employee_snapshot.employee_no} • {s.pph21_scheme_used}</div>
                      </td>
                      <td className="px-4 py-2.5 text-right">{formatRp(s.gross_earnings)}</td>
                      <td className="px-4 py-2.5 text-right text-rose-600">{formatRp(s.total_deductions)}</td>
                      <td className="px-4 py-2.5 text-right">{formatRp(s.bpjs_employee_total)}</td>
                      <td className="px-4 py-2.5 text-right">{formatRp(s.pph21_amount)}</td>
                      <td className="px-4 py-2.5 text-right font-bold text-emerald-700">{formatRp(s.net_pay)}</td>
                    </tr>
                  ))}
                  {payslips.length === 0 && <tr><td colSpan={6} className="px-4 py-8 text-center text-slate-500">Klik tombol Hitung pada periode di atas untuk menghasilkan slip gaji.</td></tr>}
                </tbody>
              </table>
            </div>
          )}
        </>
      ) : (
        <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
          <form onSubmit={createLoan} className="bg-white rounded-xl border border-slate-200 p-4 space-y-3">
            <div className="font-semibold">Catat Kasbon Baru</div>
            <select value={newLoan.employee_id} onChange={(e) => setNewLoan({ ...newLoan, employee_id: e.target.value })} className="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm">
              {employees.map((e) => <option key={e.id} value={e.id}>{e.employee_no} — {e.full_name}</option>)}
            </select>
            <input type="date" value={newLoan.loan_date} onChange={(e) => setNewLoan({ ...newLoan, loan_date: e.target.value })} className="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm" />
            <input type="number" placeholder="Nominal Pinjaman" value={newLoan.principal_amount} onChange={(e) => setNewLoan({ ...newLoan, principal_amount: e.target.value })} className="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm" />
            <input type="number" placeholder="Jumlah Cicilan" value={newLoan.total_installments} onChange={(e) => setNewLoan({ ...newLoan, total_installments: Number(e.target.value) })} className="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm" />
            <input placeholder="Catatan" value={newLoan.notes} onChange={(e) => setNewLoan({ ...newLoan, notes: e.target.value })} className="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm" />
            <button type="submit" className="w-full py-2 bg-emerald-600 text-white rounded-lg text-sm font-semibold cursor-pointer">Simpan Kasbon</button>
          </form>
          <div className="lg:col-span-2 bg-white rounded-xl border border-slate-200 overflow-x-auto">
            <table className="w-full text-sm">
              <thead className="bg-slate-50 text-xs uppercase text-slate-600">
                <tr>
                  <th className="px-4 py-3 text-left">Karyawan</th>
                  <th className="px-4 py-3 text-right">Pokok</th>
                  <th className="px-4 py-3 text-right">Cicilan</th>
                  <th className="px-4 py-3 text-right">Sisa</th>
                  <th className="px-4 py-3 text-center">Status</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-100">
                {loans.map((l) => (
                  <tr key={l.id}>
                    <td className="px-4 py-3">{l.employee_no} — {l.full_name}</td>
                    <td className="px-4 py-3 text-right">{formatRp(l.principal_amount)}</td>
                    <td className="px-4 py-3 text-right">{formatRp(l.installment_amount)} ({l.total_installments}x)</td>
                    <td className="px-4 py-3 text-right font-semibold">{formatRp(l.remaining_balance)}</td>
                    <td className="px-4 py-3 text-center text-xs font-semibold">{l.status}</td>
                  </tr>
                ))}
                {loans.length === 0 && <tr><td colSpan={5} className="px-4 py-8 text-center text-slate-500">Belum ada kasbon.</td></tr>}
              </tbody>
            </table>
          </div>
        </div>
      )}
    </div>
  )
}
