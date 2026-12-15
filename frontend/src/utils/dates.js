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

/** Часовой пояс стенда по умолчанию. Бэкенд считает просрочку в `APP_TIMEZONE`. */
export const APP_TIME_ZONE = 'Europe/Moscow'

const dateTimeFormat = new Intl.DateTimeFormat('ru-RU', {
  timeZone: APP_TIME_ZONE,
  day: '2-digit',
  month: '2-digit',
  year: 'numeric',
  hour: '2-digit',
  minute: '2-digit',
})

/** Метки времени API (RFC 3339) в `APP_TIMEZONE`, локаль ru-RU. */
export function formatDateTime(value) {
  if (!value) return '—'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return '—'
  return dateTimeFormat.format(date)
}

export function textLength(value) {
  return Array.from(value ?? '').length
}
