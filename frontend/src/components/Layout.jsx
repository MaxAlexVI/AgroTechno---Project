import { useState } from 'react'
import { ClipboardList, LayoutDashboard, LogOut } from 'lucide-react'
import { NavLink, Outlet, useNavigate } from 'react-router-dom'
import { useAuth } from '../auth/AuthContext'
import { Avatar, LogoMark } from './ui'

const ROLE_LABELS = {
  manager: 'Руководитель',
  worker: 'Работник',
}

const iconProps = { size: 16, strokeWidth: 1.75 }

const brandSurface = 'bg-gradient-to-b from-[#062e24] via-[#05261e] to-[#041d17]'

function BrandGlow() {
  return (
    <div
      aria-hidden="true"
      className="pointer-events-none absolute inset-x-0 top-0 h-44"
      style={{
        background: 'radial-gradient(ellipse 90% 80% at 50% 0%, rgba(167, 243, 208, 0.16), transparent 68%)',
      }}
    />
  )
}

function navClass({ isActive }) {
  return [
    'flex items-center gap-2.5 rounded-lg border px-3 py-2 text-sm font-medium transition-colors',
    isActive
      ? 'border-emerald-400/20 bg-emerald-500/20 text-white'
      : 'border-transparent text-emerald-100/80 hover:bg-white/10 hover:text-white',
  ].join(' ')
}

function mobileNavClass({ isActive }) {
  return [
    'inline-flex items-center gap-1.5 rounded-lg border px-2.5 py-1.5 text-sm font-medium transition-colors',
    isActive
      ? 'border-emerald-400/20 bg-emerald-500/20 text-white'
      : 'border-transparent text-emerald-100/80 hover:bg-white/10 hover:text-white',
  ].join(' ')
}

export function Layout() {
  const { user, logout } = useAuth()
  const navigate = useNavigate()
  const [pending, setPending] = useState(false)
  const [error, setError] = useState('')
  const isManager = user?.role === 'manager'
  const roleLabel = ROLE_LABELS[user.role] ?? user.role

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
    <div className="min-h-dvh bg-[#eef2f0] text-slate-900">
      <aside className={`fixed inset-y-0 left-0 z-30 hidden w-60 flex-col overflow-hidden border-r border-black/20 lg:flex ${brandSurface}`}>
        <BrandGlow />
        <div className="relative flex items-center gap-2.5 px-4 py-5">
          <LogoMark light />
          <div className="min-w-0">
            <p className="truncate text-sm font-semibold tracking-tight text-white">AgroTechno</p>
            <p className="truncate text-xs text-emerald-200/70">Полевые работы</p>
          </div>
        </div>

        <nav className="relative flex flex-1 flex-col gap-1 px-3" aria-label="Разделы">
          <NavLink to="/tasks" className={navClass}>
            <ClipboardList {...iconProps} aria-hidden="true" />
            Задачи
          </NavLink>
          {isManager && (
            <NavLink to="/summary" className={navClass}>
              <LayoutDashboard {...iconProps} aria-hidden="true" />
              Сводка
            </NavLink>
          )}
        </nav>

        <div className="relative border-t border-white/10 p-3">
          <div className="flex items-center gap-2.5">
            <Avatar name={user.full_name} className="bg-emerald-400/20 text-emerald-50 ring-1 ring-emerald-200/25" />
            <div className="min-w-0 flex-1">
              <p className="truncate text-sm font-medium text-white">{user.full_name}</p>
              <p className="truncate text-xs text-emerald-200/70">{roleLabel}</p>
            </div>
            <button
              type="button"
              onClick={onLogout}
              disabled={pending}
              aria-label={pending ? 'Выход…' : 'Выйти'}
              title={pending ? 'Выход…' : 'Выйти'}
              className="inline-flex size-8 shrink-0 items-center justify-center rounded-lg text-emerald-100/80 transition-colors hover:bg-white/10 hover:text-white disabled:opacity-60"
            >
              <LogOut {...iconProps} aria-hidden="true" />
            </button>
          </div>
          {error && (
            <p className="mt-2 text-xs text-rose-200" role="alert">
              {error}
            </p>
          )}
        </div>
      </aside>

      <div className="min-w-0 lg:pl-60">
        <header className={`sticky top-0 z-20 overflow-hidden border-b border-black/20 lg:hidden ${brandSurface}`}>
          <BrandGlow />
          <div className="relative flex items-center gap-2 px-3 py-2">
            <LogoMark light className="size-8" />
            <div className="min-w-0 flex-1">
              <p className="truncate text-sm font-semibold tracking-tight text-white">AgroTechno</p>
              <p className="truncate text-[11px] text-emerald-200/70">{user.full_name}</p>
            </div>
            <button
              type="button"
              onClick={onLogout}
              disabled={pending}
              aria-label={pending ? 'Выход…' : 'Выйти'}
              className="relative inline-flex shrink-0 items-center gap-1.5 rounded-lg border border-white/15 px-2 py-1.5 text-sm text-emerald-50 hover:bg-white/10 disabled:opacity-60"
            >
              <LogOut {...iconProps} aria-hidden="true" />
              <span className="max-[380px]:hidden">{pending ? 'Выход…' : 'Выйти'}</span>
            </button>
          </div>
          <nav className="relative flex items-center gap-1 px-3 pb-2" aria-label="Разделы">
            <NavLink to="/tasks" className={mobileNavClass}>
              <ClipboardList {...iconProps} aria-hidden="true" />
              Задачи
            </NavLink>
            {isManager && (
              <NavLink to="/summary" className={mobileNavClass}>
                <LayoutDashboard {...iconProps} aria-hidden="true" />
                Сводка
              </NavLink>
            )}
          </nav>
          {error && (
            <p className="relative px-3 pb-2 text-sm text-rose-200" role="alert">
              {error}
            </p>
          )}
        </header>

        <main className="mx-auto w-full min-w-0 max-w-[1440px] px-3 py-5 sm:px-6 sm:py-6 lg:px-8">
          <Outlet />
        </main>
      </div>
    </div>
  )
}
