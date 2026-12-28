import { afterEach, describe, expect, it, vi } from 'vitest'
import { ApiError, onAccessLost, sendContent } from '@/api/http'
import { answer, fail, progress, serveUploads, type FakeRequest } from '@/test/uploads'

describe('sendContent', () => {
    let requests: FakeRequest[]
    let release: (() => void) | undefined

    afterEach(() => {
        release?.()
        release = undefined
        vi.unstubAllGlobals()
    })

    const content = new Blob(['abc'])
    const sending = (signal = new AbortController().signal) => ({
        onProgress: vi.fn(),
        signal
    })

    const send = (options = sending()) => {
        requests = serveUploads()
        const result = sendContent<unknown>('/api/files?name=a.txt', content, options)
        return { result, options, request: requests[0] }
    }

    it('gives the body of a success, sent as the content', async () => {
        const { result, request } = send()
        answer(request, 201, '{"item":{"id":"a"}}')

        await expect(result).resolves.toEqual({ item: { id: 'a' } })
        expect(request.method).toBe('POST')
        expect(request.url).toBe('/api/files?name=a.txt')
        expect(request.headers).toEqual({ 'Content-Type': 'application/octet-stream' })
        expect(request.body).toBe(content)
    })

    it('gives the part sent, from 0 to 1', () => {
        const { options, request } = send()
        progress(request, 1, 4)

        expect(options.onProgress).toHaveBeenCalledWith(0.25)
    })

    it('throws the code and the params of a failure', async () => {
        const { result, request } = send()
        answer(request, 409, '{"code":"conflict","params":{"current":{"id":"a"}}}')

        await expect(result).rejects.toEqual(
            new ApiError(409, 'conflict', { current: { id: 'a' } })
        )
    })

    it('gives unreachable to a 5xx without a code', async () => {
        const { result, request } = send()
        answer(request, 503, '<html>')

        await expect(result).rejects.toEqual(new ApiError(503, 'unreachable'))
    })

    it('gives internal to a success whose body is not JSON', async () => {
        const { result, request } = send()
        answer(request, 201, 'not json')

        await expect(result).rejects.toEqual(new ApiError(201, 'internal'))
    })

    it('tells a 401 as unauthenticated, as fetch does', async () => {
        const listener = vi.fn()
        release = onAccessLost(listener)
        const { result, request } = send()
        answer(request, 401, '{"code":"unauthenticated"}')

        await expect(result).rejects.toEqual(new ApiError(401, 'unauthenticated'))
        expect(listener).toHaveBeenCalledWith('unauthenticated')
    })

    it('tells a 403 forbidden as forbidden, as fetch does', async () => {
        const listener = vi.fn()
        release = onAccessLost(listener)
        const { result, request } = send()
        answer(request, 403, '{"code":"forbidden"}')

        await expect(result).rejects.toEqual(new ApiError(403, 'forbidden'))
        expect(listener).toHaveBeenCalledWith('forbidden')
    })

    it('gives unreachable when the request does not complete', async () => {
        const { result, request } = send()
        fail(request)

        await expect(result).rejects.toEqual(new ApiError(0, 'unreachable'))
    })

    it('stops the request when its signal is aborted, as an AbortError', async () => {
        const controller = new AbortController()
        const { result } = send(sending(controller.signal))
        controller.abort()

        await expect(result).rejects.toMatchObject({ name: 'AbortError' })
    })

    it('does not send at all when its signal is already aborted', async () => {
        const controller = new AbortController()
        controller.abort()
        requests = serveUploads()

        await expect(
            sendContent('/api/files', content, sending(controller.signal))
        ).rejects.toMatchObject({ name: 'AbortError' })
        expect(requests).toHaveLength(0)
    })
})
