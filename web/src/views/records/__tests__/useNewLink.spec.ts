import { flushPromises } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { sendLink, type AmerFile } from '@/api/files'
import { ApiError } from '@/api/http'
import { useNewLink } from '@/views/records/useNewLink'

vi.mock('@/api/files', () => ({ sendLink: vi.fn() }))

type Pending = {
    resolve: (file: AmerFile) => void
    reject: (error: unknown) => void
}

const ACCEPT = ['image/png']
const fileOf = (name: string) => ({ name, type: 'image/png' }) as AmerFile
const refusedOnType = () =>
    new ApiError(400, 'invalid', { problems: [{ path: 'type', code: 'accept', params: {} }] })

describe('useNewLink', () => {
    let pending: Pending[]

    beforeEach(() => {
        pending = []
        vi.mocked(sendLink).mockImplementation(
            () => new Promise<AmerFile>((resolve, reject) => pending.push({ resolve, reject }))
        )
    })

    it.each([
        ['refused', (request: Pending) => request.reject(refusedOnType())],
        ['accepted', (request: Pending) => request.resolve(fileOf('a.png'))]
    ])('ignores an add of before the dialog was opened again, once it is %s', async (_, settle) => {
        const added = vi.fn()
        const link = useNewLink(() => ACCEPT, added)
        link.open()
        link.url.value = 'https://a.test/a.png'
        const first = link.add()
        link.open()
        link.url.value = 'https://b.test/b.png'
        const second = link.add()

        settle(pending[0])
        await flushPromises()

        expect(link.busy.value).toBe(true)
        expect(link.urlErrors.value).toEqual([])
        expect(link.failure.value).toBe('')
        expect(added).not.toHaveBeenCalled()

        pending[1].resolve(fileOf('b.png'))
        await Promise.all([first, second])

        expect(link.busy.value).toBe(false)
        expect(added).toHaveBeenCalledTimes(1)
        expect(added).toHaveBeenCalledWith(fileOf('b.png'))
    })

    it('shows a refusal of the type under the link, and is no longer busy', async () => {
        const link = useNewLink(() => ACCEPT, vi.fn())
        link.open()
        link.url.value = 'https://a.test/a.txt'
        const add = link.add()

        pending[0].reject(refusedOnType())
        await add

        expect(link.urlErrors.value).toHaveLength(1)
        expect(link.busy.value).toBe(false)
    })
})
