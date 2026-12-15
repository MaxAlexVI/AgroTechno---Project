import { useState } from 'react'
import { NavLink, Outlet, useNavigate } from 'react-router-dom'
import { useAuth } from '../auth/AuthContext'

const ROLE_LABELS = {
  manager: 'Руководитель',
  worker: 'Работник',
}

function navClass({ isActive }) {
  return [
    'rounded-full px-3 py-1.5 text-sm font-medium',
    isActive ? 'bg-field text-white' : 'text-ink hover:bg-white',
  ].join(' ')
}

export function Layout() {
  const { user, logout } = useAuth()
  const navigate = useNavigate()
  const [pending, setPending] = useState(false)
  const [error, setError] = useState('')
  const isManager = user?.role === 'manager'

  async function onLogout() {
    if (pending) return
    setPending(true)
    setError('')
    try {
      await logout()
      navigate('/login', { replace: true })
    } catch (err) {
      setError(err?.message || 'Не удалось выйти')
      setPending(false)
    }
  }

  return (
    <div className="min-h-dvh">
      <header className="border-b border-line bg-card">
        <div className="mx-auto flex w-full max-w-7xl flex-col gap-3 px-4 py-3 sm:flex-row sm:items-center sm:justify-between">
          <div className="flex items-center justify-between gap-3">
            <NavLink to="/tasks" className="text-lg font-semibold tracking-tight text-field-deep">
              AgroTechno
            </NavLink>
            <button
              type="button"
              onClick={onLogout}
              disabled={pending}
              className="rounded-full border border-line px-3 py-1.5 text-sm text-ink hover:bg-paper disabled:opacity-60 sm:hidden"
            >
              {pending ? 'Выход…' : 'Выйти'}
            </button>
          </div>

          <nav className="flex flex-wrap items-center gap-1" aria-label="Разделы">
            <NavLink to="/tasks" className={navClass}>
              Задачи
            </NavLink>
            {isManager && (
              <NavLink to="/summary" className={navClass}>
                Сводка
              </NavLink>
            )}
          </nav>

          <div className="flex items-center justify-between gap-3 sm:justify-end">
            <div className="min-w-0">
              <p className="truncate text-sm font-semibold text-ink">{user.full_name}</p>
              <p className="text-xs text-muted">{ROLE_LABELS[user.role] ?? user.role}</p>
            </div>
            <button
              type="button"
              onClick={onLogout}
              disabled={pending}
              className="hidden rounded-full border border-line bg-paper px-3 py-1.5 text-sm text-ink hover:bg-white disabled:opacity-60 sm:inline-flex"
            >
              {pending ? 'Выход…' : 'Выйти'}
            </button>
          </div>
        </div>
        {error && (
          <p className="mx-auto w-full max-w-7xl px-4 pb-3 text-sm text-rose-800" role="alert">
            {error}
          </p>
        )}
      </header>
      <main className="mx-auto w-full max-w-7xl px-4 py-6">
        <Outlet />
      </main>
    </div>
  )
}
