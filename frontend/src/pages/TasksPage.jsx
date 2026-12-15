import { useEffect, useMemo, useState } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import { ApiError, api } from '../api/client'
import { useAuth } from '../auth/AuthContext'
import { OverdueBadge, StatusBadge } from '../components/StatusBadge'
import { formatDate } from '../utils/dates'
import {
  ASSIGNMENT_STATUS_ORDER,
  TASK_KINDS,
  TASK_STATUS_ORDER,
  taskStatus,
  assignmentStatus,
} from '../utils/statuses'
import {
  SORT_OPTIONS,
  clearTaskFilters,
  hasTaskFilters,
  pageSizeOptions,
  readTaskQuery,
  taskQueryPeriodError,
  toTaskSearch,
  writeTaskParam,
} from '../utils/taskQuery'

const controlClass =
  'w-full min-w-0 rounded-xl border border-line bg-white px-3 py-2 text-sm outline-none ring-field focus:ring-2 disabled:opacity-60'

function errorText(err) {
  if (err instanceof ApiError && err.message) return err.message
  return 'Не удалось загрузить задачи'
}

function progressText(progress) {
  const completed = progress?.completed ?? 0
  const total = progress?.total ?? 0
  return `${completed}/${total}`
}

export function TasksPage() {
  const { user } = useAuth()
  const isManager = user?.role === 'manager'
  const [searchParams, setSearchParams] = useSearchParams()
  const rawQuery = searchParams.toString()
  const query = useMemo(
    () => readTaskQuery(isManager, new URLSearchParams(rawQuery)),
    [isManager, rawQuery],
  )
  const periodError = taskQueryPeriodError(query, isManager)
  const filtersActive = hasTaskFilters(query, isManager)
  const requestKey = toTaskSearch(query, isManager)

  const [refs, setRefs] = useState({ plots: [], workTypes: [], workers: [] })
  const [refsError, setRefsError] = useState('')
  const [list, setList] = useState({ items: [], page: 1, page_size: query.pageSize, total: 0 })
  const [fieldErrors, setFieldErrors] = useState({})
  const [loadError, setLoadError] = useState('')
  const [loading, setLoading] = useState(true)
  const [retry, setRetry] = useState(0)

  useEffect(() => {
    if (!isManager) return undefined
    let cancelled = false
    api('/api/references')
      .then((data) => {
        if (cancelled) return
        setRefs({
          plots: Array.isArray(data?.plots) ? data.plots : [],
          workTypes: Array.isArray(data?.work_types) ? data.work_types : [],
          workers: Array.isArray(data?.workers) ? data.workers : [],
        })
        setRefsError('')
      })
      .catch((err) => {
        if (!cancelled) setRefsError(errorText(err))
      })
    return () => {
      cancelled = true
    }
  }, [isManager])

  useEffect(() => {
    if (periodError) {
      setLoading(false)
      setLoadError('')
      setFieldErrors({})
      setList({ items: [], page: query.page, page_size: query.pageSize, total: 0 })
      return undefined
    }

    let cancelled = false
    setLoading(true)
    setLoadError('')
    setFieldErrors({})
    api(`/api/tasks?${requestKey}`)
      .then((data) => {
        if (cancelled) return
        setList({
          items: Array.isArray(data?.items) ? data.items : [],
          page: data?.page ?? query.page,
          page_size: data?.page_size ?? query.pageSize,
          total: data?.total ?? 0,
        })
      })
      .catch((err) => {
        if (cancelled) return
        const fields = err instanceof ApiError && err.fields ? err.fields : null
        if (fields && Object.keys(fields).length > 0) {
          setFieldErrors(fields)
          setLoadError('')
        } else {
          setLoadError(errorText(err))
        }
        setList({ items: [], page: query.page, page_size: query.pageSize, total: 0 })
      })
      .finally(() => {
        if (!cancelled) setLoading(false)
      })
    return () => {
      cancelled = true
    }
  }, [periodError, query.page, query.pageSize, requestKey, retry])

  function updateParam(key, value) {
    setSearchParams(writeTaskParam(searchParams, key, value), { replace: true })
  }

  function updatePage(page) {
    const next = writeTaskParam(searchParams, 'page', page)
    setSearchParams(next, { replace: false })
  }

  const page = list.page || query.page
  const pageSize = list.page_size || query.pageSize
  const total = list.total
  const pageCount = Math.max(1, Math.ceil(total / pageSize))
  const rangeFrom = total === 0 ? 0 : (page - 1) * pageSize + 1
  const rangeTo = Math.min(page * pageSize, total)
  const hasFieldErrors = Object.keys(fieldErrors).length > 0
  const showList = !loading && !loadError && !periodError && list.items.length > 0
  const showEmpty = !loading && !loadError && !periodError && !hasFieldErrors && total === 0
  const showOutOfRange =
    !loading && !loadError && !periodError && !hasFieldErrors && total > 0 && list.items.length === 0

  return (
    <section className="min-w-0">
      <div className="mb-5 flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <h1 className="text-2xl font-semibold tracking-tight">Задачи</h1>
        {isManager && (
          <Link
            to="/tasks/new"
            className="inline-flex w-full items-center justify-center rounded-xl bg-field px-4 py-2.5 text-sm font-semibold text-white hover:bg-field-deep sm:w-auto"
          >
            Создать задачу
          </Link>
        )}
      </div>

      <form
        className="mb-4 rounded-2xl border border-line bg-card p-4"
        onSubmit={(event) => event.preventDefault()}
      >
        <h2 className="mb-3 text-sm font-semibold text-muted">Фильтры</h2>
        {refsError && (
          <p className="mb-3 rounded-xl bg-rose-50 px-3 py-2 text-sm text-rose-900" role="alert">
            {refsError}
          </p>
        )}

        {isManager ? (
          <ManagerFilters
            query={query}
            refs={refs}
            fieldErrors={fieldErrors}
            onChange={updateParam}
          />
        ) : (
          <WorkerFilters
            query={query}
            fieldErrors={fieldErrors}
            periodError={periodError}
            onChange={updateParam}
          />
        )}

        <div className="mt-3 grid grid-cols-1 gap-3 sm:grid-cols-2">
          <label className="block min-w-0" htmlFor="filter-sort">
            <span className="mb-1.5 block text-sm font-medium">Сортировка</span>
            <select
              id="filter-sort"
              value={query.sort}
              onChange={(event) => updateParam('sort', event.target.value)}
              className={controlClass}
            >
              {SORT_OPTIONS.map((option) => (
                <option key={option.value} value={option.value}>
                  {option.label}
                </option>
              ))}
            </select>
            {fieldErrors.sort && <FieldError id="filter-sort-error">{fieldErrors.sort}</FieldError>}
          </label>
          <label className="block min-w-0" htmlFor="filter-order">
            <span className="mb-1.5 block text-sm font-medium">Направление</span>
            <select
              id="filter-order"
              value={query.order}
              onChange={(event) => updateParam('order', event.target.value)}
              className={controlClass}
            >
              <option value="asc">По возрастанию</option>
              <option value="desc">По убыванию</option>
            </select>
            {fieldErrors.order && <FieldError id="filter-order-error">{fieldErrors.order}</FieldError>}
          </label>
        </div>

        {filtersActive && (
          <button
            type="button"
            onClick={() => setSearchParams(clearTaskFilters(searchParams), { replace: true })}
            className="mt-3 rounded-full border border-line px-3 py-1.5 text-sm hover:bg-paper"
          >
            Сбросить фильтры
          </button>
        )}
      </form>

      {loading && (
        <p
          className="rounded-2xl border border-line bg-card px-4 py-10 text-center text-muted"
          role="status"
        >
          Загрузка…
        </p>
      )}

      {!loading && loadError && (
        <div className="rounded-2xl border border-rose-200 bg-rose-50 px-4 py-8 text-center" role="alert">
          <p className="text-sm text-rose-900">{loadError}</p>
          <button
            type="button"
            onClick={() => setRetry((value) => value + 1)}
            className="mt-4 rounded-xl bg-field px-4 py-2 text-sm font-semibold text-white hover:bg-field-deep"
          >
            Повторить
          </button>
        </div>
      )}

      {showEmpty && (
        <div className="rounded-2xl border border-dashed border-line bg-card px-4 py-10 text-center">
          <p className="font-medium">
            {filtersActive ? 'По заданным условиям задачи не найдены' : 'Задач пока нет'}
          </p>
          {filtersActive && (
            <button
              type="button"
              onClick={() => setSearchParams(clearTaskFilters(searchParams), { replace: true })}
              className="mt-4 rounded-xl border border-line bg-white px-4 py-2 text-sm font-medium hover:bg-paper"
            >
              Сбросить фильтры
            </button>
          )}
        </div>
      )}

      {showOutOfRange && (
        <div className="rounded-2xl border border-dashed border-line bg-card px-4 py-10 text-center">
          <p className="font-medium">На этой странице нет задач</p>
          <button
            type="button"
            onClick={() => updatePage(1)}
            className="mt-4 rounded-xl border border-line bg-white px-4 py-2 text-sm font-medium hover:bg-paper"
          >
            К первой странице
          </button>
        </div>
      )}

      {showList && (
        <>
          <ul className="space-y-3 md:hidden">
            {list.items.map((task) => (
              <TaskCard key={task.id} task={task} isManager={isManager} />
            ))}
          </ul>
          <TaskTable items={list.items} isManager={isManager} />
          <Pagination
            page={page}
            pageCount={pageCount}
            pageSize={pageSize}
            rangeFrom={rangeFrom}
            rangeTo={rangeTo}
            total={total}
            fieldErrors={fieldErrors}
            onPage={updatePage}
            onPageSize={(size) => updateParam('page_size', size)}
          />
        </>
      )}
    </section>
  )
}

