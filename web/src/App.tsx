import { BrowserRouter, Navigate, Route, Routes } from 'react-router-dom'
import Layout from './components/Layout'
import LoginPage from './pages/LoginPage'
import DashboardPage from './pages/DashboardPage'
import AttendancePage from './pages/AttendancePage'
import ShiftsPage from './pages/ShiftsPage'
import EmployeesPage from './pages/EmployeesPage'
import ApprovalsPage from './pages/ApprovalsPage'
import PoliciesPage from './pages/PoliciesPage'
import PayrollPage from './pages/PayrollPage'
import { getStoredToken } from './lib/api'

function Protected({ children }: { children: React.ReactNode }) {
  if (!getStoredToken()) {
    return <Navigate to="/login" replace />
  }
  return <>{children}</>
}

export default function App() {
  return (
    <BrowserRouter>
      <Routes>
        <Route path="/login" element={<LoginPage />} />
        <Route
          path="/"
          element={
            <Protected>
              <Layout />
            </Protected>
          }
        >
          <Route index element={<DashboardPage />} />
          <Route path="attendance" element={<AttendancePage />} />
          <Route path="shifts" element={<ShiftsPage />} />
          <Route path="employees" element={<EmployeesPage />} />
          <Route path="approvals" element={<ApprovalsPage />} />
          <Route path="policies" element={<PoliciesPage />} />
          <Route path="payroll" element={<PayrollPage />} />
        </Route>
      </Routes>
    </BrowserRouter>
  )
}
