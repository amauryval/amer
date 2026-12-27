// The requests shared by the API clients, and the ApiError carrying the code of a failure.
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
const failureOf = async (response: Response): Promise<ApiError> => {
    const body: unknown = await response
        .text()
        .then(parseExactJson)
        .catch(() => null)
    if (isObject(body) && typeof body.code === 'string') {
        const params = isObject(body.params) ? body.params : {}
        return new ApiError(response.status, body.code, params)
    }
    return new ApiError(response.status, response.status >= 500 ? 'unreachable' : 'internal')
}

const request = async (url: string, init: RequestInit) => {
    let response: Response
    try {
        response = await fetch(url, { credentials: 'same-origin', ...init })
    } catch {
        throw new ApiError(0, 'unreachable')
    }
    if (response.ok) {
        return response.status === 204 ? undefined : parseExactJson(await response.text())
    }
    const failure = await failureOf(response)
    reportAccessLoss(failure)
    throw failure
}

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
