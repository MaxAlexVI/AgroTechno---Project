/** Общий статус задачи. `done` в интерфейсе — «Подтверждена». */
export const TASK_STATUSES = {
  not_started: {
    label: 'Не начата',
    badge: 'bg-stone-200 text-stone-800',
  },
  in_progress: {
    label: 'В работе',
    badge: 'bg-sky-100 text-sky-950',
  },
  pending_approval: {
    label: 'Ожидает подтверждения',
    badge: 'bg-amber-100 text-amber-950',
  },
  done: {
    label: 'Подтверждена',
    badge: 'bg-emerald-100 text-emerald-950',
  },
  cancelled: {
    label: 'Отменена',
    badge: 'bg-rose-100 text-rose-900',
  },
}

/** Индивидуальный статус назначения. `completed` в интерфейсе — «Завершена». */
export const ASSIGNMENT_STATUSES = {
  not_started: {
    label: 'Не начата',
    badge: 'bg-stone-200 text-stone-800',
  },
  in_progress: {
    label: 'В работе',
    badge: 'bg-sky-100 text-sky-950',
  },
  completed: {
    label: 'Завершена',
    badge: 'bg-teal-100 text-teal-950',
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
export const OVERDUE_BADGE = 'bg-rose-800 text-white'

const FALLBACK_BADGE = 'bg-stone-200 text-stone-800'

export function taskStatus(code) {
  return TASK_STATUSES[code] ?? { label: code ?? '', badge: FALLBACK_BADGE }
}

export function assignmentStatus(code) {
  return ASSIGNMENT_STATUSES[code] ?? { label: code ?? '', badge: FALLBACK_BADGE }
}
