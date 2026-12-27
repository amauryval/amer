import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { defineComponent } from 'vue'
import { ApiError, getJson } from '@/api/http'
import type { Session } from '@/api/session'
import { useSession } from '@/components/shell/useSession'
import { administratorSession, controlledFetch, jsonResponse } from '@/test/fixtures'

const SIGNED_OUT: Session = { logged_in: false, authorized: false }
const NOT_ADMINISTRATOR: Session = {
    logged_in: true,
    authorized: false,
    user: { provider: 'github', id: '7' }
}

describe('useSession', () => {
    let reads: ReturnType<typeof controlledFetch>
    let session: ReturnType<typeof useSession>
    let mounted: VueWrapper | undefined

    const probe = defineComponent({
        setup: () => {
            session = useSession()
        },
        render: () => null
    })

    const mountSession = () => {
        mounted = mount(probe)
        return session
    }

    const answer = async (body: unknown, status = 200) => {
        reads.answer(jsonResponse(body, status))
        await flushPromises()
    }

    const failWith = async (status: number, code: string) => {
        vi.stubGlobal(
            'fetch',
            vi.fn(() => Promise.resolve(jsonResponse({ code }, status)))
        )
        await expect(getJson('/api/x')).rejects.toEqual(new ApiError(status, code))
        await flushPromises()
    }

    beforeEach(() => {
        reads = controlledFetch()
    })

    afterEach(() => {
        mounted?.unmount()
        mounted = undefined
        vi.unstubAllGlobals()
    })

    it('is loading while the session is asked, once', () => {
        const { state } = mountSession()

        expect(state.value.kind).toBe('loading')
        expect(reads.mock).toHaveBeenCalledTimes(1)
        expect(reads.mock).toHaveBeenCalledWith('/api/auth/session', expect.anything())
    })

    it('is signed out when the session says so', async () => {
        const { state } = mountSession()

        await answer(SIGNED_OUT)

        expect(state.value).toEqual({ kind: 'signedOut' })
    })

    it('is not the administrator when signed in without the role', async () => {
        const { state } = mountSession()

        await answer(NOT_ADMINISTRATOR)

        expect(state.value).toEqual({ kind: 'notAdministrator', session: NOT_ADMINISTRATOR })
    })

    it('is the administrator when signed in with the role', async () => {
        const { state } = mountSession()

        await answer(administratorSession)

        expect(state.value).toEqual({ kind: 'administrator', session: administratorSession })
    })

    it('is unavailable with the code of a 503', async () => {
        const { state } = mountSession()

        await answer({ code: 'unavailable' }, 503)

        expect(state.value).toEqual({ kind: 'unavailable', code: 'unavailable' })
    })

    it('is unavailable as unreachable when the request fails', async () => {
        const { state } = mountSession()

        reads.answer(new TypeError('Failed to fetch'))
        await flushPromises()

        expect(state.value).toEqual({ kind: 'unavailable', code: 'unreachable' })
    })

    it('asks again on retry, loading meanwhile, and takes the new answer', async () => {
        const { state, retry } = mountSession()
        await answer({ code: 'unavailable' }, 503)

        retry()

        expect(state.value.kind).toBe('loading')
        expect(reads.mock).toHaveBeenCalledTimes(2)

        await answer(administratorSession)
        expect(state.value.kind).toBe('administrator')
    })

    describe('when the access is lost', () => {
        it('is signed out on a 401', async () => {
            const { state } = mountSession()
            await answer(administratorSession)

            await failWith(401, 'unauthenticated')

            expect(state.value).toEqual({ kind: 'signedOut' })
        })

        it('is not the administrator, with the same session, on a 403 forbidden', async () => {
            const { state } = mountSession()
            await answer(administratorSession)

            await failWith(403, 'forbidden')

            expect(state.value).toEqual({ kind: 'notAdministrator', session: administratorSession })
        })

        it.each([
            [403, 'host_refused'],
            [503, 'unavailable']
        ])('keeps the administrator on a %i %s', async (status, code) => {
            const { state } = mountSession()
            await answer(administratorSession)

            await failWith(status, code)

            expect(state.value).toEqual({ kind: 'administrator', session: administratorSession })
        })

        it('stops listening once unmounted', async () => {
            const { state } = mountSession()
            await answer(administratorSession)
            mounted?.unmount()
            mounted = undefined

            await failWith(401, 'unauthenticated')

            expect(state.value.kind).toBe('administrator')
        })
    })
})
