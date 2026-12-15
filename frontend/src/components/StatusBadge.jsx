import { assignmentStatus, OVERDUE_BADGE, OVERDUE_LABEL, taskStatus } from '../utils/statuses'

export function StatusBadge({ code, scope = 'task' }) {
  const meta = scope === 'assignment' ? assignmentStatus(code) : taskStatus(code)
  return (
    <span
      className={`inline-block max-w-full rounded-full px-2.5 py-0.5 text-xs font-medium leading-snug break-words ${meta.badge}`}
    >
      {meta.label}
    </span>
  )
}

export function OverdueBadge() {
  return (
    <span className={`inline-block max-w-full rounded-full px-2.5 py-0.5 text-xs font-medium break-words ${OVERDUE_BADGE}`}>
      {OVERDUE_LABEL}
    </span>
  )
}