function FieldError({ id, children }) {
  return (
    <span id={id} className="mt-1 block text-sm text-rose-800">
      {children}
    </span>
  )
}

function ManagerFilters({ query, refs, fieldErrors, onChange }) {
  return (
    <div className="grid grid-cols-1 gap-3 sm:grid-cols-2 md:grid-cols-4">
      <SelectField
        id="filter-status"
        label="Общий статус"
        value={query.status}
        error={fieldErrors.status}
        onChange={(value) => onChange('status', value)}
      >
        <option value="">Все</option>
        {TASK_STATUS_ORDER.map((code) => (
          <option key={code} value={code}>
            {taskStatus(code).label}
          </option>
        ))}
      </SelectField>
      <SelectField
        id="filter-employee"
        label="Исполнитель"
        value={query.employeeId}
        error={fieldErrors.employee_id}
        onChange={(value) => onChange('employee_id', value)}
      >
        <option value="">Все</option>
        {query.employeeId && !refs.workers.some((worker) => String(worker.id) === query.employeeId) && (
          <option value={query.employeeId}>Исполнитель #{query.employeeId}</option>
        )}
        {refs.workers.map((worker) => (
          <option key={worker.id} value={String(worker.id)}>
            {worker.full_name}
          </option>
        ))}
      </SelectField>
      <SelectField
        id="filter-plot"
        label="Участок"
        value={query.plotId}
        error={fieldErrors.plot_id}
        onChange={(value) => onChange('plot_id', value)}
      >
        <option value="">Все</option>
        {query.plotId && !refs.plots.some((plot) => String(plot.id) === query.plotId) && (
          <option value={query.plotId}>Участок #{query.plotId}</option>
        )}
        {refs.plots.map((plot) => (
          <option key={plot.id} value={String(plot.id)}>
            {plot.name}
          </option>
        ))}
      </SelectField>
      <SelectField
        id="filter-work-type"
        label="Тип работ"
        value={query.workTypeId}
        error={fieldErrors.work_type_id}
        onChange={(value) => onChange('work_type_id', value)}
      >
        <option value="">Все</option>
        {query.workTypeId &&
          !refs.workTypes.some((workType) => String(workType.id) === query.workTypeId) && (
            <option value={query.workTypeId}>Тип работ #{query.workTypeId}</option>
          )}
        {refs.workTypes.map((workType) => (
          <option key={workType.id} value={String(workType.id)}>
            {workType.name}
          </option>
        ))}
      </SelectField>
      <div className="sm:col-span-2 md:col-span-4">
        <label className="inline-flex items-center gap-2 text-sm font-medium" htmlFor="filter-overdue">
          <input
            id="filter-overdue"
            type="checkbox"
            checked={query.overdue}
            onChange={(event) => onChange('is_overdue', event.target.checked ? 'true' : '')}
            className="size-4 accent-field"
          />
          Только просроченные
        </label>
        {fieldErrors.is_overdue && <FieldError id="filter-overdue-error">{fieldErrors.is_overdue}</FieldError>}
      </div>
    </div>
  )
}

