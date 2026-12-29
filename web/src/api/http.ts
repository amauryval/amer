// The requests shared by the API clients, and the ApiError carrying the code of a failure.
import { addressOf } from './address'
import { isObject, parseExactJson } from './json'

export class ApiError extends Error {
    constructor(
        readonly status: number,
        readonly code: string,
        readonly params: Record<string, unknown> = {}
    ) {
        super(`HTTP ${status} ${code}`)
    }
}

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

// A 5xx without a code is not Amer's: a proxy could not reach the server.
const parsedBody = (text: string): unknown => {
    try {
        return parseExactJson(text)
    } catch {
        return null
    }
}

const failureOf = (status: number, text: string): ApiError => {
    const body = parsedBody(text)
    if (isObject(body) && typeof body.code === 'string') {
        const params = isObject(body.params) ? body.params : {}
        return new ApiError(status, body.code, params)
    }
    return new ApiError(status, status >= 500 ? 'unreachable' : 'internal')
}

const reported = (status: number, text: string): ApiError => {
    const failure = failureOf(status, text)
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

export const getText = async (url: string, signal?: AbortSignal): Promise<string> =>
    (await answered(url, { signal })).text()

export const getJson = <T>(url: string, signal?: AbortSignal): Promise<T> =>
    request(url, { signal })

// A 204 answers nothing: it is asked for as `void`.
export const sendJson = <T = void>(
    method: 'POST' | 'PUT' | 'PATCH' | 'DELETE',
    url: string,
    body?: unknown
): Promise<T> =>
    request(url, {
        method,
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
