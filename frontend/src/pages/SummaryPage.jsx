import { useEffect, useState } from 'react'
import {
  AlertTriangle,
  ArrowRight,
  BadgeCheck,
  Ban,
  CalendarRange,
  CircleDashed,
  Hourglass,
  Play,
} from 'lucide-react'
import { Link } from 'react-router-dom'
import { ApiError, api } from '../api/client'
import { formatDate, isIsoDate } from '../utils/dates'
import { TASK_STATUS_ORDER, taskStatus } from '../utils/statuses'
import { btnPrimary, fieldClass, panelClass } from '../components/ui'

const KPI = {
  not_started: {
    icon: CircleDashed,
    iconClass: 'bg-slate-100 text-slate-500',
    valueClass: 'text-slate-900',
  },
  in_progress: {
    icon: Play,
    iconClass: 'bg-sky-50 text-sky-600',
    valueClass: 'text-sky-950',
  },
  pending_approval: {
    icon: Hourglass,
    iconClass: 'bg-amber-50 text-amber-600',
    valueClass: 'text-amber-950',
  },
  done: {
    icon: BadgeCheck,
    iconClass: 'bg-emerald-50 text-emerald-700',
    valueClass: 'text-emerald-950',
  },
  cancelled: {
    icon: Ban,
    iconClass: 'bg-rose-50 text-rose-600',
    valueClass: 'text-rose-950',
  },
}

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
        <h1 className="mb-5 text-xl font-semibold tracking-tight">Сводка</h1>
        <p className={`${panelClass} px-4 py-10 text-center text-sm text-slate-500`} role="status">
          Загрузка…
        </p>
      </section>
    )
  }

  if (!summary) {
    return (
      <section>
        <h1 className="mb-5 text-xl font-semibold tracking-tight">Сводка</h1>
        <div className="rounded-xl border border-rose-200 bg-rose-50 px-4 py-8 text-center" role="alert">
          <p className="text-sm text-rose-900">{loadError || 'Не удалось загрузить сводку'}</p>
          <button type="button" onClick={() => setRetry((value) => value + 1)} className={`${btnPrimary} mt-4`}>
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
      <h1 className="text-xl font-semibold tracking-tight text-slate-900">Сводка</h1>
      <p className="mb-5 mt-1 text-sm text-slate-500">Текущий срез по всем задачам, без учёта периода.</p>

      {loadError && (
        <p className="mb-4 rounded-lg bg-rose-50 px-3 py-2 text-sm text-rose-900" role="alert">
          {loadError}
        </p>
      )}

      <div className="grid grid-cols-2 gap-3 lg:grid-cols-3">
        {TASK_STATUS_ORDER.map((code) => {
          const meta = taskStatus(code)
          const tone = KPI[code]
          const Icon = tone.icon
          const count = counts[code] ?? 0
          return (
            <article
              key={code}
              aria-label={`${meta.label}: ${count}`}
              className={`${panelClass} min-w-0 p-3.5 sm:p-4`}
            >
              <div className="flex items-start justify-between gap-2">
                <h2 className="min-w-0 text-xs font-medium leading-snug text-slate-500">{meta.label}</h2>
                <span className={`flex size-8 shrink-0 items-center justify-center rounded-lg ${tone.iconClass}`}>
                  <Icon size={16} strokeWidth={1.75} aria-hidden="true" />
                </span>
              </div>
              <p className={`mt-3 text-3xl font-semibold tabular-nums tracking-tight ${tone.valueClass}`}>{count}</p>
            </article>
          )
        })}
        <Link
          to="/tasks?is_overdue=true"
          className="min-w-0 rounded-xl border border-rose-200/90 bg-rose-50 p-3.5 shadow-sm outline-none ring-rose-700/30 transition-colors hover:border-rose-300 hover:bg-rose-100 focus-visible:ring-2 sm:p-4"
        >
          <div className="flex items-start justify-between gap-2">
            <h2 className="min-w-0 text-xs font-semibold leading-snug text-rose-900">Просроченные</h2>
            <span className="flex size-8 shrink-0 items-center justify-center rounded-lg bg-rose-100 text-rose-700">
              <AlertTriangle size={16} strokeWidth={1.75} aria-hidden="true" />
            </span>
          </div>
          <p className="mt-3 text-3xl font-semibold tabular-nums tracking-tight text-rose-950">{summary.overdue ?? 0}</p>
          <p className="mt-2 inline-flex items-center gap-1 text-sm font-medium text-rose-800">
            Открыть список
            <ArrowRight size={16} strokeWidth={1.75} aria-hidden="true" />
          </p>
        </Link>
      </div>

      <section className={`${panelClass} mt-4 p-4 sm:p-5`}>
        <div className="flex flex-col gap-5 lg:flex-row lg:items-end lg:justify-between">
          <div className="min-w-0">
            <div className="flex items-center gap-2 text-slate-900">
              <span className="flex size-8 items-center justify-center rounded-lg bg-emerald-50 text-emerald-700">
                <BadgeCheck size={16} strokeWidth={1.75} aria-hidden="true" />
              </span>
              <h2 className="text-base font-semibold">Подтверждённые за период</h2>
            </div>
            <p className="mt-3 text-4xl font-semibold tabular-nums tracking-tight text-slate-900">
              {summary.approved_in_period ?? 0}
            </p>
            <p className="mt-1 text-sm text-slate-500">
              за {formatDate(summary.period?.from)} — {formatDate(summary.period?.to)}
            </p>
            <p className="mt-2 max-w-md text-sm text-slate-500">
              По умолчанию — последние 30 дней, включая сегодня. Учитывается весь последний день.
            </p>
          </div>

          <form className="min-w-0 lg:w-[28rem]" onSubmit={onApply} noValidate>
            <div className="mb-2 flex items-center gap-1.5 text-xs font-medium text-slate-500">
              <CalendarRange size={16} strokeWidth={1.75} aria-hidden="true" />
              Период
            </div>
            <div className="grid grid-cols-1 gap-2 sm:grid-cols-[1fr_1fr_auto] sm:items-end">
              <label className="block min-w-0" htmlFor="summary-from">
                <span className="mb-1 block text-xs font-medium text-slate-500">С</span>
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
                  className={fieldClass}
                />
              </label>
              <label className="block min-w-0" htmlFor="summary-to">
                <span className="mb-1 block text-xs font-medium text-slate-500">По</span>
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
                  className={fieldClass}
                />
              </label>
              <button type="submit" disabled={refreshing} className={btnPrimary}>
                {refreshing ? 'Обновление…' : 'Показать'}
              </button>
            </div>
            {visibleError && (
              <p id="summary-period-error" className="mt-2 text-sm text-rose-800" role="alert">
                {visibleError}
              </p>
            )}
          </form>
        </div>
      </section>
    </section>
  )
}