function WorkerFilters({ query, fieldErrors, periodError, onChange }) {
  return (
    <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
      <SelectField
        id="filter-my-status"
        label="Мой статус"
        value={query.myStatus}
        error={fieldErrors.my_status}
        onChange={(value) => onChange('my_status', value)}
        className="sm:col-span-2"
      >
        <option value="">Все</option>
        {ASSIGNMENT_STATUS_ORDER.map((code) => (
          <option key={code} value={code}>
            {assignmentStatus(code).label}
          </option>
        ))}
      </SelectField>
      <label className="block min-w-0" htmlFor="filter-end-from">
        <span className="mb-1.5 block text-sm font-medium">Срок с</span>
        <input
          id="filter-end-from"
          type="date"
          value={query.plannedEndFrom}
          max={query.plannedEndTo || undefined}
          onChange={(event) => onChange('planned_end_from', event.target.value)}
          aria-invalid={Boolean(fieldErrors.planned_end_from)}
          className={controlClass}
        />
        {fieldErrors.planned_end_from && (
          <FieldError id="filter-end-from-error">{fieldErrors.planned_end_from}</FieldError>
        )}
      </label>
      <label className="block min-w-0" htmlFor="filter-end-to">
        <span className="mb-1.5 block text-sm font-medium">Срок по</span>
        <input
          id="filter-end-to"
          type="date"
          value={query.plannedEndTo}
          min={query.plannedEndFrom || undefined}
          onChange={(event) => onChange('planned_end_to', event.target.value)}
          aria-invalid={Boolean(periodError || fieldErrors.planned_end_to)}
          aria-describedby={periodError ? 'filter-end-to-error' : undefined}
          className={controlClass}
        />
        {(periodError || fieldErrors.planned_end_to) && (
          <FieldError id="filter-end-to-error">{periodError || fieldErrors.planned_end_to}</FieldError>
        )}
      </label>
    </div>
  )
}

