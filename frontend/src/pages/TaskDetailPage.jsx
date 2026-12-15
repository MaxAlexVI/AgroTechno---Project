import { useEffect, useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { ApiError, api } from '../api/client'
import { useAuth } from '../auth/AuthContext'
import { OverdueBadge, StatusBadge } from '../components/StatusBadge'
import { formatDate, formatDateTime, textLength } from '../utils/dates'
import { describeHistoryEvent } from '../utils/history'
import { TASK_KINDS } from '../utils/statuses'

const controlClass =
  'w-full min-w-0 rounded-xl border border-line bg-white px-3 py-2 text-sm outline-none ring-field focus:ring-2 disabled:opacity-60'

function errorText(err, fallback) {
  if (err instanceof ApiError && err.message) return err.message
  return fallback
}

function progressText(progress) {
  return `${progress?.completed ?? 0}/${progress?.total ?? 0}`
}

export function TaskDetailPage() {
  const { id } = useParams()
  const { user } = useAuth()
  const isManager = user?.role === 'manager'
  const [task, setTask] = useState(null)
  const [loading, setLoading] = useState(true)
  const [loadError, setLoadError] = useState('')
  const [notFound, setNotFound] = useState(false)
  const [retry, setRetry] = useState(0)
  const [actionError, setActionError] = useState('')
  const [fieldErrors, setFieldErrors] = useState({})
  const [pending, setPending] = useState('')
  const [comment, setComment] = useState('')
  const [cancelOpen, setCancelOpen] = useState(false)
  const [reason, setReason] = useState('')

  useEffect(() => {
    let cancelled = false
    setLoading(true)
    setLoadError('')
    setNotFound(false)
    setTask(null)
    api(`/api/tasks/${id}`)
      .then((data) => {
        if (!cancelled) setTask(data)
      })
      .catch((err) => {
        if (cancelled) return
        if (err instanceof ApiError && err.code === 'not_found') setNotFound(true)
        else setLoadError(errorText(err, 'Не удалось загрузить задачу'))
      })
      .finally(() => {
        if (!cancelled) setLoading(false)
      })
    return () => {
      cancelled = true
    }
  }, [id, retry])

  async function runAction(name, path, body) {
    if (pending) return
    setPending(name)
    setActionError('')
    setFieldErrors({})
    try {
      const data = await api(path, { method: 'POST', body })
      setTask(data)
      if (name === 'complete') setComment('')
      if (name === 'cancel') {
        setCancelOpen(false)
        setReason('')
      }
    } catch (err) {
      if (err instanceof ApiError && err.fields) setFieldErrors(err.fields)
      setActionError(errorText(err, 'Не удалось выполнить действие'))
    } finally {
      setPending('')
    }
  }

  function onComplete(event) {
    event.preventDefault()
    const value = comment.trim()
    if (textLength(value) > 1000) {
      setFieldErrors({ comment: 'Комментарий не должен превышать 1000 символов' })
      setActionError('')
      return
    }
    runAction('complete', `/api/tasks/${id}/assignments/complete`, value ? { comment: value } : {})
  }

  function onCancel(event) {
    event.preventDefault()
    const value = reason.trim()
    if (textLength(value) > 500) {
      setFieldErrors({ reason: 'Причина не должна превышать 500 символов' })
      setActionError('')
      return
    }
    runAction('cancel', `/api/tasks/${id}/cancel`, value ? { reason: value } : {})
  }

  if (loading) {
    return (
      <section>
        <h1 className="mb-5 text-2xl font-semibold tracking-tight">Задача</h1>
        <p className="rounded-2xl border border-line bg-card px-4 py-10 text-center text-muted" role="status">
          Загрузка…
        </p>
      </section>
    )
  }

  if (notFound) {
    return (
      <section>
        <h1 className="mb-5 text-2xl font-semibold tracking-tight">Задача</h1>
        <div className="rounded-2xl border border-dashed border-line bg-card px-4 py-10 text-center">
          <p className="font-medium">Задача не найдена</p>
          <Link to="/tasks" className="mt-4 inline-flex rounded-xl border border-line bg-white px-4 py-2 text-sm font-medium hover:bg-paper">
            К списку задач
          </Link>
        </div>
      </section>
    )
  }

  if (!task) {
    return (
      <section>
        <h1 className="mb-5 text-2xl font-semibold tracking-tight">Задача</h1>
        <div className="rounded-2xl border border-rose-200 bg-rose-50 px-4 py-8 text-center" role="alert">
          <p className="text-sm text-rose-900">{loadError || 'Не удалось загрузить задачу'}</p>
          <button
            type="button"
            onClick={() => setRetry((value) => value + 1)}
            className="mt-4 rounded-xl bg-field px-4 py-2 text-sm font-semibold text-white hover:bg-field-deep"
          >
            Повторить
          </button>
        </div>
      </section>
    )
  }

  const finalized = task.status === 'done' || task.status === 'cancelled'
  const assignments = Array.isArray(task.assignments) ? task.assignments : []
  const active = assignments.filter((item) => item.is_active)
  const removed = assignments.filter((item) => !item.is_active)
  const mine = active.find((item) => item.employee?.id === user?.id)
  const history = Array.isArray(task.history) ? task.history : []

  return (
    <section className="min-w-0">
      <p className="mb-3">
        <Link to="/tasks" className="text-sm font-medium text-field-deep hover:underline">
          ← К списку задач
        </Link>
      </p>
      <div className="mb-5 flex flex-col gap-3 md:flex-row md:items-start md:justify-between">
        <div className="min-w-0">
          <h1 className="break-words text-2xl font-semibold tracking-tight">{task.title}</h1>
          <div className="mt-2 flex flex-wrap gap-1.5">
            <StatusBadge code={task.status} />
            {task.is_overdue && <OverdueBadge />}
          </div>
        </div>
        {isManager && !finalized && (
          <Link
            to={`/tasks/${task.id}/edit`}
            className="inline-flex w-full items-center justify-center rounded-xl border border-line bg-white px-4 py-2.5 text-sm font-semibold hover:bg-paper md:w-auto"
          >
            Редактировать
          </Link>
        )}
      </div>

      {actionError && (
        <p className="mb-4 rounded-xl bg-rose-50 px-3 py-2 text-sm text-rose-900" role="alert">
          {actionError}
        </p>
      )}

      <div className="grid grid-cols-1 gap-4 md:grid-cols-[minmax(0,2fr)_minmax(18rem,1fr)]">
        <div className="min-w-0 space-y-4">
          <article className="rounded-2xl border border-line bg-card p-4 sm:p-5">
            <h2 className="text-lg font-semibold">О задаче</h2>
            <p className="mt-3 break-words text-sm leading-relaxed">
              {task.description ? task.description : 'Описание не указано'}
            </p>
            <dl className="mt-4 grid grid-cols-1 gap-3 text-sm sm:grid-cols-2">
              <Info label="Участок" value={task.plot?.name} />
              <Info label="Тип работ" value={task.work_type?.name} />
              <Info
                label="Плановый срок"
                value={`${formatDate(task.planned_start_date)} — ${formatDate(task.planned_end_date)}`}
              />
              <Info label="Фактическое начало" value={formatDateTime(task.actual_start_at)} />
              <Info label="Фактическое окончание" value={formatDateTime(task.actual_end_at)} />
              <Info label="Вид" value={TASK_KINDS[task.kind] ?? '—'} />
              <Info
                label="Прогресс"
                value={
                  <span aria-label={`Завершено ${task.progress?.completed ?? 0} из ${task.progress?.total ?? 0}`}>
                    {progressText(task.progress)}
                  </span>
                }
              />
              <Info label="Создал" value={task.created_by?.full_name} />
            </dl>
            {task.status === 'done' && (
              <div className="mt-4 rounded-xl bg-emerald-50 px-3 py-3 text-sm text-emerald-950">
                <p className="font-medium">Подтверждена {formatDateTime(task.approved_at)}</p>
                <p className="mt-1">Подтвердил: {task.approved_by?.full_name ?? '—'}</p>
              </div>
            )}
            {task.status === 'cancelled' && (
              <div className="mt-4 rounded-xl bg-rose-50 px-3 py-3 text-sm text-rose-950">
                <p className="font-medium">Отменена {formatDateTime(task.cancelled_at)}</p>
                <p className="mt-1">Отменил: {task.cancelled_by?.full_name ?? '—'}</p>
                <p className="mt-1 break-words">Причина: {task.cancel_reason || 'не указана'}</p>
              </div>
            )}
          </article>

          <article className="rounded-2xl border border-line bg-card p-4 sm:p-5">
            <h2 className="text-lg font-semibold">Исполнители</h2>
            {active.length === 0 ? (
              <p className="mt-3 text-sm text-muted">Действующих назначений нет</p>
            ) : (
              <ul className="mt-3 space-y-3">
                {active.map((item) => (
                  <AssignmentCard key={item.id} item={item} />
                ))}
              </ul>
            )}
          </article>

          {isManager && removed.length > 0 && (
            <article className="rounded-2xl border border-line bg-paper p-4 text-muted sm:p-5">
              <h2 className="text-lg font-semibold text-ink">Снятые исполнители</h2>
              <ul className="mt-3 space-y-3">
                {removed.map((item) => (
                  <li key={item.id} className="min-w-0 rounded-xl border border-line bg-card/70 p-3">
                    <div className="flex flex-wrap items-center justify-between gap-2">
                      <p className="break-words font-medium text-ink">{item.employee?.full_name ?? '—'}</p>
                      <StatusBadge code={item.status} scope="assignment" />
                    </div>
                    <p className="mt-2 text-sm">Снят {formatDateTime(item.removed_at)}</p>
                    {item.comment && <p className="mt-1 break-words text-sm">Комментарий: {item.comment}</p>}
                  </li>
                ))}
              </ul>
            </article>
          )}

          <article className="rounded-2xl border border-line bg-card p-4 sm:p-5">
            <h2 className="text-lg font-semibold">История</h2>
            {history.length === 0 ? (
              <p className="mt-3 text-sm text-muted">Событий пока нет</p>
            ) : (
              <ol className="mt-3 space-y-3">
                {history.map((event) => (
                  <li key={event.id} className="min-w-0 border-t border-line pt-3 first:border-t-0 first:pt-0">
                    <p className="break-words text-sm">{describeHistoryEvent(event, assignments)}</p>
                    <p className="mt-1 text-xs text-muted">
                      {formatDateTime(event.created_at)}
                      {event.author?.full_name ? ` · ${event.author.full_name}` : ''}
                    </p>
                  </li>
                ))}
              </ol>
            )}
          </article>
        </div>

        <aside className="min-w-0 space-y-4">
          {!isManager && mine && !finalized && (
            <section className="rounded-2xl border border-line bg-card p-4">
              <h2 className="text-lg font-semibold">Моя работа</h2>
              <p className="mt-2 text-sm text-muted">
                Ваш статус: {mine.status ? <StatusBadge code={mine.status} scope="assignment" /> : '—'}
              </p>
              {mine.status === 'not_started' && (
                <button
                  type="button"
                  disabled={Boolean(pending)}
                  onClick={() => runAction('start', `/api/tasks/${id}/assignments/start`, {})}
                  className="mt-4 w-full rounded-xl bg-field px-4 py-2.5 text-sm font-semibold text-white hover:bg-field-deep disabled:cursor-not-allowed disabled:opacity-60"
                >
                  {pending === 'start' ? 'Сохранение…' : 'Начать работу'}
                </button>
              )}
              {mine.status === 'in_progress' && (
                <form className="mt-4" onSubmit={onComplete} noValidate>
                  <label className="block" htmlFor="assignment-comment">
                    <span className="mb-1.5 block text-sm font-medium">Комментарий</span>
                    <textarea
                      id="assignment-comment"
                      value={comment}
                      onChange={(event) => setComment(event.target.value)}
                      rows={4}
                      disabled={Boolean(pending)}
                      aria-invalid={Boolean(fieldErrors.comment)}
                      aria-describedby="assignment-comment-hint"
                      className={controlClass}
                    />
                  </label>
                  <p id="assignment-comment-hint" className="mt-1 text-xs text-muted">
                    Необязательно, до 1000 символов. Сейчас {textLength(comment.trim())}.
                  </p>
                  {fieldErrors.comment && <p className="mt-1 text-sm text-rose-800">{fieldErrors.comment}</p>}
                  <button
                    type="submit"
                    disabled={Boolean(pending)}
                    className="mt-3 w-full rounded-xl bg-field px-4 py-2.5 text-sm font-semibold text-white hover:bg-field-deep disabled:cursor-not-allowed disabled:opacity-60"
                  >
                    {pending === 'complete' ? 'Сохранение…' : 'Завершить работу'}
                  </button>
                </form>
              )}
              {mine.status === 'completed' && (
                <p className="mt-3 text-sm">Вы завершили свою часть работы.</p>
              )}
            </section>
          )}

          {isManager && !finalized && (
            <section className="rounded-2xl border border-line bg-card p-4">
              <h2 className="text-lg font-semibold">Действия</h2>
              {task.status === 'pending_approval' ? (
                <button
                  type="button"
                  disabled={Boolean(pending)}
                  onClick={() => runAction('approve', `/api/tasks/${id}/approve`, {})}
                  className="mt-4 w-full rounded-xl bg-field px-4 py-2.5 text-sm font-semibold text-white hover:bg-field-deep disabled:cursor-not-allowed disabled:opacity-60"
                >
                  {pending === 'approve' ? 'Сохранение…' : 'Подтвердить'}
                </button>
              ) : (
                <p className="mt-3 text-sm text-muted">
                  Подтверждение доступно, когда все исполнители завершат работу.
                </p>
              )}
              {!cancelOpen ? (
                <button
                  type="button"
                  disabled={Boolean(pending)}
                  onClick={() => {
                    setCancelOpen(true)
                    setFieldErrors({})
                    setActionError('')
                  }}
                  className="mt-3 w-full rounded-xl border border-rose-300 bg-rose-50 px-4 py-2.5 text-sm font-semibold text-rose-900 hover:bg-rose-100 disabled:cursor-not-allowed disabled:opacity-60"
                >
                  Отменить задачу
                </button>
              ) : (
                <form className="mt-3" onSubmit={onCancel} noValidate>
                  <label className="block" htmlFor="cancel-reason">
                    <span className="mb-1.5 block text-sm font-medium">Причина отмены</span>
                    <textarea
                      id="cancel-reason"
                      value={reason}
                      onChange={(event) => setReason(event.target.value)}
                      rows={3}
                      disabled={Boolean(pending)}
                      aria-invalid={Boolean(fieldErrors.reason)}
                      aria-describedby="cancel-reason-hint"
                      className={controlClass}
                    />
                  </label>
                  <p id="cancel-reason-hint" className="mt-1 text-xs text-muted">
                    Необязательно, до 500 символов. Сейчас {textLength(reason.trim())}.
                  </p>
                  {fieldErrors.reason && <p className="mt-1 text-sm text-rose-800">{fieldErrors.reason}</p>}
                  <div className="mt-3 flex flex-col gap-2">
                    <button
                      type="submit"
                      disabled={Boolean(pending)}
                      className="w-full rounded-xl bg-rose-800 px-4 py-2.5 text-sm font-semibold text-white hover:bg-rose-900 disabled:cursor-not-allowed disabled:opacity-60"
                    >
                      {pending === 'cancel' ? 'Сохранение…' : 'Отменить задачу'}
                    </button>
                    <button
                      type="button"
                      disabled={Boolean(pending)}
                      onClick={() => {
                        setCancelOpen(false)
                        setReason('')
                        setFieldErrors({})
                      }}
                      className="w-full rounded-xl border border-line bg-white px-4 py-2 text-sm hover:bg-paper disabled:opacity-60"
                    >
                      Не отменять
                    </button>
                  </div>
                </form>
              )}
            </section>
          )}
        </aside>
      </div>
    </section>
  )
}

function Info({ label, value }) {
  return (
    <div className="min-w-0">
      <dt className="text-xs text-muted">{label}</dt>
      <dd className="break-words font-medium">{value || '—'}</dd>
    </div>
  )
}

function AssignmentCard({ item }) {
  return (
    <li className="min-w-0 rounded-xl border border-line p-3">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <p className="break-words font-medium">{item.employee?.full_name ?? '—'}</p>
        <StatusBadge code={item.status} scope="assignment" />
      </div>
      <dl className="mt-2 grid grid-cols-1 gap-2 text-sm sm:grid-cols-2">
        <div>
          <dt className="text-xs text-muted">Начал</dt>
          <dd>{formatDateTime(item.started_at)}</dd>
        </div>
        <div>
          <dt className="text-xs text-muted">Завершил</dt>
          <dd>{formatDateTime(item.completed_at)}</dd>
        </div>
      </dl>
      {item.comment && <p className="mt-2 break-words text-sm">Комментарий: {item.comment}</p>}
    </li>
  )
}
