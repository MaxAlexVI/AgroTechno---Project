const MUTATING = new Set(['POST', 'PUT', 'PATCH', 'DELETE'])

let csrfToken = ''
let onUnauthorized = null

export function setCsrfToken(token) {
  csrfToken = typeof token === 'string' ? token : ''
}

export function setUnauthorizedHandler(handler) {
  onUnauthorized = handler
}

export class ApiError extends Error {
  constructor(status, code, message, fields) {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.code = code
    this.fields = fields ?? null
  }
}

function captureCsrf(data) {
  if (data && typeof data === 'object' && typeof data.csrf_token === 'string') {
    csrfToken = data.csrf_token
  }
}

async function readBody(response) {
  const text = await response.text()
  if (!text) return null
  try {
    return JSON.parse(text)
  } catch {
    return null
  }
}

function toApiError(response, body) {
  const payload = body && typeof body === 'object' ? body : {}
  return new ApiError(
    response.status,
    typeof payload.code === 'string' ? payload.code : 'internal_error',
    typeof payload.error === 'string' ? payload.error : 'Внутренняя ошибка сервера',
    payload.fields && typeof payload.fields === 'object' ? payload.fields : null,
  )
}

function redirectUnauthorized() {
  csrfToken = ''
  if (window.location.pathname === '/login') return
  if (onUnauthorized) onUnauthorized()
  else window.location.assign('/login')
}

async function refreshCsrf() {
  const response = await fetch('/api/auth/me', { credentials: 'include' })
  if (response.status === 401) {
    redirectUnauthorized()
    return false
  }
  if (!response.ok) return false
  const data = await readBody(response)
  if (!data || typeof data.csrf_token !== 'string' || data.csrf_token === '') return false
  csrfToken = data.csrf_token
  return true
}

/**
 * Единый запрос к API.
 * body — объект, который будет отправлен как JSON, либо уже готовая строка.
 */
export async function api(path, { method = 'GET', body, headers, signal, _csrfRetried = false } = {}) {
  const verb = method.toUpperCase()
  const requestHeaders = new Headers(headers)
  let payload
  if (body !== undefined) {
    payload = typeof body === 'string' ? body : JSON.stringify(body)
    if (!requestHeaders.has('Content-Type')) {
      requestHeaders.set('Content-Type', 'application/json')
    }
  }
  if (MUTATING.has(verb) && csrfToken) {
    requestHeaders.set('X-CSRF-Token', csrfToken)
  }

  let response
  try {
    response = await fetch(path, {
      method: verb,
      headers: requestHeaders,
      body: payload,
      credentials: 'include',
      signal,
    })
  } catch {
    throw new ApiError(0, 'network_error', 'Не удалось связаться с сервером', null)
  }

  if (response.status === 403 && !_csrfRetried) {
    const errorBody = await readBody(response)
    const error = toApiError(response, errorBody)
    if (error.code === 'csrf_invalid') {
      const refreshed = await refreshCsrf().catch(() => false)
      if (refreshed) {
        return api(path, { method, body, headers, signal, _csrfRetried: true })
      }
    }
    throw error
  }

  if (response.status === 401) {
    const error = toApiError(response, await readBody(response))
    redirectUnauthorized()
    throw error
  }

  const data = await readBody(response)
  if (!response.ok) {
    throw toApiError(response, data)
  }
  captureCsrf(data)
  return data
}