function SelectField({ id, label, value, error, onChange, className = '', children }) {
  return (
    <label className={`block min-w-0 ${className}`} htmlFor={id}>
      <span className="mb-1.5 block text-sm font-medium">{label}</span>
      <select
        id={id}
        value={value}
        onChange={(event) => onChange(event.target.value)}
        aria-invalid={Boolean(error)}
        aria-describedby={error ? `${id}-error` : undefined}
        className={controlClass}
      >
        {children}
      </select>
      {error && <FieldError id={`${id}-error`}>{error}</FieldError>}
    </label>
  )
}

function TaskCard({ task, isManager }) {
  return (
    <li
      className={[
        'min-w-0 rounded-2xl border bg-card p-4',
        task.is_overdue ? 'border-rose-300 bg-rose-50' : 'border-line',
      ].join(' ')}
    >
      <h3 className="break-words text-base font-semibold">
        <Link to={`/tasks/${task.id}`} className="hover:text-field-deep hover:underline">
          {task.title}
        </Link>
      </h3>
      <div className="mt-2 flex flex-wrap gap-1.5">
        <StatusBadge code={task.status} />
        {task.is_overdue && <OverdueBadge />}
      </div>
      <dl className="mt-3 grid grid-cols-2 gap-x-3 gap-y-2 text-sm">
        <CardField label="Участок" value={task.plot?.name} />
        <CardField label="Тип работ" value={task.work_type?.name} />
        <CardField
          label="Срок"
          value={`${formatDate(task.planned_start_date)} — ${formatDate(task.planned_end_date)}`}
          wide
        />
        <CardField label="Вид" value={TASK_KINDS[task.kind] ?? task.kind} />
        <CardField
          label="Прогресс"
          value={
            <span aria-label={`Завершено ${task.progress?.completed ?? 0} из ${task.progress?.total ?? 0}`}>
              {progressText(task.progress)}
            </span>
          }
        />
        {!isManager && (
          <CardField
            label="Мой статус"
            value={task.my_status ? <StatusBadge code={task.my_status} scope="assignment" /> : '—'}
          />
        )}
      </dl>
    </li>
  )
}

function CardField({ label, value, wide = false }) {
  return (
    <div className={wide ? 'col-span-2 min-w-0' : 'min-w-0'}>
      <dt className="text-xs text-muted">{label}</dt>
      <dd className="break-words font-medium">{value || '—'}</dd>
    </div>
  )
}

