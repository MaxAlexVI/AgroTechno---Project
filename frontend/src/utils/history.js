import { formatDate, isIsoDate } from './dates'
import { assignmentStatus, taskStatus } from './statuses'

const FIELD_LABELS = {
  title: 'название',
  description: 'описание',
  plot_id: 'участок',
  work_type_id: 'тип работ',
  planned_start_date: 'плановое начало',
  planned_end_date: 'плановое окончание',
  assignee_ids: 'исполнители',
}

function parseObject(raw) {
  if (typeof raw !== 'string' || raw === '') return null
  try {
    const value = JSON.parse(raw)
    if (!value || typeof value !== 'object' || Array.isArray(value)) return null
    return value
  } catch {
    return null
  }
}

function statusLabel(code) {
  if (!code) return '—'
  if (code in { not_started: 1, in_progress: 1, pending_approval: 1, done: 1, cancelled: 1 }) {
    return taskStatus(code).label
  }
  if (code === 'completed') return assignmentStatus(code).label
  return taskStatus(code).label
}

function formatFieldValue(key, value) {
  if (value == null || value === '') return 'пусто'
  if (key.endsWith('_date') && isIsoDate(String(value))) return formatDate(String(value))
  if (Array.isArray(value)) return value.length ? value.join(', ') : 'пусто'
  return String(value)
}

function employeeName(event, assignments) {
  const rawId = event.event_type === 'assignee_removed' ? event.old_value : event.new_value
  const byAssignment = assignments.find((item) => item.id === event.assignment_id)
  if (byAssignment?.employee?.full_name) return byAssignment.employee.full_name
  const byEmployee = assignments.find((item) => String(item.employee?.id) === String(rawId))
  if (byEmployee?.employee?.full_name) return byEmployee.employee.full_name
  return 'исполнитель'
}

function describeUpdate(oldRaw, newRaw) {
  const before = parseObject(oldRaw)
  const after = parseObject(newRaw)
  if (!after) return 'Изменены данные задачи'
  const parts = Object.keys(after).map((key) => {
    const label = FIELD_LABELS[key] ?? key
    const from = formatFieldValue(key, before?.[key])
    const to = formatFieldValue(key, after[key])
    return `${label}: ${from} → ${to}`
  })
  if (parts.length === 0) return 'Изменены данные задачи'
  return `Изменены данные задачи — ${parts.join('; ')}`
}

/** Русское описание события истории из раздела 6.2 ТЗ. */
export function describeHistoryEvent(event, assignments = []) {
  const name = employeeName(event, assignments)
  switch (event?.event_type) {
    case 'task_created': {
      const body = parseObject(event.new_value)
      return body?.title ? `Создана задача «${body.title}»` : 'Задача создана'
    }
    case 'task_updated':
      return describeUpdate(event.old_value, event.new_value)
    case 'assignee_added':
      return `Назначен исполнитель ${name}`
    case 'assignee_removed':
      return `Снят исполнитель ${name}`
    case 'assignment_started':
      return `${name} начал работу`
    case 'assignment_completed':
      return `${name} завершил работу`
    case 'status_changed':
      return `Общий статус: «${statusLabel(event.old_value)}» → «${statusLabel(event.new_value)}»`
    case 'task_approved':
      return 'Задача подтверждена'
    case 'task_cancelled':
      return `Задача отменена. Прежний статус: «${statusLabel(event.old_value)}»`
    default:
      return 'Событие в истории задачи'
  }
}
