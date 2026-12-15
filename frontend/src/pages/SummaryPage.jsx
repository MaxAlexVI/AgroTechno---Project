import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { ApiError, api } from '../api/client'
import { formatDate, isIsoDate } from '../utils/dates'
import { TASK_STATUS_ORDER, taskStatus } from '../utils/statuses'

const controlClass =
  'w-full min-w-0 rounded-xl border border-line bg-white px-3 py-2 text-sm outline-none ring-field focus:ring-2 disabled:opacity-60'

function errorText(err) {
  if (err instanceof ApiError && err.message) return err.message
  return 'Не удалось загрузить сводку'
}

function periodError(from, to) {
  if (!isIsoDate(from) || !isIsoDate(to)) return 'Некорректный период'
  if (from > to) return 'Дата начала не может быть позже даты окончания'
  return ''
}

export function SummaryPage() {
  const [summary, setSummary] = useState(null)
  const [from, setFrom] = useState('')
  const [to, setTo] = useState('')
  const [formError, setFormError] = useState('')
  const [loadError, setLoadError] = useState('')
  const [loading, setLoading] = useState(true)
  const [refreshing, setRefreshing] = useState(false)
  const [retry, setRetry] = useState(0)

  useEffect(() => {
    let cancelled = false
    setLoading(true)
    setLoadError('')
    api('/api/summary')
      .then((data) => {
        if (cancelled) return
        setSummary(data)
        setFrom(typeof data?.period?.from === 'string' ? data.period.from : '')
        setTo(typeof data?.period?.to === 'string' ? data.period.to : '')
      })
      .catch((err) => {
        if (!cancelled) setLoadError(errorText(err))
      })
      .finally(() => {
        if (!cancelled) setLoading(false)
      })
    return () => {
      cancelled = true
    }
  }, [retry])

  async function onApply(event) {
    event.preventDefault()
    const message = periodError(from, to)
    setFormError(message)
    if (message || refreshing) return
    setRefreshing(true)
    setLoadError('')
    try {
      const params = new URLSearchParams({ from, to })
      const data = await api(`/api/summary?${params}`)
      setSummary(data)
    } catch (err) {
      const text = errorText(err)
      if (err instanceof ApiError && err.code === 'invalid_period') setFormError(text)
      else setLoadError(text)
    } finally {
      setRefreshing(false)
    }
  }

  if (loading) {
    return (
      <section>
        <h1 className="mb-5 text-2xl font-semibold tracking-tight">Сводка</h1>
        <p className="rounded-2xl border border-line bg-card px-4 py-10 text-center text-muted" role="status">
          Загрузка…
        </p>
      </section>
    )
  }

  if (!summary) {
    return (
      <section>
        <h1 className="mb-5 text-2xl font-semibold tracking-tight">Сводка</h1>
        <div className="rounded-2xl border border-rose-200 bg-rose-50 px-4 py-8 text-center" role="alert">
          <p className="text-sm text-rose-900">{loadError || 'Не удалось загрузить сводку'}</p>
          <button
            type="button"
            onClick={() => setRetry((value) => value + 1)}
            className="mt-4 rounded-xl bg-field px-4 py-2 text-sm font-semibold text-white hover:bg-field-deep"
          >
            Повторить
          </button>
        </div>
      </section>
    )
  }

  const counts = summary.by_status ?? {}
  const draftError = from && to ? periodError(from, to) : ''
  const visibleError = formError || draftError

  return (
    <section className="min-w-0">
      <h1 className="mb-2 text-2xl font-semibold tracking-tight">Сводка</h1>
      <p className="mb-5 text-sm text-muted">Текущий срез по всем задачам, без учёта периода.</p>

      {loadError && (
        <p className="mb-4 rounded-xl bg-rose-50 px-3 py-2 text-sm text-rose-900" role="alert">
          {loadError}
        </p>
      )}

      <div className="grid grid-cols-2 gap-3 sm:grid-cols-3">
        {TASK_STATUS_ORDER.map((code) => {
          const meta = taskStatus(code)
          const count = counts[code] ?? 0
          return (
            <article
              key={code}
              aria-label={`${meta.label}: ${count}`}
              className="min-w-0 rounded-2xl border border-line bg-card p-4"
            >
              <span className={`inline-flex max-w-full rounded-full px-2.5 py-0.5 text-xs font-medium ${meta.badge}`}>
                {meta.label}
              </span>
              <p className="mt-3 text-3xl font-semibold tabular-nums">{count}</p>
            </article>
          )
        })}
        <Link
          to="/tasks?is_overdue=true"
          className="min-w-0 rounded-2xl border border-rose-300 bg-rose-50 p-4 outline-none ring-field hover:bg-rose-100 focus-visible:ring-2"
        >
          <h2 className="text-sm font-semibold text-rose-950">Просроченные</h2>
          <p className="mt-3 text-3xl font-semibold tabular-nums text-rose-950">{summary.overdue ?? 0}</p>
          <p className="mt-2 text-sm font-medium text-field-deep">Открыть список</p>
        </Link>
      </div>

      <section className="mt-6 rounded-2xl border border-line bg-card p-4 sm:p-5">
        <h2 className="text-lg font-semibold">Подтверждённые за период</h2>
        <p className="mt-1 text-sm text-muted">
          По умолчанию — последние 30 дней, включая сегодня. Учитывается весь последний день.
        </p>
        <form className="mt-4" onSubmit={onApply} noValidate>
          <div className="grid grid-cols-1 gap-3 sm:grid-cols-[1fr_1fr_auto] sm:items-end">
            <label className="block min-w-0" htmlFor="summary-from">
              <span className="mb-1.5 block text-sm font-medium">С</span>
              <input
                id="summary-from"
                type="date"
                value={from}
                max={to || undefined}
                onChange={(event) => {
                  setFrom(event.target.value)
                  setFormError('')
                }}
                aria-invalid={Boolean(visibleError)}
                disabled={refreshing}
                className={controlClass}
              />
            </label>
            <label className="block min-w-0" htmlFor="summary-to">
              <span className="mb-1.5 block text-sm font-medium">По</span>
              <input
                id="summary-to"
                type="date"
                value={to}
                min={from || undefined}
                onChange={(event) => {
                  setTo(event.target.value)
                  setFormError('')
                }}
                aria-invalid={Boolean(visibleError)}
                aria-describedby={visibleError ? 'summary-period-error' : undefined}
                disabled={refreshing}
                className={controlClass}
              />
            </label>
            <button
              type="submit"
              disabled={refreshing}
              className="rounded-xl bg-field px-4 py-2 text-sm font-semibold text-white hover:bg-field-deep disabled:cursor-not-allowed disabled:opacity-60"
            >
              {refreshing ? 'Обновление…' : 'Показать'}
            </button>
          </div>
          {visibleError && (
            <p id="summary-period-error" className="mt-2 text-sm text-rose-800" role="alert">
              {visibleError}
            </p>
          )}
        </form>
        <p className="mt-5 text-4xl font-semibold tabular-nums">{summary.approved_in_period ?? 0}</p>
        <p className="mt-1 text-sm text-muted">
          за {formatDate(summary.period?.from)} — {formatDate(summary.period?.to)}
        </p>
      </section>
    </section>
  )
}
