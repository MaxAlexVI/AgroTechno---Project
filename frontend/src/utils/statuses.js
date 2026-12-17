/** Общий статус задачи. `done` в интерфейсе — «Подтверждена». */
export const TASK_STATUSES = {
  not_started: {
    label: 'Не начата',
    badge: 'border border-slate-500/15 bg-slate-500/10 text-slate-700',
    dot: 'bg-slate-400',
  },
  in_progress: {
    label: 'В работе',
    badge: 'border border-sky-600/15 bg-sky-500/10 text-sky-900',
    dot: 'bg-sky-500',
  },
  pending_approval: {
    label: 'Ожидает подтверждения',
    badge: 'border border-amber-600/20 bg-amber-500/10 text-amber-900',
    dot: 'bg-amber-500',
  },
  done: {
    label: 'Подтверждена',
    badge: 'border border-emerald-700/15 bg-emerald-600/10 text-emerald-800',
    dot: 'bg-emerald-600',
  },
  cancelled: {
    label: 'Отменена',
    badge: 'border border-rose-600/15 bg-rose-500/10 text-rose-800',
    dot: 'bg-rose-500',
  },
}

/** Индивидуальный статус назначения. `completed` в интерфейсе — «Завершена». */
export const ASSIGNMENT_STATUSES = {
  not_started: {
    label: 'Не начата',
    badge: 'border border-slate-500/15 bg-slate-500/10 text-slate-700',
    dot: 'bg-slate-400',
  },
  in_progress: {
    label: 'В работе',
    badge: 'border border-sky-600/15 bg-sky-500/10 text-sky-900',
    dot: 'bg-sky-500',
  },
  completed: {
    label: 'Завершена',
    badge: 'border border-teal-600/15 bg-teal-500/10 text-teal-900',
    dot: 'bg-teal-600',
  },
}

export const TASK_KINDS = {
  individual: 'Индивидуальная',
  group: 'Групповая',
}

export const TASK_STATUS_ORDER = [
  'not_started',
  'in_progress',
  'pending_approval',
  'done',
  'cancelled',
]

export const ASSIGNMENT_STATUS_ORDER = ['not_started', 'in_progress', 'completed']

export const OVERDUE_LABEL = 'Просрочена'
export const OVERDUE_BADGE = 'border border-rose-600/20 bg-rose-500/10 text-rose-800'
export const OVERDUE_DOT = 'bg-rose-600'

const FALLBACK_BADGE = 'border border-slate-500/15 bg-slate-500/10 text-slate-700'
const FALLBACK_DOT = 'bg-slate-400'

export function taskStatus(code) {
  return TASK_STATUSES[code] ?? { label: code ?? '', badge: FALLBACK_BADGE, dot: FALLBACK_DOT }
}

export function assignmentStatus(code) {
  return ASSIGNMENT_STATUSES[code] ?? { label: code ?? '', badge: FALLBACK_BADGE, dot: FALLBACK_DOT }
}
