import { useEffect, useState } from 'react'
import {
  ArrowLeft,
  BadgeCheck,
  CalendarRange,
  Clock,
  Flag,
  Layers,
  MapPin,
  Play,
  SquarePen,
  UserRound,
  Users,
} from 'lucide-react'
import { Link, useParams } from 'react-router-dom'
import { ApiError, api } from '../api/client'
import { useAuth } from '../auth/AuthContext'
import { OverdueBadge, StatusBadge } from '../components/StatusBadge'
import { Avatar, btnDanger, btnPrimary, btnSecondary, fieldClass, panelClass, ProgressMeter } from '../components/ui'
import { formatDate, formatDateTime, textLength } from '../utils/dates'
import { describeHistoryEvent } from '../utils/history'
import { TASK_KINDS } from '../utils/statuses'

const iconProps = { size: 16, strokeWidth: 1.75 }

function errorText(err, fallback) {
  if (err instanceof ApiError && err.message) return err.message
  return fallback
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
        <h1 className="mb-5 text-xl font-semibold tracking-tight">Задача</h1>
        <p className={`${panelClass} px-4 py-10 text-center text-sm text-slate-500`} role="status">
          Загрузка…
        </p>
      </section>
    )
  }

  if (notFound) {
    return (
      <section>
        <h1 className="mb-5 text-xl font-semibold tracking-tight">Задача</h1>
        <div className={`${panelClass} border-dashed px-4 py-10 text-center`}>
          <p className="font-medium">Задача не найдена</p>
          <Link to="/tasks" className={`${btnSecondary} mt-4`}>
            К списку задач
          </Link>
        </div>
      </section>
    )
  }

  if (!task) {
    return (
      <section>
        <h1 className="mb-5 text-xl font-semibold tracking-tight">Задача</h1>
        <div className="rounded-xl border border-rose-200 bg-rose-50 px-4 py-8 text-center" role="alert">
          <p className="text-sm text-rose-900">{loadError || 'Не удалось загрузить задачу'}</p>
          <button type="button" onClick={() => setRetry((value) => value + 1)} className={`${btnPrimary} mt-4`}>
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
        <Link
          to="/tasks"
          className="inline-flex items-center gap-1.5 text-sm font-medium text-slate-600 hover:text-emerald-800"
        >
          <ArrowLeft size={16} strokeWidth={1.75} aria-hidden="true" />
          К списку задач
        </Link>
      </p>
      <div className="mb-5 flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">
        <div className="min-w-0">
          <h1 className="break-words text-xl font-semibold tracking-tight text-slate-900">{task.title}</h1>
          <div className="mt-2 flex flex-wrap gap-1.5">
            <StatusBadge code={task.status} />
            {task.is_overdue && <OverdueBadge />}
          </div>
        </div>
        {isManager && !finalized && (
          <Link to={`/tasks/${task.id}/edit`} className={`${btnSecondary} w-full sm:w-auto`}>
            <SquarePen {...iconProps} aria-hidden="true" />
            Редактировать
          </Link>
        )}
      </div>

      {actionError && (
        <p className="mb-4 rounded-lg bg-rose-50 px-3 py-2 text-sm text-rose-900" role="alert">
          {actionError}
        </p>
      )}

      <div className="grid grid-cols-1 items-start gap-4 lg:grid-cols-[minmax(0,2fr)_minmax(16rem,20rem)]">
        <div className="min-w-0 space-y-4">
          <article className={`${panelClass} p-4 sm:p-5`}>
            <h2 className="text-base font-semibold text-slate-900">О задаче</h2>
            <p className="mt-3 break-words text-sm leading-relaxed text-slate-700">
              {task.description ? task.description : 'Описание не указано'}
            </p>
            <dl className="mt-4 grid grid-cols-1 gap-3 text-sm sm:grid-cols-2">
              <Info icon={MapPin} label="Участок" value={task.plot?.name} />
              <Info icon={Layers} label="Тип работ" value={task.work_type?.name} />
              <Info
                icon={CalendarRange}
                label="Плановый срок"
                value={
                  <span className="whitespace-nowrap">
                    {formatDate(task.planned_start_date)} — {formatDate(task.planned_end_date)}
                  </span>
                }
              />
              <Info icon={Play} label="Фактическое начало" value={formatDateTime(task.actual_start_at)} />
              <Info icon={Flag} label="Фактическое окончание" value={formatDateTime(task.actual_end_at)} />
              <Info icon={Users} label="Вид" value={TASK_KINDS[task.kind] ?? '—'} />
              <Info icon={UserRound} label="Создал" value={task.created_by?.full_name} />
              <div className="min-w-0 sm:col-span-2">
                <div className="mb-2 flex items-center gap-2 text-xs text-slate-500">
                  <Clock size={16} strokeWidth={1.75} aria-hidden="true" />
                  Прогресс
                </div>
                <ProgressMeter progress={task.progress} wide />
              </div>
            </dl>
            {task.status === 'done' && (
              <div className="mt-4 rounded-lg border border-emerald-200 bg-emerald-50 px-3 py-3 text-sm text-emerald-950">
                <p className="font-medium">Подтверждена {formatDateTime(task.approved_at)}</p>
                <p className="mt-1">Подтвердил: {task.approved_by?.full_name ?? '—'}</p>
              </div>
            )}
            {task.status === 'cancelled' && (
              <div className="mt-4 rounded-lg border border-rose-200 bg-rose-50 px-3 py-3 text-sm text-rose-950">
                <p className="font-medium">Отменена {formatDateTime(task.cancelled_at)}</p>
                <p className="mt-1">Отменил: {task.cancelled_by?.full_name ?? '—'}</p>
                <p className="mt-1 break-words">Причина: {task.cancel_reason || 'не указана'}</p>
              </div>
            )}
          </article>

          <article className={`${panelClass} p-4 sm:p-5`}>
            <h2 className="text-base font-semibold text-slate-900">Исполнители</h2>
            {active.length === 0 ? (
              <p className="mt-3 text-sm text-slate-500">Действующих назначений нет</p>
            ) : (
              <ul className="mt-3 space-y-3">
                {active.map((item) => (
                  <AssignmentCard key={item.id} item={item} />
                ))}
              </ul>
            )}
          </article>

          {isManager && removed.length > 0 && (
            <article className="rounded-xl border border-slate-200/90 bg-white/70 p-4 shadow-sm sm:p-5">
              <h2 className="text-base font-semibold text-slate-900">Снятые исполнители</h2>
              <ul className="mt-3 space-y-3">
                {removed.map((item) => (
                  <li key={item.id} className="min-w-0 rounded-lg border border-slate-200 bg-white/80 p-3">
                    <div className="flex items-start gap-3">
                      <Avatar name={item.employee?.full_name} className="bg-slate-200 text-slate-600" />
                      <div className="min-w-0 flex-1">
                        <div className="flex flex-wrap items-center justify-between gap-2">
                          <p className="break-words font-medium text-slate-900">{item.employee?.full_name ?? '—'}</p>
                          <StatusBadge code={item.status} scope="assignment" />
                        </div>
                        <p className="mt-2 text-sm text-slate-500">Снят {formatDateTime(item.removed_at)}</p>
                        {item.comment && <Comment text={item.comment} muted />}
                      </div>
                    </div>
                  </li>
                ))}
              </ul>
            </article>
          )}

          <article className={`${panelClass} p-4 sm:p-5`}>
            <h2 className="text-base font-semibold text-slate-900">История</h2>
            {history.length === 0 ? (
              <p className="mt-3 text-sm text-slate-500">Событий пока нет</p>
            ) : (
              <ol className="mt-4">
                {history.map((event, index) => {
                  const last = index === history.length - 1
                  return (
                    <li key={event.id} className="relative pl-6">
                      {!last && (
                        <span className="absolute bottom-0 left-[6px] top-3 w-px bg-slate-200" aria-hidden="true" />
                      )}
                      <span
                        className="absolute left-0 top-1 size-3.5 rounded-full border-2 border-emerald-600 bg-white"
                        aria-hidden="true"
                      />
                      <div className={last ? '' : 'pb-5'}>
                        <p className="break-words text-sm text-slate-800">{describeHistoryEvent(event, assignments)}</p>
                        <p className="mt-1 flex flex-wrap items-center gap-x-2 gap-y-1 text-xs">
                          <time className="font-semibold text-slate-900">{formatDateTime(event.created_at)}</time>
                          {event.author?.full_name && (
                            <span className="rounded-md bg-slate-100 px-1.5 py-0.5 font-medium text-slate-600">
                              {event.author.full_name}
                            </span>
                          )}
                        </p>
                      </div>
                    </li>
                  )
                })}
              </ol>
            )}
          </article>
        </div>

        <aside className="min-w-0 space-y-4 lg:sticky lg:top-6 lg:self-start">
          {!isManager && mine && !finalized && (
            <section className={`${panelClass} p-4`}>
              <h2 className="text-base font-semibold text-slate-900">Моя работа</h2>
              <p className="mt-2 flex flex-wrap items-center gap-2 text-sm text-slate-500">
                Ваш статус: {mine.status ? <StatusBadge code={mine.status} scope="assignment" /> : '—'}
              </p>
              {mine.status === 'not_started' && (
                <button
                  type="button"
                  disabled={Boolean(pending)}
                  onClick={() => runAction('start', `/api/tasks/${id}/assignments/start`, {})}
                  className={`${btnPrimary} mt-4 w-full`}
                >
                  <Play {...iconProps} aria-hidden="true" />
                  {pending === 'start' ? 'Сохранение…' : 'Начать работу'}
                </button>
              )}
              {mine.status === 'in_progress' && (
                <form className="mt-4" onSubmit={onComplete} noValidate>
                  <label className="block" htmlFor="assignment-comment">
                    <span className="mb-1.5 block text-sm font-medium text-slate-700">Комментарий</span>
                    <textarea
                      id="assignment-comment"
                      value={comment}
                      onChange={(event) => setComment(event.target.value)}
                      rows={4}
                      disabled={Boolean(pending)}
                      aria-invalid={Boolean(fieldErrors.comment)}
                      aria-describedby="assignment-comment-hint"
                      className={fieldClass}
                    />
                  </label>
                  <p id="assignment-comment-hint" className="mt-1 text-xs text-slate-500">
                    Необязательно, до 1000 символов. Сейчас {textLength(comment.trim())}.
                  </p>
                  {fieldErrors.comment && <p className="mt-1 text-sm text-rose-800">{fieldErrors.comment}</p>}
                  <button type="submit" disabled={Boolean(pending)} className={`${btnPrimary} mt-3 w-full`}>
                    {pending === 'complete' ? 'Сохранение…' : 'Завершить работу'}
                  </button>
                </form>
              )}
              {mine.status === 'completed' && <p className="mt-3 text-sm text-slate-700">Вы завершили свою часть работы.</p>}
            </section>
          )}

          {isManager && !finalized && (
            <section className={`${panelClass} p-4`}>
              <h2 className="text-base font-semibold text-slate-900">Действия</h2>
              {task.status === 'pending_approval' ? (
                <button
                  type="button"
                  disabled={Boolean(pending)}
                  onClick={() => runAction('approve', `/api/tasks/${id}/approve`, {})}
                  className={`${btnPrimary} mt-4 w-full`}
                >
                  <BadgeCheck {...iconProps} aria-hidden="true" />
                  {pending === 'approve' ? 'Сохранение…' : 'Подтвердить'}
                </button>
              ) : (
                <p className="mt-3 text-sm text-slate-500">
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
                  className={`${btnDanger} mt-3 w-full`}
                >
                  Отменить задачу
                </button>
              ) : (
                <form className="mt-3" onSubmit={onCancel} noValidate>
                  <label className="block" htmlFor="cancel-reason">
                    <span className="mb-1.5 block text-sm font-medium text-slate-700">Причина отмены</span>
                    <textarea
                      id="cancel-reason"
                      value={reason}
                      onChange={(event) => setReason(event.target.value)}
                      rows={3}
                      disabled={Boolean(pending)}
                      aria-invalid={Boolean(fieldErrors.reason)}
                      aria-describedby="cancel-reason-hint"
                      className={fieldClass}
                    />
                  </label>
                  <p id="cancel-reason-hint" className="mt-1 text-xs text-slate-500">
                    Необязательно, до 500 символов. Сейчас {textLength(reason.trim())}.
                  </p>
                  {fieldErrors.reason && <p className="mt-1 text-sm text-rose-800">{fieldErrors.reason}</p>}
                  <div className="mt-3 flex flex-col gap-2">
                    <button
                      type="submit"
                      disabled={Boolean(pending)}
                      className="w-full rounded-lg bg-rose-800 px-4 py-2.5 text-sm font-semibold text-white hover:bg-rose-900 disabled:cursor-not-allowed disabled:opacity-60"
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
                      className={`${btnSecondary} w-full`}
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

function Info({ icon: Icon, label, value }) {
  return (
    <div className="flex min-w-0 gap-2.5">
      <span className="mt-0.5 flex size-8 shrink-0 items-center justify-center rounded-lg bg-slate-50 text-slate-500">
        <Icon size={16} strokeWidth={1.75} aria-hidden="true" />
      </span>
      <div className="min-w-0">
        <dt className="text-xs text-slate-500">{label}</dt>
        <dd className="break-words font-medium text-slate-900">{value || '—'}</dd>
      </div>
    </div>
  )
}

function Comment({ text, muted = false }) {
  return (
    <div
      className={[
        'mt-2 break-words rounded-lg border px-3 py-2 text-sm',
        muted ? 'border-slate-200 bg-slate-50 text-slate-600' : 'border-emerald-100 bg-emerald-50/70 text-slate-700',
      ].join(' ')}
    >
      <p className={`text-xs font-medium ${muted ? 'text-slate-500' : 'text-emerald-800'}`}>Комментарий</p>
      <p className="mt-0.5">{text}</p>
    </div>
  )
}

function AssignmentCard({ item }) {
  return (
    <li className="min-w-0 rounded-lg border border-slate-200/90 bg-white p-3 shadow-sm">
      <div className="flex items-start gap-3">
        <Avatar name={item.employee?.full_name} />
        <div className="min-w-0 flex-1">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <p className="break-words font-medium text-slate-900">{item.employee?.full_name ?? '—'}</p>
            <StatusBadge code={item.status} scope="assignment" />
          </div>
          <dl className="mt-2 grid grid-cols-1 gap-2 text-sm sm:grid-cols-2">
            <div>
              <dt className="text-xs text-slate-500">Начал</dt>
              <dd className="text-slate-800">{formatDateTime(item.started_at)}</dd>
            </div>
            <div>
              <dt className="text-xs text-slate-500">Завершил</dt>
              <dd className="text-slate-800">{formatDateTime(item.completed_at)}</dd>
            </div>
          </dl>
          {item.comment && <Comment text={item.comment} />}
        </div>
      </div>
    </li>
  )
}