function TaskTable({ items, isManager }) {
  return (
    <div className="hidden overflow-hidden rounded-2xl border border-line bg-card md:block">
      <table className="w-full table-fixed text-sm">
        <caption className="sr-only">Список задач</caption>
        <colgroup>
          <col className={isManager ? 'w-[20%]' : 'w-[18%]'} />
          <col className="w-[12%]" />
          <col className="w-[12%]" />
          <col className={isManager ? 'w-[16%]' : 'w-[14%]'} />
          <col className="w-[12%]" />
          <col className="w-[8%]" />
          <col className={isManager ? 'w-[20%]' : 'w-[12%]'} />
          {!isManager && <col className="w-[12%]" />}
        </colgroup>
        <thead className="bg-paper text-left text-xs text-muted">
          <tr>
            <th className="px-3 py-3 font-medium">Название</th>
            <th className="px-3 py-3 font-medium">Участок</th>
            <th className="px-3 py-3 font-medium">Тип работ</th>
            <th className="px-3 py-3 font-medium">Срок</th>
            <th className="px-3 py-3 font-medium">Вид</th>
            <th className="px-3 py-3 font-medium">Прогресс</th>
            <th className="px-3 py-3 font-medium">Статус</th>
            {!isManager && <th className="px-3 py-3 font-medium">Мой статус</th>}
          </tr>
        </thead>
        <tbody>
          {items.map((task) => (
            <tr key={task.id} className={task.is_overdue ? 'bg-rose-50' : 'bg-card'}>
              <td className="border-t border-line px-3 py-3 align-top font-medium break-words">
                <Link to={`/tasks/${task.id}`} className="hover:text-field-deep hover:underline">
                  {task.title}
                </Link>
              </td>
              <td className="border-t border-line px-3 py-3 align-top break-words">{task.plot?.name ?? '—'}</td>
              <td className="border-t border-line px-3 py-3 align-top break-words">{task.work_type?.name ?? '—'}</td>
              <td className="border-t border-line px-3 py-3 align-top">
                <span className="block">{formatDate(task.planned_start_date)}</span>
                <span className="block text-muted">— {formatDate(task.planned_end_date)}</span>
              </td>
              <td className="border-t border-line px-3 py-3 align-top break-words">
                {TASK_KINDS[task.kind] ?? '—'}
              </td>
              <td className="border-t border-line px-3 py-3 align-top tabular-nums">
                <span aria-label={`Завершено ${task.progress?.completed ?? 0} из ${task.progress?.total ?? 0}`}>
                  {progressText(task.progress)}
                </span>
              </td>
              <td className="border-t border-line px-3 py-3 align-top">
                <div className="flex flex-wrap gap-1.5">
                  <StatusBadge code={task.status} />
                  {task.is_overdue && <OverdueBadge />}
                </div>
              </td>
              {!isManager && (
                <td className="border-t border-line px-3 py-3 align-top">
                  {task.my_status ? <StatusBadge code={task.my_status} scope="assignment" /> : '—'}
                </td>
              )}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  )
}

function Pagination({
  page,
  pageCount,
  pageSize,
  rangeFrom,
  rangeTo,
  total,
  fieldErrors,
  onPage,
  onPageSize,
}) {
  return (
    <nav className="mt-4 flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between" aria-label="Страницы">
      <p className="text-sm text-muted">
        {rangeFrom}–{rangeTo} из {total}
      </p>
      <div className="flex flex-wrap items-center gap-2">
        <label className="flex items-center gap-2 text-sm" htmlFor="page-size">
          <span className="text-muted">На странице</span>
          <select
            id="page-size"
            value={String(pageSize)}
            onChange={(event) => onPageSize(event.target.value)}
            aria-invalid={Boolean(fieldErrors.page_size)}
            className="rounded-xl border border-line bg-white px-2 py-1.5 text-sm outline-none ring-field focus:ring-2"
          >
            {pageSizeOptions(pageSize).map((size) => (
              <option key={size} value={String(size)}>
                {size}
              </option>
            ))}
          </select>
        </label>
        {fieldErrors.page_size && <FieldError id="page-size-error">{fieldErrors.page_size}</FieldError>}
        <button
          type="button"
          onClick={() => onPage(page - 1)}
          disabled={page <= 1}
          className="rounded-xl border border-line bg-white px-3 py-1.5 text-sm hover:bg-paper disabled:cursor-not-allowed disabled:opacity-50"
        >
          Назад
        </button>
        <span className="text-sm tabular-nums">
          Страница {page} из {pageCount}
        </span>
        <button
          type="button"
          onClick={() => onPage(page + 1)}
          disabled={page >= pageCount}
          className="rounded-xl border border-line bg-white px-3 py-1.5 text-sm hover:bg-paper disabled:cursor-not-allowed disabled:opacity-50"
        >
          Вперёд
        </button>
      </div>
      {fieldErrors.page && <FieldError id="page-error">{fieldErrors.page}</FieldError>}
    </nav>
  )
}
