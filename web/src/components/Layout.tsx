import { NavLink, Outlet, useNavigate } from 'react-router-dom'
import {
  LayoutDashboard,
  Clock,
  CalendarClock,
  Users,
  CheckSquare,
  Sliders,
  Wallet,
  LogOut,
  Factory,
} from 'lucide-react'
import { clearAuthSession, getStoredUser } from '../lib/api'

const navItems = [
  { to: '/', label: 'Dashboard', icon: LayoutDashboard, end: true },
  { to: '/attendance', label: 'Absensi & FLAGGED', icon: Clock },
  { to: '/shifts', label: 'Multi-Shift & Jadwal', icon: CalendarClock },
  { to: '/employees', label: 'Karyawan & Pabrik', icon: Users },
  { to: '/approvals', label: 'Approval Cuti/Lembur', icon: CheckSquare },
  { to: '/policies', label: 'Aturan Fleksibel', icon: Sliders },
  { to: '/payroll', label: 'Payroll & Kasbon', icon: Wallet },
]

export default function Layout() {
  const user = getStoredUser()
  const navigate = useNavigate()

  const handleLogout = () => {
    clearAuthSession()
    navigate('/login')
  }

  return (
    <div className="min-h-screen flex bg-slate-50">
      <aside className="w-64 bg-slate-900 text-slate-100 flex flex-col shrink-0">
        <div className="h-16 px-5 flex items-center gap-3 border-b border-slate-800">
          <div className="w-9 h-9 rounded-lg bg-emerald-500 flex items-center justify-center text-slate-950">
            <Factory className="w-5 h-5" />
          </div>
          <div>
            <div className="font-bold text-sm tracking-wide">PabrikHR Admin</div>
            <div className="text-[11px] text-slate-400">Multi-Shift & Payroll</div>
          </div>
        </div>

        <nav className="flex-1 p-3 space-y-1">
          {navItems.map((item) => {
            const Icon = item.icon
            return (
              <NavLink
                key={item.to}
                to={item.to}
                end={item.end}
                className={({ isActive }) =>
                  `flex items-center gap-3 px-3 py-2.5 rounded-lg text-sm font-medium transition ${
                    isActive
                      ? 'bg-emerald-600 text-white'
                      : 'text-slate-300 hover:bg-slate-800 hover:text-white'
                  }`
                }
              >
                <Icon className="w-4 h-4 shrink-0" />
                <span>{item.label}</span>
              </NavLink>
            )
          })}
        </nav>

        <div className="p-4 border-t border-slate-800">
          <div className="text-xs text-slate-400">Masuk sebagai</div>
          <div className="text-sm font-semibold truncate">{user?.username}</div>
          <div className="text-[11px] text-emerald-400 mb-3">{user?.role}</div>
          <button
            onClick={handleLogout}
            className="w-full flex items-center justify-center gap-2 px-3 py-2 rounded-lg bg-slate-800 hover:bg-rose-600 text-xs font-medium transition cursor-pointer"
          >
            <LogOut className="w-3.5 h-3.5" />
            Keluar
          </button>
        </div>
      </aside>

      <main className="flex-1 min-w-0 overflow-auto">
        <div className="max-w-7xl mx-auto p-6">
          <Outlet />
        </div>
      </main>
    </div>
  )
}
