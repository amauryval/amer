import { afterEach, describe, expect, it, vi } from 'vitest'
import { ApiError, getJson, onAccessLost } from '@/api/http'
import { jsonResponse } from '@/test/fixtures'

const serve = (response: Response) =>
    vi.stubGlobal(
        'fetch',
        vi.fn(() => Promise.resolve(response))
    )

describe('getJson', () => {
    afterEach(() => {
        vi.unstubAllGlobals()
    })

    it('gives the body of a success', async () => {
        serve(jsonResponse({ a: 1 }))

        await expect(getJson('/api/x')).resolves.toEqual({ a: 1 })
    })

    it.each([
        [500, 'internal'],
        [503, 'unavailable'],
        [403, 'host_refused']
    ])('throws the status and the code of a %i response', async (status, code) => {
        serve(jsonResponse({ code }, status))

        await expect(getJson('/api/x')).rejects.toEqual(new ApiError(status, code))
    })

    it('gives unreachable to a 5xx without a code', async () => {
        serve(new Response('<html>', { status: 502 }))

        await expect(getJson('/api/x')).rejects.toEqual(new ApiError(502, 'unreachable'))
    })

    it('gives internal to a 4xx without a code', async () => {
        serve(jsonResponse({ message: 'nope' }, 404))

        await expect(getJson('/api/x')).rejects.toEqual(new ApiError(404, 'internal'))
    })

    it('gives the write of a batch that failed', async () => {
        serve(jsonResponse({ code: 'conflict', write: 1 }, 409))

        await expect(getJson('/api/x')).rejects.toMatchObject({ code: 'conflict', write: 1 })
    })

    it.each([
        ['no write', { code: 'conflict' }],
        ['a write that is not a number', { code: 'conflict', write: '1' }]
    ])('gives no write to a failure with %s', async (_name, body) => {
        serve(jsonResponse(body, 409))

        const failure = await getJson('/api/x').catch((error: unknown) => error)

        expect(failure).toBeInstanceOf(ApiError)
        expect((failure as ApiError).write).toBeUndefined()
    })

    it('gives unreachable when the request does not complete', async () => {
        vi.stubGlobal(
            'fetch',
            vi.fn(() => Promise.reject(new TypeError('Failed to fetch')))
        )

        await expect(getJson('/api/x')).rejects.toEqual(new ApiError(0, 'unreachable'))
    })
})

describe('onAccessLost', () => {
    let release: (() => void) | undefined

    const listen = () => {
        const listener = vi.fn()
        release = onAccessLost(listener)
        return listener
    }

    afterEach(() => {
        release?.()
        release = undefined
        vi.unstubAllGlobals()
    })

    it('tells a 401 as unauthenticated, getJson still rejecting with the failure', async () => {
        const listener = listen()
        serve(jsonResponse({ code: 'unauthenticated' }, 401))

        await expect(getJson('/api/x')).rejects.toEqual(new ApiError(401, 'unauthenticated'))
        expect(listener).toHaveBeenCalledWith('unauthenticated')
    })

    it('tells a 403 with the code forbidden as forbidden, getJson still rejecting', async () => {
        const listener = listen()
        serve(jsonResponse({ code: 'forbidden' }, 403))

        await expect(getJson('/api/x')).rejects.toEqual(new ApiError(403, 'forbidden'))
        expect(listener).toHaveBeenCalledWith('forbidden')
    })

    it.each([
        [403, 'host_refused'],
        [503, 'unavailable'],
        [500, 'internal']
    ])('tells nothing of a %i %s', async (status, code) => {
        const listener = listen()
        serve(jsonResponse({ code }, status))

        await expect(getJson('/api/x')).rejects.toEqual(new ApiError(status, code))
        expect(listener).not.toHaveBeenCalled()
    })

    it('tells nothing once released', async () => {
        const listener = listen()
        release?.()
        serve(jsonResponse({ code: 'unauthenticated' }, 401))

        await expect(getJson('/api/x')).rejects.toEqual(new ApiError(401, 'unauthenticated'))
        expect(listener).not.toHaveBeenCalled()
    })
})
