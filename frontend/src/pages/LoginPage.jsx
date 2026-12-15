import { useState } from 'react'
import { Navigate } from 'react-router-dom'
import { ApiError } from '../api/client'
import { useAuth } from '../auth/AuthContext'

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
      <div className="grid min-h-dvh place-items-center px-4 text-muted">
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
    <div className="grid min-h-dvh place-items-center px-4 py-10">
      <div className="w-full max-w-md">
        <p className="mb-2 text-sm font-medium tracking-wide text-field">Агро-Техно</p>
        <h1 className="mb-6 text-3xl font-semibold tracking-tight text-ink">Вход</h1>
        <form
          onSubmit={onSubmit}
          className="rounded-2xl border border-line bg-card p-5 shadow-[0_12px_40px_rgba(28,36,22,0.06)] sm:p-6"
          noValidate
        >
          {formError && (
            <p
              className={[
                'mb-4 rounded-xl px-3 py-2 text-sm',
                errorCode === 'too_many_attempts'
                  ? 'bg-amber-50 text-amber-950'
                  : 'bg-rose-50 text-rose-900',
              ].join(' ')}
              role="alert"
            >
              {formError}
            </p>
          )}

          <label className="mb-4 block" htmlFor="login">
            <span className="mb-1.5 block text-sm font-medium">Логин</span>
            <input
              id="login"
              name="login"
              autoComplete="username"
              value={loginName}
              onChange={(event) => setLoginName(event.target.value)}
              disabled={submitting}
              aria-invalid={Boolean(fieldErrors.login)}
              aria-describedby={fieldErrors.login ? 'login-error' : undefined}
              className="w-full rounded-xl border border-line bg-white px-3 py-2.5 outline-none ring-field focus:ring-2 disabled:opacity-60"
            />
            {fieldErrors.login && (
              <span id="login-error" className="mt-1 block text-sm text-rose-800">
                {fieldErrors.login}
              </span>
            )}
          </label>

          <label className="mb-5 block" htmlFor="password">
            <span className="mb-1.5 block text-sm font-medium">Пароль</span>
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
              className="w-full rounded-xl border border-line bg-white px-3 py-2.5 outline-none ring-field focus:ring-2 disabled:opacity-60"
            />
            {fieldErrors.password && (
              <span id="password-error" className="mt-1 block text-sm text-rose-800">
                {fieldErrors.password}
              </span>
            )}
          </label>

          <button
            type="submit"
            disabled={submitting}
            className="w-full rounded-xl bg-field px-4 py-2.5 font-semibold text-white hover:bg-field-deep disabled:cursor-not-allowed disabled:opacity-60"
          >
            {submitting ? 'Вход…' : 'Войти'}
          </button>
        </form>
      </div>
    </div>
  )
}
