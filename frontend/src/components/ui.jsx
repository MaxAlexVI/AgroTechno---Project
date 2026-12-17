import { Sprout } from 'lucide-react'

export const fieldClass =
  'w-full min-w-0 rounded-lg border border-slate-200 bg-white px-2.5 py-1.5 text-sm text-slate-900 outline-none transition-colors focus:border-emerald-700 focus:ring-2 focus:ring-emerald-700/20 disabled:cursor-not-allowed disabled:opacity-60'

export const btnPrimary =
  'inline-flex items-center justify-center gap-1.5 rounded-lg bg-emerald-700 px-3.5 py-2 text-sm font-semibold text-white shadow-sm transition-colors hover:bg-emerald-800 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-emerald-700/40 disabled:cursor-not-allowed disabled:opacity-60'

export const btnSecondary =
  'inline-flex items-center justify-center gap-1.5 rounded-lg border border-slate-200 bg-white px-3.5 py-2 text-sm font-medium text-slate-700 shadow-sm transition-colors hover:bg-slate-50 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-emerald-700/30 disabled:cursor-not-allowed disabled:opacity-60'

export const btnDanger =
  'inline-flex items-center justify-center gap-1.5 rounded-lg border border-rose-200 bg-rose-50 px-3.5 py-2 text-sm font-semibold text-rose-800 transition-colors hover:bg-rose-100 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-rose-700/30 disabled:cursor-not-allowed disabled:opacity-60'

export const panelClass = 'rounded-xl border border-slate-200/90 bg-white shadow-sm'

export function initials(name) {
  const parts = String(name ?? '')
    .trim()
    .split(/\s+/)
    .filter(Boolean)
  if (parts.length === 0) return '—'
  const first = Array.from(parts[0])[0] ?? ''
  const second = parts.length > 1 ? (Array.from(parts[1])[0] ?? '') : (Array.from(parts[0])[1] ?? '')
  return `${first}${second}`.toLocaleUpperCase('ru-RU')
}

export function Avatar({ name, className = '' }) {
  return (
    <span
      className={`inline-flex size-8 shrink-0 items-center justify-center rounded-full bg-emerald-100 text-[11px] font-semibold tracking-tight text-emerald-800 ${className}`}
      aria-hidden="true"
    >
      {initials(name)}
    </span>
  )
}

export function LogoMark({ className = 'size-9', light = false }) {
  return (
    <span
      className={[
        'inline-flex shrink-0 items-center justify-center rounded-lg',
        light ? 'bg-emerald-500 text-white' : 'bg-emerald-700 text-white',
        className,
      ].join(' ')}
    >
      <Sprout size={18} strokeWidth={1.75} aria-hidden="true" />
    </span>
  )
}

export function ProgressMeter({ progress, wide = false }) {
  const completed = progress?.completed ?? 0
  const total = progress?.total ?? 0
  const percent = total > 0 ? Math.min(100, Math.round((completed / total) * 100)) : 0
  const label = `Завершено ${completed} из ${total}`

  if (wide) {
    return (
      <div className="min-w-0" aria-label={label}>
        <div className="mb-1.5 flex items-baseline justify-between gap-3">
          <span className="text-sm font-medium tabular-nums text-slate-900">
            {completed}/{total}
          </span>
          <span className="text-xs tabular-nums text-slate-500">{percent}%</span>
        </div>
        <div className="h-1.5 w-full overflow-hidden rounded-full bg-slate-100">
          <div className="h-full rounded-full bg-emerald-600" style={{ width: `${percent}%` }} />
        </div>
      </div>
    )
  }

  return (
    <span className="inline-flex max-w-full items-center gap-2" aria-label={label}>
      <span className="tabular-nums">
        {completed}/{total}
      </span>
      <span className="h-1.5 w-16 shrink-0 overflow-hidden rounded-full bg-slate-200">
        <span className="block h-full rounded-full bg-emerald-600" style={{ width: `${percent}%` }} />
      </span>
    </span>
  )
}
