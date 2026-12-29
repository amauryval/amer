import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { jsonResponse, makeStatus } from '@/test/fixtures'
import { forgetMaxFileBytes, maxFileBytes } from '@/views/records/fileLimit'

const MB_50 = 50 * 1024 * 1024

const statusWith = (max_bytes: number) => jsonResponse({ ...makeStatus(), files: { max_bytes } })

const serving = (...replies: Response[]) => {
    const mock = vi.fn(() => Promise.resolve(replies.shift() as Response))
    vi.stubGlobal('fetch', mock)
    return mock
}

describe('maxFileBytes', () => {
    beforeEach(() => forgetMaxFileBytes())
    afterEach(() => vi.unstubAllGlobals())

    it('reads the largest file of the status, once', async () => {
        const mock = serving(statusWith(MB_50))

        expect(await maxFileBytes()).toBe(MB_50)
        expect(await maxFileBytes()).toBe(MB_50)
        expect(mock).toHaveBeenCalledTimes(1)
    })

    it('is unknown when the status says nothing of files', async () => {
        serving(jsonResponse(makeStatus()))

        expect(await maxFileBytes()).toBeNull()
    })

    it('is unknown when the read fails, and is read again the next time', async () => {
        const mock = serving(jsonResponse({ code: 'internal' }, 500), statusWith(MB_50))

        expect(await maxFileBytes()).toBeNull()
        expect(await maxFileBytes()).toBe(MB_50)
        expect(mock).toHaveBeenCalledTimes(2)
    })

    it('is read again after it is forgotten', async () => {
        const mock = serving(statusWith(MB_50), statusWith(1024))

        expect(await maxFileBytes()).toBe(MB_50)
        forgetMaxFileBytes()
        expect(await maxFileBytes()).toBe(1024)
        expect(mock).toHaveBeenCalledTimes(2)
    })
})
