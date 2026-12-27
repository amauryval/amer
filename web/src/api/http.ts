// The GET shared by the API clients, and the ApiError carrying the code of a failure.

export class ApiError extends Error {
    constructor(
        readonly status: number,
        readonly code: string
    ) {
        super(`HTTP ${status} ${code}`)
    }
}

const hasCode = (body: unknown): body is { code: string } =>
    typeof body === 'object' && body !== null && 'code' in body && typeof body.code === 'string'

// A 5xx without a code is not Amer's: a proxy could not reach the server.
const codeOf = async (response: Response): Promise<string> => {
    const body: unknown = await response.json().catch(() => null)
    if (hasCode(body)) return body.code
    return response.status >= 500 ? 'unreachable' : 'internal'
}

const request = async (url: string, signal?: AbortSignal): Promise<Response> => {
    try {
        return await fetch(url, { credentials: 'same-origin', signal })
    } catch {
        throw new ApiError(0, 'unreachable')
    }
}

export const getJson = async <T>(url: string, signal?: AbortSignal): Promise<T> => {
    const response = await request(url, signal)
    if (!response.ok) throw new ApiError(response.status, await codeOf(response))
    return response.json()
}
