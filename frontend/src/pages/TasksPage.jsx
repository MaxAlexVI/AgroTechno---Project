import { useEffect, useMemo, useState } from 'react'
import { ClipboardList, Plus, RotateCcw, SearchX } from 'lucide-react'
import { Link, useNavigate, useSearchParams } from 'react-router-dom'
import { ApiError, api } from '../api/client'
import { useAuth } from '../auth/AuthContext'
import { OverdueBadge, StatusBadge } from '../components/StatusBadge'
import { btnPrimary, btnSecondary, fieldClass, panelClass, ProgressMeter } from '../components/ui'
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

const iconProps = { size: 16, strokeWidth: 1.75 }

function errorText(err) {
  if (err instanceof ApiError && err.message) return err.message
  return 'Не удалось загрузить задачи'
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

  function resetFilters() {
    setSearchParams(clearTaskFilters(searchParams), { replace: true })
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
      <div className="mb-4 flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <h1 className="text-xl font-semibold tracking-tight text-slate-900">Задачи</h1>
          <p className="mt-0.5 text-sm text-slate-500">
            {isManager ? 'Все полевые работы' : 'Назначенные вам работы'}
          </p>
        </div>
        {isManager && (
          <Link to="/tasks/new" className={`${btnPrimary} w-full sm:w-auto`}>
            <Plus {...iconProps} aria-hidden="true" />
            Создать задачу
          </Link>
        )}
      </div>

      <form
        className={`${panelClass} mb-3 p-2.5 sm:p-3`}
        aria-label="Фильтры"
        onSubmit={(event) => event.preventDefault()}
      >
        {refsError && (
          <p className="mb-2 rounded-lg bg-rose-50 px-3 py-2 text-sm text-rose-900" role="alert">
            {refsError}
          </p>
        )}

        {isManager ? (
          <ManagerFilters
            query={query}
            refs={refs}
            fieldErrors={fieldErrors}
            filtersActive={filtersActive}
            onChange={updateParam}
            onReset={resetFilters}
          />
        ) : (
          <WorkerFilters
            query={query}
            fieldErrors={fieldErrors}
            periodError={periodError}
            filtersActive={filtersActive}
            onChange={updateParam}
            onReset={resetFilters}
          />
        )}
      </form>

      {loading && (
        <p className={`${panelClass} px-4 py-10 text-center text-sm text-slate-500`} role="status">
          Загрузка…
        </p>
      )}

      {!loading && loadError && (
        <div className="rounded-xl border border-rose-200 bg-rose-50 px-4 py-8 text-center" role="alert">
          <p className="text-sm text-rose-900">{loadError}</p>
          <button type="button" onClick={() => setRetry((value) => value + 1)} className={`${btnPrimary} mt-4`}>
            Повторить
          </button>
        </div>
      )}

      {showEmpty && <EmptyState filtersActive={filtersActive} isManager={isManager} onReset={resetFilters} />}

      {showOutOfRange && (
        <div className={`${panelClass} border-dashed px-4 py-10 text-center`}>
          <p className="font-medium text-slate-900">На этой странице нет задач</p>
          <button type="button" onClick={() => updatePage(1)} className={`${btnSecondary} mt-4`}>
            К первой странице
          </button>
        </div>
      )}

      {showList && (
        <>
          {/* Карточки до 1366px (breakpoint md), таблица начиная с 1366px. */}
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
    <span id={id} className="mt-1 block text-xs text-rose-800">
      {children}
    </span>
  )
}

function ResetFiltersButton({ onReset, className = '' }) {
  return (
    <button type="button" onClick={onReset} className={`${btnSecondary} h-[34px] px-2.5 ${className}`}>
      <RotateCcw {...iconProps} aria-hidden="true" />
      Сбросить
    </button>
  )
}

function ManagerFilters({ query, refs, fieldErrors, filtersActive, onChange, onReset }) {
  return (
    <div className="grid grid-cols-2 items-end gap-2 sm:grid-cols-3 lg:grid-cols-4">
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
      <SortFields query={query} fieldErrors={fieldErrors} onChange={onChange} />
      <div className="col-span-2 min-w-0 sm:col-span-1">
        <span className="mb-1 block text-xs font-medium text-slate-500">Просрочка</span>
        <label
          className="flex min-h-[34px] min-w-0 items-center gap-2 rounded-lg border border-slate-200 bg-white px-2.5 py-1.5 text-sm leading-tight text-slate-800"
          htmlFor="filter-overdue"
        >
          <input
            id="filter-overdue"
            type="checkbox"
            checked={query.overdue}
            onChange={(event) => onChange('is_overdue', event.target.checked ? 'true' : '')}
            className="size-4 shrink-0 accent-emerald-700"
          />
          <span>Только просроченные</span>
        </label>
        {fieldErrors.is_overdue && <FieldError id="filter-overdue-error">{fieldErrors.is_overdue}</FieldError>}
      </div>
      {filtersActive && (
        <div className="col-span-2 flex items-end sm:col-span-1">
          <ResetFiltersButton onReset={onReset} className="w-full sm:w-auto" />
        </div>
      )}
    </div>
  )
}

function WorkerFilters({ query, fieldErrors, periodError, filtersActive, onChange, onReset }) {
  return (
    <div className="grid grid-cols-2 items-end gap-2 sm:grid-cols-3">
      <SelectField
        id="filter-my-status"
        label="Мой статус"
        value={query.myStatus}
        error={fieldErrors.my_status}
        onChange={(value) => onChange('my_status', value)}
      >
        <option value="">Все</option>
        {ASSIGNMENT_STATUS_ORDER.map((code) => (
          <option key={code} value={code}>
            {assignmentStatus(code).label}
          </option>
        ))}
      </SelectField>
      <label className="block min-w-0" htmlFor="filter-end-from">
        <span className="mb-1 block text-xs font-medium text-slate-500">Срок с</span>
        <input
          id="filter-end-from"
          type="date"
          value={query.plannedEndFrom}
          max={query.plannedEndTo || undefined}
          onChange={(event) => onChange('planned_end_from', event.target.value)}
          aria-invalid={Boolean(fieldErrors.planned_end_from)}
          className={fieldClass}
        />
        {fieldErrors.planned_end_from && (
          <FieldError id="filter-end-from-error">{fieldErrors.planned_end_from}</FieldError>
        )}
      </label>
      <label className="block min-w-0" htmlFor="filter-end-to">
        <span className="mb-1 block text-xs font-medium text-slate-500">Срок по</span>
        <input
          id="filter-end-to"
          type="date"
          value={query.plannedEndTo}
          min={query.plannedEndFrom || undefined}
          onChange={(event) => onChange('planned_end_to', event.target.value)}
          aria-invalid={Boolean(periodError || fieldErrors.planned_end_to)}
          aria-describedby={periodError ? 'filter-end-to-error' : undefined}
          className={fieldClass}
        />
        {(periodError || fieldErrors.planned_end_to) && (
          <FieldError id="filter-end-to-error">{periodError || fieldErrors.planned_end_to}</FieldError>
        )}
      </label>
      <SortFields query={query} fieldErrors={fieldErrors} onChange={onChange} />
      {filtersActive && (
        <div className="col-span-2 flex items-end sm:col-span-1">
          <ResetFiltersButton onReset={onReset} className="w-full sm:w-auto" />
        </div>
      )}
    </div>
  )
}

function SortFields({ query, fieldErrors, onChange }) {
  return (
    <>
      <label className="block min-w-0" htmlFor="filter-sort">
        <span className="mb-1 block text-xs font-medium text-slate-500">Сортировка</span>
        <select
          id="filter-sort"
          value={query.sort}
          onChange={(event) => onChange('sort', event.target.value)}
          className={fieldClass}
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
        <span className="mb-1 block text-xs font-medium text-slate-500">Направление</span>
        <select
          id="filter-order"
          value={query.order}
          onChange={(event) => onChange('order', event.target.value)}
          className={fieldClass}
        >
          <option value="asc">По возрастанию</option>
          <option value="desc">По убыванию</option>
        </select>
        {fieldErrors.order && <FieldError id="filter-order-error">{fieldErrors.order}</FieldError>}
      </label>
    </>
  )
}

function SelectField({ id, label, value, error, onChange, children }) {
  return (
    <label className="block min-w-0" htmlFor={id}>
      <span className="mb-1 block text-xs font-medium text-slate-500">{label}</span>
      <select
        id={id}
        value={value}
        onChange={(event) => onChange(event.target.value)}
        aria-invalid={Boolean(error)}
        aria-describedby={error ? `${id}-error` : undefined}
        className={fieldClass}
      >
        {children}
      </select>
      {error && <FieldError id={`${id}-error`}>{error}</FieldError>}
    </label>
  )
}

function EmptyState({ filtersActive, isManager, onReset }) {
  return (
    <div className={`${panelClass} border-dashed px-4 py-12 text-center`}>
      <div className="mx-auto flex size-12 items-center justify-center rounded-full bg-emerald-50 text-emerald-700">
        {filtersActive ? (
          <SearchX size={18} strokeWidth={1.75} aria-hidden="true" />
        ) : (
          <ClipboardList size={18} strokeWidth={1.75} aria-hidden="true" />
        )}
      </div>
      <h2 className="mt-4 text-base font-semibold text-slate-900">
        {filtersActive ? 'По заданным условиям задачи не найдены' : 'Задач пока нет'}
      </h2>
      <p className="mx-auto mt-1 max-w-sm text-sm text-slate-500">
        {filtersActive
          ? 'Измените фильтры или сбросьте их, чтобы увидеть полный список.'
          : isManager
            ? 'Создайте задачу и назначьте исполнителей на полевые работы.'
            : 'Когда вам назначат работу, она появится в этом списке.'}
      </p>
      {filtersActive ? (
        <button type="button" onClick={onReset} className={`${btnSecondary} mt-4`}>
          <RotateCcw {...iconProps} aria-hidden="true" />
          Сбросить
        </button>
      ) : (
        isManager && (
          <Link to="/tasks/new" className={`${btnPrimary} mt-4`}>
            <Plus {...iconProps} aria-hidden="true" />
            Создать задачу
          </Link>
        )
      )}
    </div>
  )
}

function TaskCard({ task, isManager }) {
  const period = `${formatDate(task.planned_start_date)} — ${formatDate(task.planned_end_date)}`
  return (
    <li
      className={[
        'min-w-0 rounded-xl border p-4 shadow-sm',
        task.is_overdue ? 'border-rose-200 bg-rose-50/80' : 'border-slate-200/90 bg-white',
      ].join(' ')}
    >
      <h3 className="break-words text-base font-semibold text-slate-900">
        <Link to={`/tasks/${task.id}`} className="hover:text-emerald-800 hover:underline">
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
        <CardField label="Срок" value={<span className="whitespace-nowrap">{period}</span>} wide />
        <CardField label="Вид" value={TASK_KINDS[task.kind] ?? task.kind} />
        <CardField label="Прогресс" value={<ProgressMeter progress={task.progress} />} />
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
      <dt className="text-xs text-slate-500">{label}</dt>
      <dd className="break-words font-medium text-slate-900">{value || '—'}</dd>
    </div>
  )
}

function TaskTable({ items, isManager }) {
  const navigate = useNavigate()
  return (
    <div className={`${panelClass} hidden overflow-hidden md:block`}>
      <table className="w-full table-fixed text-sm">
        <caption className="sr-only">Список задач</caption>
        <colgroup>
          <col className={isManager ? 'w-[16%]' : 'w-[13%]'} />
          <col className="w-[11%]" />
          <col className="w-[11%]" />
          <col className={isManager ? 'w-[20%]' : 'w-[18%]'} />
          <col className="w-[13%]" />
          <col className="w-[13%]" />
          <col className={isManager ? 'w-[16%]' : 'w-[12%]'} />
          {!isManager && <col className="w-[9%]" />}
        </colgroup>
        <thead className="bg-slate-50 text-left text-xs text-slate-500">
          <tr>
            <th className="px-3 py-2.5 font-medium">Название</th>
            <th className="px-3 py-2.5 font-medium">Участок</th>
            <th className="px-3 py-2.5 font-medium">Тип работ</th>
            <th className="px-3 py-2.5 font-medium">Срок</th>
            <th className="px-3 py-2.5 font-medium">Вид</th>
            <th className="px-3 py-2.5 font-medium">Прогресс</th>
            <th className="px-3 py-2.5 font-medium">Статус</th>
            {!isManager && <th className="px-3 py-2.5 font-medium">Мой статус</th>}
          </tr>
        </thead>
        <tbody>
          {items.map((task) => (
            <tr
              key={task.id}
              onClick={() => navigate(`/tasks/${task.id}`)}
              className={[
                'cursor-pointer transition-colors',
                task.is_overdue ? 'bg-rose-50/70 hover:bg-rose-50' : 'bg-white hover:bg-slate-50',
              ].join(' ')}
            >
              <td className="border-t border-slate-100 px-3 py-3 align-middle font-medium break-words">
                <Link
                  to={`/tasks/${task.id}`}
                  className="text-slate-900 hover:text-emerald-800 hover:underline"
                  onClick={(event) => event.stopPropagation()}
                >
                  {task.title}
                </Link>
              </td>
              <td className="border-t border-slate-100 px-3 py-3 align-middle break-words text-slate-700">
                {task.plot?.name ?? '—'}
              </td>
              <td className="border-t border-slate-100 px-3 py-3 align-middle break-words text-slate-700">
                {task.work_type?.name ?? '—'}
              </td>
              <td className="border-t border-slate-100 px-2 py-3 align-middle text-[13px] tabular-nums whitespace-nowrap text-slate-700">
                {formatDate(task.planned_start_date)} — {formatDate(task.planned_end_date)}
              </td>
              <td className="border-t border-slate-100 px-3 py-3 align-middle whitespace-nowrap text-slate-700">
                {TASK_KINDS[task.kind] ?? '—'}
              </td>
              <td className="border-t border-slate-100 px-3 py-3 align-middle">
                <ProgressMeter progress={task.progress} />
              </td>
              <td className="border-t border-slate-100 px-3 py-3 align-middle">
                <div className="flex flex-wrap gap-1.5">
                  <StatusBadge code={task.status} />
                  {task.is_overdue && <OverdueBadge />}
                </div>
              </td>
              {!isManager && (
                <td className="border-t border-slate-100 px-3 py-3 align-middle">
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
      <p className="text-sm text-slate-500">
        {rangeFrom}–{rangeTo} из {total}
      </p>
      <div className="flex flex-wrap items-center gap-2">
        <label className="flex items-center gap-2 text-sm" htmlFor="page-size">
          <span className="text-slate-500">На странице</span>
          <select
            id="page-size"
            value={String(pageSize)}
            onChange={(event) => onPageSize(event.target.value)}
            aria-invalid={Boolean(fieldErrors.page_size)}
            className="rounded-lg border border-slate-200 bg-white px-2 py-1.5 text-sm outline-none focus:border-emerald-700 focus:ring-2 focus:ring-emerald-700/20"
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
          className={btnSecondary}
        >
          Назад
        </button>
        <span className="text-sm tabular-nums text-slate-700">
          Страница {page} из {pageCount}
        </span>
        <button
          type="button"
          onClick={() => onPage(page + 1)}
          disabled={page >= pageCount}
          className={btnSecondary}
        >
          Вперёд
        </button>
      </div>
      {fieldErrors.page && <FieldError id="page-error">{fieldErrors.page}</FieldError>}
    </nav>
  )
}
