// The requests shared by the API clients, and the ApiError carrying the code of a failure.
import { addressOf } from './address'
import { isObject, parseExactJson } from './json'

export class ApiError extends Error {
    constructor(
        readonly status: number,
        readonly code: string,
        readonly params: Record<string, unknown> = {},
        // The rank of the write of a batch that failed.
        readonly write?: number
    ) {
        super(`HTTP ${status} ${code}`)
    }
}

export interface Failure {
    code: string
    params: Record<string, unknown>
}

export const toFailure = (error: unknown): Failure =>
    error instanceof ApiError
        ? { code: error.code, params: error.params }
        : { code: 'unknown', params: {} }

// The code of a failed read: what is not told by the server is one it did not answer.
export const readFailure = (error: unknown): string =>
    error instanceof ApiError ? error.code : 'unreachable'

export type AccessLoss = 'unauthenticated' | 'forbidden'

let accessListener: ((loss: AccessLoss) => void) | null = null

export const onAccessLost = (listener: (loss: AccessLoss) => void) => {
    accessListener = listener
    return () => {
        if (accessListener === listener) accessListener = null
    }
}

const reportAccessLoss = ({ status, code }: ApiError) => {
    if (status === 401) accessListener?.('unauthenticated')
    else if (status === 403 && code === 'forbidden') accessListener?.('forbidden')
}

const parsedBody = (text: string): unknown => {
    try {
        return parseExactJson(text)
    } catch {
        return null
    }
}

// A 5xx without a code is not Amer's: a proxy could not reach the server.
const errorOf = (status: number, text: string): ApiError => {
    const body = parsedBody(text)
    if (isObject(body) && typeof body.code === 'string') {
        const params = isObject(body.params) ? body.params : {}
        const write = typeof body.write === 'number' ? body.write : undefined
        return new ApiError(status, body.code, params, write)
    }
    return new ApiError(status, status >= 500 ? 'unreachable' : 'internal')
}

const reported = (status: number, text: string): ApiError => {
    const failure = errorOf(status, text)
    reportAccessLoss(failure)
    return failure
}

const answered = async (url: string, init: RequestInit) => {
    let response: Response
    try {
        response = await fetch(addressOf(url), { credentials: 'same-origin', ...init })
    } catch {
        throw new ApiError(0, 'unreachable')
    }
    if (response.ok) return response
    throw reported(response.status, await response.text().catch(() => ''))
}

const request = async (url: string, init: RequestInit) => {
    const response = await answered(url, init)
    return response.status === 204 ? undefined : parseExactJson(await response.text())
}

// Only the administrator asks for an exact count before downloading a filtered export.
export const countAnswer = async (url: string, signal: AbortSignal) => {
    const response = await answered(url, {
        method: 'HEAD',
        headers: { Prefer: 'count=exact' },
        signal
    })
    const count = response.headers.get('X-Total-Count')
    return count !== null && /^\d+$/.test(count) ? Number(count) : null
}

// Whether an address would answer, nothing being made; a refusal is asked again for its reason, which
// HEAD leaves out.
export const checkAnswer = async (url: string, signal?: AbortSignal): Promise<void> => {
    try {
        await answered(url, { method: 'HEAD', signal })
    } catch (error) {
        if (!(error instanceof ApiError) || error.status === 0) throw error
        const response = await answered(url, { signal })
        await response.body?.cancel()
    }
}

export const getText = async (url: string, signal?: AbortSignal): Promise<string> =>
    (await answered(url, { signal })).text()

export const getJson = <T>(url: string, signal?: AbortSignal): Promise<T> =>
    request(url, { signal })

// A 204 answers nothing: it is asked for as `void`.
export const sendJson = <T = void>(
    method: 'POST' | 'PUT' | 'PATCH' | 'DELETE',
    url: string,
    body?: unknown,
    signal?: AbortSignal
): Promise<T> =>
    request(url, {
        method,
        signal,
        ...(body !== undefined && {
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(body)
        })
    })

interface Sending {
    // The part of the content sent, from 0 to 1.
    onProgress: (part: number) => void
    signal: AbortSignal
}

// fetch tells nothing of what is sent: a content goes by XMLHttpRequest, and fails as above.
export const sendContent = <T>(
    url: string,
    content: Blob,
    { onProgress, signal }: Sending
): Promise<T> =>
    new Promise((resolve, reject) => {
        const stopped = () => new DOMException('The sending was stopped.', 'AbortError')
        if (signal.aborted) return reject(stopped())
        const xhr = new XMLHttpRequest()
        const stop = () => xhr.abort()
        xhr.open('POST', addressOf(url))
        xhr.setRequestHeader('Content-Type', 'application/octet-stream')
        xhr.upload.onprogress = (event) => {
            if (event.lengthComputable) onProgress(event.loaded / event.total)
        }
        xhr.onload = () => {
            if (xhr.status < 200 || xhr.status >= 300) {
                return reject(reported(xhr.status, xhr.responseText))
            }
            try {
                resolve(parseExactJson(xhr.responseText))
            } catch {
                reject(new ApiError(xhr.status, 'internal'))
            }
        }
        xhr.onerror = () => reject(new ApiError(0, 'unreachable'))
        xhr.onabort = () => reject(stopped())
        xhr.onloadend = () => signal.removeEventListener('abort', stop)
        signal.addEventListener('abort', stop)
        xhr.send(content)
    })
