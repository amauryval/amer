import { afterEach, describe, expect, it, vi } from 'vitest'
import { ApiError, getJson } from '@/api/http'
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

    it('gives unreachable when the request does not complete', async () => {
        vi.stubGlobal(
            'fetch',
            vi.fn(() => Promise.reject(new TypeError('Failed to fetch')))
        )

        await expect(getJson('/api/x')).rejects.toEqual(new ApiError(0, 'unreachable'))
    })
})
