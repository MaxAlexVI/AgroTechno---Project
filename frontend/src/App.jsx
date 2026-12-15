import { Navigate, Route, Routes } from 'react-router-dom'
import { ProtectedRoute } from './auth/ProtectedRoute'
import { Layout } from './components/Layout'
import { LoginPage } from './pages/LoginPage'
import { SummaryPage } from './pages/SummaryPage'
import { TasksPage } from './pages/TasksPage'

export default function App() {
  return (
    <Routes>
      <Route path="/login" element={<LoginPage />} />
      <Route element={<ProtectedRoute />}>
        <Route element={<Layout />}>
          <Route index element={<Navigate to="/tasks" replace />} />
          <Route path="/tasks" element={<TasksPage />} />
          <Route element={<ProtectedRoute roles={['manager']} />}>
            <Route path="/summary" element={<SummaryPage />} />
          </Route>
          <Route path="*" element={<Navigate to="/tasks" replace />} />
        </Route>
      </Route>
    </Routes>
  )
}
