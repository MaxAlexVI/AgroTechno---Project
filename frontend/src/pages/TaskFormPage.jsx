import { useEffect, useMemo, useState } from 'react'
import { ArrowLeft, Check } from 'lucide-react'
import { Link, useNavigate, useParams } from 'react-router-dom'
import { ApiError, api } from '../api/client'
import { Avatar, btnPrimary, btnSecondary, fieldClass, panelClass } from '../components/ui'
import { isIsoDate, textLength } from '../utils/dates'

function errorText(err, fallback) {
  if (err instanceof ApiError && err.message) return err.message
  return fallback
}

function emptyForm() {
  return {
    title: '',
    description: '',
    plotId: '',
    workTypeId: '',
    plannedStart: '',
    plannedEnd: '',
    assigneeIds: [],
    version: null,
    removed: [],
  }
}

function formFromTask(task) {
  const assignments = Array.isArray(task?.assignments) ? task.assignments : []
  const removed = assignments
    .filter((item) => !item.is_active && item.employee?.id)
    .map((item) => ({
      id: item.employee.id,
      full_name: item.employee.full_name,
    }))
  return {
    title: task.title ?? '',
    description: task.description ?? '',
    plotId: task.plot?.id ? String(task.plot.id) : '',
    workTypeId: task.work_type?.id ? String(task.work_type.id) : '',
    plannedStart: task.planned_start_date ?? '',
    plannedEnd: task.planned_end_date ?? '',
    assigneeIds: assignments.filter((item) => item.is_active && item.employee?.id).map((item) => item.employee.id),
    version: task.version ?? null,
    removed,
    status: task.status,
  }
}

function validate(form) {
  const fields = {}
  const title = form.title.trim()
  const description = form.description.trim()
  const titleLen = textLength(title)
  if (titleLen < 3 || titleLen > 150) {
    fields.title = 'Название должно содержать от 3 до 150 символов'
  }
  if (textLength(description) > 2000) {
    fields.description = 'Описание не должно превышать 2000 символов'
  }
  if (!form.plotId) fields.plot_id = 'Укажите участок'
  if (!form.workTypeId) fields.work_type_id = 'Укажите тип работы'
  if (!isIsoDate(form.plannedStart)) fields.planned_start_date = 'Укажите дату в формате ГГГГ-ММ-ДД'
  if (!isIsoDate(form.plannedEnd)) fields.planned_end_date = 'Укажите дату в формате ГГГГ-ММ-ДД'
  if (
    isIsoDate(form.plannedStart) &&
    isIsoDate(form.plannedEnd) &&
    form.plannedEnd < form.plannedStart
  ) {
    fields.planned_end_date = 'Дата окончания не может быть раньше даты начала'
  }
  if (form.assigneeIds.length === 0) {
    fields.assignee_ids = 'Выберите хотя бы одного исполнителя'
  }
  return fields
}

