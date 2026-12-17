import { assignmentStatus, OVERDUE_BADGE, OVERDUE_DOT, OVERDUE_LABEL, taskStatus } from '../utils/statuses'

function Badge({ label, badge, dot }) {
  return (
    <span
      className={`inline-flex max-w-full items-center gap-1.5 rounded-md px-2 py-0.5 text-xs font-medium leading-snug ${badge}`}
    >
      <span className={`size-1.5 shrink-0 rounded-full ${dot}`} aria-hidden="true" />
      <span className="break-words">{label}</span>
    </span>
  )
}

export function StatusBadge({ code, scope = 'task' }) {
  const meta = scope === 'assignment' ? assignmentStatus(code) : taskStatus(code)
  return <Badge label={meta.label} badge={meta.badge} dot={meta.dot} />
}

export function OverdueBadge() {
  return <Badge label={OVERDUE_LABEL} badge={OVERDUE_BADGE} dot={OVERDUE_DOT} />
}
