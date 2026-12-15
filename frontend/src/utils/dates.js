export function isIsoDate(value) {
  if (typeof value !== 'string' || !/^\d{4}-\d{2}-\d{2}$/.test(value)) return false
  const [year, month, day] = value.split('-').map(Number)
  const date = new Date(Date.UTC(year, month - 1, day))
  return date.getUTCFullYear() === year && date.getUTCMonth() === month - 1 && date.getUTCDate() === day
}

/** Плановые даты API (`YYYY-MM-DD`) в формате ДД.ММ.ГГГГ. */
export function formatDate(value) {
  if (!isIsoDate(value)) return '—'
  const [year, month, day] = value.split('-')
  return `${day}.${month}.${year}`
}