export function TaskFormPage() {
  const { id } = useParams()
  const isEdit = Boolean(id)
  const navigate = useNavigate()
  const [refs, setRefs] = useState({ plots: [], workTypes: [], workers: [] })
  const [form, setForm] = useState(emptyForm)
  const [loading, setLoading] = useState(true)
  const [loadError, setLoadError] = useState('')
  const [notFound, setNotFound] = useState(false)
  const [retry, setRetry] = useState(0)
  const [submitting, setSubmitting] = useState(false)
  const [reloading, setReloading] = useState(false)
  const [formError, setFormError] = useState('')
  const [fieldErrors, setFieldErrors] = useState({})
  const [conflict, setConflict] = useState(false)

  useEffect(() => {
    let cancelled = false
    setLoading(true)
    setLoadError('')
    setNotFound(false)
    setConflict(false)
    const taskRequest = isEdit ? api(`/api/tasks/${id}`) : Promise.resolve(null)
    Promise.all([api('/api/references'), taskRequest])
      .then(([references, task]) => {
        if (cancelled) return
        setRefs({
          plots: Array.isArray(references?.plots) ? references.plots : [],
          workTypes: Array.isArray(references?.work_types) ? references.work_types : [],
          workers: Array.isArray(references?.workers) ? references.workers : [],
        })
        setForm(task ? formFromTask(task) : emptyForm())
        setFieldErrors({})
        setFormError('')
      })
      .catch((err) => {
        if (cancelled) return
        if (err instanceof ApiError && err.code === 'not_found') setNotFound(true)
        else setLoadError(errorText(err, 'Не удалось загрузить форму'))
      })
      .finally(() => {
        if (!cancelled) setLoading(false)
      })
    return () => {
      cancelled = true
    }
  }, [id, isEdit, retry])

  const people = useMemo(() => {
    const removedIds = new Set(form.removed.map((item) => item.id))
    const list = refs.workers.map((worker) => ({
      id: worker.id,
      full_name: worker.full_name,
      removed: removedIds.has(worker.id),
    }))
    for (const person of form.removed) {
      if (!list.some((item) => item.id === person.id)) {
        list.push({ id: person.id, full_name: person.full_name, removed: true })
      }
    }
    return list.sort((left, right) => (left.full_name || '').localeCompare(right.full_name || '', 'ru'))
  }, [form.removed, refs.workers])

  function patch(partial) {
    setForm((current) => ({ ...current, ...partial }))
  }

  function toggleAssignee(employeeId) {
    setForm((current) => {
      const exists = current.assigneeIds.includes(employeeId)
      return {
        ...current,
        assigneeIds: exists
          ? current.assigneeIds.filter((value) => value !== employeeId)
          : [...current.assigneeIds, employeeId],
      }
    })
  }

  async function reloadTask() {
    if (!isEdit || reloading) return
    setReloading(true)
    setFormError('')
    try {
      const task = await api(`/api/tasks/${id}`)
      setForm(formFromTask(task))
      setFieldErrors({})
      setConflict(false)
    } catch (err) {
      setFormError(errorText(err, 'Не удалось обновить данные'))
    } finally {
      setReloading(false)
    }
  }

  async function onSubmit(event) {
    event.preventDefault()
    if (submitting || conflict) return
    const nextErrors = validate(form)
    setFieldErrors(nextErrors)
    setFormError('')
    if (Object.keys(nextErrors).length > 0) return

    const body = {
      title: form.title.trim(),
      description: form.description.trim(),
      plot_id: Number(form.plotId),
      work_type_id: Number(form.workTypeId),
      planned_start_date: form.plannedStart,
      planned_end_date: form.plannedEnd,
      assignee_ids: form.assigneeIds.filter((employeeId) => !form.removed.some((person) => person.id === employeeId)),
    }
    setSubmitting(true)
    try {
      const data = isEdit
        ? await api(`/api/tasks/${id}`, { method: 'PUT', body: { ...body, version: form.version } })
        : await api('/api/tasks', { method: 'POST', body })
      navigate(`/tasks/${data.id}`, { replace: true })
    } catch (err) {
      if (err instanceof ApiError && err.code === 'version_conflict') {
        setConflict(true)
        setFormError('')
      } else if (err instanceof ApiError && err.fields && Object.keys(err.fields).length > 0) {
        setFieldErrors(err.fields)
        setFormError(err.message || '')
      } else if (err instanceof ApiError && (err.code === 'assignees_required' || err.code === 'invalid_assignee' || err.code === 'assignee_previously_removed')) {
        setFieldErrors({ assignee_ids: err.message })
        setFormError(err.message)
      } else {
        setFormError(errorText(err, 'Не удалось сохранить задачу'))
      }
    } finally {
      setSubmitting(false)
    }
  }

  if (loading) {
    return (
      <section>
        <h1 className="mb-5 text-xl font-semibold tracking-tight">{isEdit ? 'Редактирование задачи' : 'Новая задача'}</h1>
        <p className={`${panelClass} px-4 py-10 text-center text-sm text-slate-500`} role="status">
          Загрузка…
        </p>
      </section>
    )
  }

  if (notFound) {
    return (
      <section>
        <h1 className="mb-5 text-xl font-semibold tracking-tight">Редактирование задачи</h1>
        <div className={`${panelClass} border-dashed px-4 py-10 text-center`}>
          <p className="font-medium">Задача не найдена</p>
          <Link to="/tasks" className={`${btnSecondary} mt-4`}>
            К списку задач
          </Link>
        </div>
      </section>
    )
  }

  if (loadError && form.title === '' && !isEdit) {
    return <LoadFailed title="Новая задача" message={loadError} onRetry={() => setRetry((value) => value + 1)} />
  }

  if (loadError && isEdit && form.version == null) {
    return <LoadFailed title="Редактирование задачи" message={loadError} onRetry={() => setRetry((value) => value + 1)} />
  }

  const finalized = form.status === 'done' || form.status === 'cancelled'
  const inputClass = (invalid) => `${fieldClass} ${invalid ? 'border-rose-400 bg-rose-50' : ''}`

  return (
    <section className="min-w-0">
      <p className="mb-3">
        <Link
          to={isEdit ? `/tasks/${id}` : '/tasks'}
          className="inline-flex items-center gap-1.5 text-sm font-medium text-slate-600 hover:text-emerald-800"
        >
          <ArrowLeft size={16} strokeWidth={1.75} aria-hidden="true" />
          {isEdit ? 'К карточке задачи' : 'К списку задач'}
        </Link>
      </p>
      <h1 className="mb-5 text-xl font-semibold tracking-tight text-slate-900">
        {isEdit ? 'Редактирование задачи' : 'Новая задача'}
      </h1>

      {finalized ? (
        <div className={`${panelClass} px-4 py-8 text-center`}>
          <p className="font-medium">Подтверждённую или отменённую задачу нельзя редактировать</p>
          <Link to={`/tasks/${id}`} className={`${btnSecondary} mt-4`}>
            Открыть карточку
          </Link>
        </div>
      ) : (
        <form onSubmit={onSubmit} noValidate className={`${panelClass} min-w-0 max-w-3xl p-4 sm:p-5`}>
          {conflict && (
            <div className="mb-4 rounded-lg border border-amber-300 bg-amber-50 px-3 py-3 text-sm text-amber-950" role="alert">
              <p className="font-medium">Задачу уже изменили</p>
              <p className="mt-1">Сохранение с устаревшей версией отклонено. Загрузите актуальные данные и внесите правки ещё раз.</p>
              <button
                type="button"
                onClick={reloadTask}
                disabled={reloading}
                className={`${btnPrimary} mt-3`}
              >
                {reloading ? 'Обновление…' : 'Обновить данные'}
              </button>
            </div>
          )}
          {formError && (
            <p className="mb-4 rounded-lg bg-rose-50 px-3 py-2 text-sm text-rose-900" role="alert">
              {formError}
            </p>
          )}

          <label className="mb-4 block" htmlFor="task-title">
            <span className="mb-1.5 flex items-baseline justify-between gap-3 text-sm font-medium text-slate-700">
              Название
              <span className="text-xs font-normal text-slate-500">{textLength(form.title.trim())}/150</span>
            </span>
            <input
              id="task-title"
              value={form.title}
              onChange={(event) => patch({ title: event.target.value })}
              disabled={submitting || conflict}
              aria-invalid={Boolean(fieldErrors.title)}
              aria-describedby={fieldErrors.title ? 'task-title-error' : undefined}
              className={inputClass(fieldErrors.title)}
            />
            {fieldErrors.title && <FieldError id="task-title-error">{fieldErrors.title}</FieldError>}
          </label>

          <label className="mb-4 block" htmlFor="task-description">
            <span className="mb-1.5 flex items-baseline justify-between gap-3 text-sm font-medium text-slate-700">
              Описание
              <span className="text-xs font-normal text-slate-500">{textLength(form.description.trim())}/2000</span>
            </span>
            <textarea
              id="task-description"
              value={form.description}
              onChange={(event) => patch({ description: event.target.value })}
              rows={5}
              disabled={submitting || conflict}
              aria-invalid={Boolean(fieldErrors.description)}
              aria-describedby={fieldErrors.description ? 'task-description-error' : undefined}
              className={inputClass(fieldErrors.description)}
            />
            {fieldErrors.description && (
              <FieldError id="task-description-error">{fieldErrors.description}</FieldError>
            )}
          </label>

          <div className="mb-4 grid grid-cols-1 gap-3 sm:grid-cols-2">
            <SelectField
              id="task-plot"
              label="Участок"
              value={form.plotId}
              error={fieldErrors.plot_id}
              disabled={submitting || conflict}
              onChange={(plotId) => patch({ plotId })}
            >
              <option value="">Выберите участок</option>
              {form.plotId && !refs.plots.some((plot) => String(plot.id) === form.plotId) && (
                <option value={form.plotId}>Участок #{form.plotId}</option>
              )}
              {refs.plots.map((plot) => (
                <option key={plot.id} value={String(plot.id)}>
                  {plot.name}
                </option>
              ))}
            </SelectField>
            <SelectField
              id="task-work-type"
              label="Тип работ"
              value={form.workTypeId}
              error={fieldErrors.work_type_id}
              disabled={submitting || conflict}
              onChange={(workTypeId) => patch({ workTypeId })}
            >
              <option value="">Выберите тип работ</option>
              {form.workTypeId && !refs.workTypes.some((item) => String(item.id) === form.workTypeId) && (
                <option value={form.workTypeId}>Тип работ #{form.workTypeId}</option>
              )}
              {refs.workTypes.map((item) => (
                <option key={item.id} value={String(item.id)}>
                  {item.name}
                </option>
              ))}
            </SelectField>
            <label className="block min-w-0" htmlFor="task-start">
              <span className="mb-1.5 block text-sm font-medium text-slate-700">Плановое начало</span>
              <input
                id="task-start"
                type="date"
                value={form.plannedStart}
                max={form.plannedEnd || undefined}
                onChange={(event) => patch({ plannedStart: event.target.value })}
                disabled={submitting || conflict}
                aria-invalid={Boolean(fieldErrors.planned_start_date)}
                className={inputClass(fieldErrors.planned_start_date)}
              />
              {fieldErrors.planned_start_date && (
                <FieldError id="task-start-error">{fieldErrors.planned_start_date}</FieldError>
              )}
            </label>
            <label className="block min-w-0" htmlFor="task-end">
              <span className="mb-1.5 block text-sm font-medium text-slate-700">Плановое окончание</span>
              <input
                id="task-end"
                type="date"
                value={form.plannedEnd}
                min={form.plannedStart || undefined}
                onChange={(event) => patch({ plannedEnd: event.target.value })}
                disabled={submitting || conflict}
                aria-invalid={Boolean(fieldErrors.planned_end_date)}
                className={inputClass(fieldErrors.planned_end_date)}
              />
              {fieldErrors.planned_end_date && (
                <FieldError id="task-end-error">{fieldErrors.planned_end_date}</FieldError>
              )}
            </label>
          </div>

          <fieldset className="min-w-0" disabled={submitting || conflict}>
            <legend className="mb-2 text-sm font-medium text-slate-700">Исполнители</legend>
            <div
              className={[
                'grid grid-cols-1 gap-2 sm:grid-cols-2',
                fieldErrors.assignee_ids ? 'rounded-lg ring-1 ring-rose-300' : '',
              ].join(' ')}
            >
              {people.length === 0 && <p className="text-sm text-slate-500 sm:col-span-2">Список работников пуст</p>}
              {people.map((person) => {
                const selected = !person.removed && form.assigneeIds.includes(person.id)
                return (
                  <label
                    key={person.id}
                    className={[
                      'flex min-w-0 items-start gap-3 rounded-lg border px-3 py-2.5 text-sm transition-colors',
                      person.removed
                        ? 'cursor-not-allowed border-slate-200 bg-slate-50 text-slate-400'
                        : selected
                          ? 'cursor-pointer border-emerald-700 bg-emerald-50'
                          : 'cursor-pointer border-slate-200 bg-white hover:border-slate-300 hover:bg-slate-50',
                    ].join(' ')}
                  >
                    <input
                      type="checkbox"
                      className="sr-only"
                      checked={selected}
                      disabled={person.removed}
                      onChange={() => toggleAssignee(person.id)}
                    />
                    <Avatar
                      name={person.full_name}
                      className={person.removed ? 'bg-slate-200 text-slate-500' : ''}
                    />
                    <span className="min-w-0 flex-1">
                      <span className={`block break-words font-medium ${person.removed ? 'text-slate-500' : 'text-slate-900'}`}>
                        {person.full_name}
                      </span>
                      {person.removed && (
                        <span className="mt-0.5 block text-xs text-slate-500">
                          Ранее снят с задачи (повторное назначение запрещено)
                        </span>
                      )}
                    </span>
                    <span
                      className={[
                        'mt-0.5 flex size-5 shrink-0 items-center justify-center rounded-md border',
                        person.removed
                          ? 'border-slate-200 bg-slate-100 text-transparent'
                          : selected
                            ? 'border-emerald-700 bg-emerald-700 text-white'
                            : 'border-slate-300 bg-white text-transparent',
                      ].join(' ')}
                      aria-hidden="true"
                    >
                      <Check size={14} strokeWidth={2.25} />
                    </span>
                  </label>
                )
              })}
            </div>
            {fieldErrors.assignee_ids && <FieldError id="task-assignees-error">{fieldErrors.assignee_ids}</FieldError>}
          </fieldset>

          {fieldErrors.version && <FieldError id="task-version-error">{fieldErrors.version}</FieldError>}

          <div className="mt-5 flex flex-col gap-2 sm:flex-row">
            <button type="submit" disabled={submitting || conflict || reloading} className={btnPrimary}>
              {submitting ? 'Сохранение…' : isEdit ? 'Сохранить' : 'Создать задачу'}
            </button>
            <Link to={isEdit ? `/tasks/${id}` : '/tasks'} className={btnSecondary}>
              Отмена
            </Link>
          </div>
        </form>
      )}
    </section>
  )
}

function LoadFailed({ title, message, onRetry }) {
  return (
    <section>
      <h1 className="mb-5 text-xl font-semibold tracking-tight">{title}</h1>
      <div className="rounded-xl border border-rose-200 bg-rose-50 px-4 py-8 text-center" role="alert">
        <p className="text-sm text-rose-900">{message}</p>
        <button type="button" onClick={onRetry} className={btnPrimary}>
          Повторить
        </button>
      </div>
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

function SelectField({ id, label, value, error, disabled, onChange, children }) {
  return (
    <label className="block min-w-0" htmlFor={id}>
      <span className="mb-1.5 block text-sm font-medium text-slate-700">{label}</span>
      <select
        id={id}
        value={value}
        disabled={disabled}
        onChange={(event) => onChange(event.target.value)}
        aria-invalid={Boolean(error)}
        aria-describedby={error ? `${id}-error` : undefined}
        className={`${fieldClass} ${error ? 'border-rose-400 bg-rose-50' : ''}`}
      >
        {children}
      </select>
      {error && <FieldError id={`${id}-error`}>{error}</FieldError>}
    </label>
  )
}
