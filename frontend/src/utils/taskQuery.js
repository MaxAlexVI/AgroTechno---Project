import { ASSIGNMENT_STATUS_ORDER, TASK_STATUS_ORDER } from './statuses'
import { isIsoDate } from './dates'

export const SORT_OPTIONS = [
  { value: 'planned_end_date', label: 'Срок окончания' },
  { value: 'created_at', label: 'Дата создания' },
  { value: 'status', label: 'Статус' },
]

export const PAGE_SIZE_PRESETS = [20, 50, 100]

const SORTS = new Set(SORT_OPTIONS.map((item) => item.value))
const TASK_STATUSES = new Set(TASK_STATUS_ORDER)
const ASSIGNMENT_STATUSES = new Set(ASSIGNMENT_STATUS_ORDER)

const DEFAULTS = {
  sort: 'planned_end_date',
  order: 'asc',
  page: '1',
  page_size: '20',
}

function readId(raw) {
  return typeof raw === 'string' && /^[1-9]\d*$/.test(raw) ? raw : ''
}

function readPage(raw) {
  if (typeof raw !== 'string' || !/^[1-9]\d*$/.test(raw)) return 1
  return Number(raw)
}

function readPageSize(raw) {
  if (typeof raw !== 'string' || !/^[1-9]\d*$/.test(raw)) return 20
  const size = Number(raw)
  return size <= 100 ? size : 20
}

export function readTaskQuery(isManager, searchParams) {
  const sortRaw = searchParams.get('sort')
  const orderRaw = searchParams.get('order')
  const pageSize = readPageSize(searchParams.get('page_size'))
  const query = {
    page: readPage(searchParams.get('page')),
    pageSize,
    sort: SORTS.has(sortRaw) ? sortRaw : 'planned_end_date',
    order: orderRaw === 'desc' ? 'desc' : 'asc',
    status: '',
    employeeId: '',
    plotId: '',
    workTypeId: '',
    overdue: false,
    myStatus: '',
    plannedEndFrom: '',
    plannedEndTo: '',
  }

  if (isManager) {
    const status = searchParams.get('status')
    query.status = TASK_STATUSES.has(status) ? status : ''
    query.employeeId = readId(searchParams.get('employee_id'))
    query.plotId = readId(searchParams.get('plot_id'))
    query.workTypeId = readId(searchParams.get('work_type_id'))
    query.overdue = searchParams.get('is_overdue') === 'true'
  } else {
    const myStatus = searchParams.get('my_status')
    query.myStatus = ASSIGNMENT_STATUSES.has(myStatus) ? myStatus : ''
    const from = searchParams.get('planned_end_from')
    const to = searchParams.get('planned_end_to')
    query.plannedEndFrom = isIsoDate(from) ? from : ''
    query.plannedEndTo = isIsoDate(to) ? to : ''
  }

  return query
}

export function taskQueryPeriodError(query, isManager) {
  if (isManager) return ''
  if (query.plannedEndFrom && query.plannedEndTo && query.plannedEndFrom > query.plannedEndTo) {
    return 'Дата «по» не может быть раньше даты «с»'
  }
  return ''
}

export function hasTaskFilters(query, isManager) {
  if (isManager) {
    return Boolean(query.status || query.employeeId || query.plotId || query.workTypeId || query.overdue)
  }
  return Boolean(query.myStatus || query.plannedEndFrom || query.plannedEndTo)
}

export function toTaskSearch(query, isManager) {
  const params = new URLSearchParams()
  params.set('page', String(query.page))
  params.set('page_size', String(query.pageSize))
  params.set('sort', query.sort)
  params.set('order', query.order)
  if (isManager) {
    if (query.status) params.set('status', query.status)
    if (query.employeeId) params.set('employee_id', query.employeeId)
    if (query.plotId) params.set('plot_id', query.plotId)
    if (query.workTypeId) params.set('work_type_id', query.workTypeId)
    if (query.overdue) params.set('is_overdue', 'true')
  } else {
    if (query.myStatus) params.set('my_status', query.myStatus)
    if (query.plannedEndFrom) params.set('planned_end_from', query.plannedEndFrom)
    if (query.plannedEndTo) params.set('planned_end_to', query.plannedEndTo)
  }
  return params.toString()
}

export function writeTaskParam(searchParams, key, value) {
  const next = new URLSearchParams(searchParams)
  const normalized = value == null ? '' : String(value)
  if (normalized === '' || DEFAULTS[key] === normalized) next.delete(key)
  else next.set(key, normalized)
  if (key !== 'page') next.delete('page')
  return next
}

export function clearTaskFilters(searchParams) {
  const next = new URLSearchParams(searchParams)
  for (const key of [
    'status',
    'employee_id',
    'plot_id',
    'work_type_id',
    'is_overdue',
    'my_status',
    'planned_end_from',
    'planned_end_to',
    'page',
  ]) {
    next.delete(key)
  }
  return next
}

export function pageSizeOptions(current) {
  if (PAGE_SIZE_PRESETS.includes(current)) return PAGE_SIZE_PRESETS
  return [...PAGE_SIZE_PRESETS, current].sort((left, right) => left - right)
}
