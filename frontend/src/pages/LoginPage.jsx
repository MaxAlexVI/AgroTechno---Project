import { useState } from 'react'
import { BadgeCheck, MapPin, Users } from 'lucide-react'
import { Navigate } from 'react-router-dom'
import { ApiError } from '../api/client'
import { useAuth } from '../auth/AuthContext'
import { btnPrimary, fieldClass, LogoMark, panelClass } from '../components/ui'

const POINTS = [
  { icon: MapPin, text: 'Задачи по участкам и типам работ' },
  { icon: Users, text: 'Назначения для работников и групп' },
  { icon: BadgeCheck, text: 'Подтверждение и сводка для руководителя' },
]

export function LoginPage() {
  const { user, loading, login } = useAuth()
  const [loginName, setLoginName] = useState('')
  const [password, setPassword] = useState('')
  const [submitting, setSubmitting] = useState(false)
  const [formError, setFormError] = useState('')
  const [errorCode, setErrorCode] = useState('')
  const [fieldErrors, setFieldErrors] = useState({})

  if (loading) {
    return (
      <div className="grid min-h-dvh place-items-center bg-[#eef2f0] px-4 text-slate-500">
        Загрузка…
      </div>
    )
  }

  if (user) {
    return <Navigate to="/tasks" replace />
  }

  async function onSubmit(event) {
    event.preventDefault()
    if (submitting) return
    setSubmitting(true)
    setFormError('')
    setErrorCode('')
    setFieldErrors({})
    try {
      await login(loginName.trim(), password)
    } catch (err) {
      if (err instanceof ApiError) {
        setErrorCode(err.code)
        setFieldErrors(err.fields ?? {})
        if (err.code === 'too_many_attempts' || !err.fields) {
          setFormError(err.message)
        }
      } else {
        setErrorCode('network_error')
        setFormError('Не удалось связаться с сервером')
      }
      setSubmitting(false)
    }
  }

  return (
    <div className="min-h-dvh bg-[#eef2f0] lg:grid lg:grid-cols-2">
      <aside className="relative hidden flex-col justify-between overflow-hidden bg-gradient-to-b from-[#062e24] via-[#05261e] to-[#041d17] px-10 py-12 text-emerald-50 lg:flex">
        <div
          aria-hidden="true"
          className="pointer-events-none absolute inset-x-0 top-0 h-56"
          style={{
            background: 'radial-gradient(ellipse 90% 80% at 50% 0%, rgba(167, 243, 208, 0.16), transparent 68%)',
          }}
        />
        <div className="relative flex items-center gap-3">
          <LogoMark light className="size-10" />
          <div>
            <p className="text-lg font-semibold tracking-tight text-white">AgroTechno</p>
            <p className="text-sm text-emerald-200">Полевые работы</p>
          </div>
        </div>

        <div className="relative max-w-md">
          <h1 className="text-3xl font-semibold tracking-tight text-white">Учёт полевых работ</h1>
          <p className="mt-3 text-sm leading-relaxed text-emerald-100/90">
            Задачи, состав исполнителей и подтверждение результатов — в одной системе для руководителя и работника.
          </p>
          <ul className="mt-8 space-y-4">
            {POINTS.map((point) => (
              <li key={point.text} className="flex items-start gap-3 text-sm text-emerald-50">
                <span className="mt-0.5 flex size-8 shrink-0 items-center justify-center rounded-lg bg-white/10 text-emerald-100">
                  <point.icon size={16} strokeWidth={1.75} aria-hidden="true" />
                </span>
                <span className="pt-1.5">{point.text}</span>
              </li>
            ))}
          </ul>
        </div>

        <p className="relative text-xs text-emerald-300/80">AgroTechno</p>
      </aside>

      <div className="flex min-h-dvh items-center justify-center bg-[#eef2f0] px-4 py-10">
        <div className="w-full max-w-md">
          <div className="mb-6 flex items-center gap-3 lg:hidden">
            <LogoMark />
            <div>
              <p className="text-base font-semibold tracking-tight text-slate-900">AgroTechno</p>
              <p className="text-xs text-slate-500">Полевые работы</p>
            </div>
          </div>
          <h2 className="mb-1 text-2xl font-semibold tracking-tight text-slate-900">Вход</h2>
          <p className="mb-5 text-sm text-slate-500">Введите логин и пароль, чтобы продолжить.</p>
          <form onSubmit={onSubmit} className={`${panelClass} p-5 sm:p-6`} noValidate>
            {formError && (
              <p
                className={[
                  'mb-4 rounded-lg px-3 py-2 text-sm',
                  errorCode === 'too_many_attempts' ? 'bg-amber-50 text-amber-950' : 'bg-rose-50 text-rose-900',
                ].join(' ')}
                role="alert"
              >
                {formError}
              </p>
            )}

            <label className="mb-4 block" htmlFor="login">
              <span className="mb-1.5 block text-sm font-medium text-slate-700">Логин</span>
              <input
                id="login"
                name="login"
                autoComplete="username"
                value={loginName}
                onChange={(event) => setLoginName(event.target.value)}
                disabled={submitting}
                aria-invalid={Boolean(fieldErrors.login)}
                aria-describedby={fieldErrors.login ? 'login-error' : undefined}
                className={fieldClass}
              />
              {fieldErrors.login && (
                <span id="login-error" className="mt-1 block text-sm text-rose-800">
                  {fieldErrors.login}
                </span>
              )}
            </label>

            <label className="mb-5 block" htmlFor="password">
              <span className="mb-1.5 block text-sm font-medium text-slate-700">Пароль</span>
              <input
                id="password"
                name="password"
                type="password"
                autoComplete="current-password"
                value={password}
                onChange={(event) => setPassword(event.target.value)}
                disabled={submitting}
                aria-invalid={Boolean(fieldErrors.password)}
                aria-describedby={fieldErrors.password ? 'password-error' : undefined}
                className={fieldClass}
              />
              {fieldErrors.password && (
                <span id="password-error" className="mt-1 block text-sm text-rose-800">
                  {fieldErrors.password}
                </span>
              )}
            </label>

            <button type="submit" disabled={submitting} className={`${btnPrimary} w-full`}>
              {submitting ? 'Вход…' : 'Войти'}
            </button>
          </form>
        </div>
      </div>
    </div>
  )
}
