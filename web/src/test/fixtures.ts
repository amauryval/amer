import type { VueWrapper } from '@vue/test-utils'
import { afterEach, beforeEach, vi } from 'vitest'
import type { Session } from '@/api/session'
import type { Status } from '@/api/status'

export const makeStatus = (): Status => ({
    version: { version: '1.2.3', commit: 'abc1234', build_date: '2026-12-27', sqlite: '3.46.0' },
    storage: {
        database_bytes: 1536,
        wal_bytes: 1048576,
        writes: 42,
        groups: 3,
        mean_group_size: 2.5,
        commit_median_ms: 1.234,
        commit_p99_ms: 12.5
    },
    schema: {
        version: 3,
        epoch: 'epoch-1',
        migrations: [
            { component: '', number: 1, title: 'Création', applied_at: '2026-12-01T09:00:00Z' },
            { component: 'auth', number: 2, title: 'Sessions', applied_at: '2026-12-02T09:00:00Z' }
        ]
    }
})

export const jsonResponse = (body: unknown, status = 200) =>
    new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } })

export const administratorSession: Session = {
    logged_in: true,
    authorized: true,
    roles: ['admin'],
    user: { provider: 'demo', id: '1' },
    profile: { username: 'demo-admin' }
}

const answerOf = (url: string, status: Status, session: Session) => {
    if (url === '/api/auth/session') return session
    return url === '/api/version' ? status.version : status
}

// Serves /api/auth/session, /api/status and /api/version the way the server does.
export const serveApi = (
    status: Status = makeStatus(),
    session: Session = administratorSession
) => {
    const mock = vi.fn((url: string) =>
        Promise.resolve(jsonResponse(answerOf(url, status, session)))
    )
    vi.stubGlobal('fetch', mock)
    return mock
}

interface PendingRead {
    signal: AbortSignal | null | undefined
    resolve: (response: Response) => void
    reject: (error: Error) => void
}

// A fetch whose answers the test gives: answer() settles the last read. An aborted read rejects.
export const controlledFetch = () => {
    const requests: PendingRead[] = []
    const mock = vi.fn(
        (_url: string, init?: RequestInit) =>
            new Promise<Response>((resolve, reject) => {
                const signal = init?.signal
                requests.push({ signal, resolve, reject })
                signal?.addEventListener('abort', () =>
                    reject(new DOMException('The operation was aborted.', 'AbortError'))
                )
            })
    )
    vi.stubGlobal('fetch', mock)
    const answer = (outcome: Response | Error) => {
        const last = requests[requests.length - 1]
        if (outcome instanceof Error) last?.reject(outcome)
        else last?.resolve(outcome)
    }
    return { mock, requests, answer }
}

// Lets the pending promises of the code under test run, under fake timers.
export const settle = () => vi.advanceTimersByTimeAsync(0)

// A media query whose matches the test sets; a change notifies its listeners.
const mediaQuery = (media: string, states: Map<string, boolean>) => {
    const query = new EventTarget()
    Object.defineProperty(query, 'matches', { get: () => states.get(media) ?? false })
    return query
}

export const stubMatchMedia = (matches: Record<string, boolean> = {}) => {
    const states = new Map(Object.entries(matches))
    const queries = new Map<string, EventTarget>()
    const query = (media: string) => {
        const found = queries.get(media) ?? mediaQuery(media, states)
        queries.set(media, found)
        return found
    }
    vi.stubGlobal('matchMedia', query)
    return {
        change: (media: string, value: boolean) => {
            states.set(media, value)
            query(media).dispatchEvent(new Event('change'))
        }
    }
}

// Texts of the elements holding no element: what a user reads, whatever the markup around.
export const leafTexts = (wrapper: VueWrapper) =>
    wrapper
        .findAll('*')
        .filter((element) => element.element.children.length === 0)
        .map((element) => element.text())

// Paris time zone and fake timers, restored after each test.
export const setupParisClock = () => {
    beforeEach(() => {
        vi.stubEnv('TZ', 'Europe/Paris')
        vi.useFakeTimers()
        vi.setSystemTime(new Date('2026-12-27T13:32:05Z'))
    })
    afterEach(() => {
        vi.useRealTimers()
        vi.unstubAllEnvs()
        vi.unstubAllGlobals()
    })
}
