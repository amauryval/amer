import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import {
    AmerError,
    createClient,
    createUserClient,
    type Followed
} from '../../../../internal/gen/testdata/client.gen'

class FakeSocket {
    static sockets: FakeSocket[] = []
    closed = false
    sent: string[] = []
    onopen?: () => void
    onmessage?: (event: { data: string }) => void
    onclose?: () => void

    constructor(readonly url: string) {
        FakeSocket.sockets.push(this)
    }

    send(data: string): void {
        this.sent.push(data)
    }

    close(): void {
        this.closed = true
    }

    open(): void {
        if (!this.closed) this.onopen?.()
    }

    receive(signal: unknown): void {
        this.onmessage?.({ data: JSON.stringify(signal) })
    }

    drop(): void {
        this.onclose?.()
    }
}

const latest = (): FakeSocket => {
    const socket = FakeSocket.sockets.at(-1)
    if (!socket) throw new Error('no socket was opened')
    return socket
}

const handlers = () => ({ changed: vi.fn(), message: vi.fn(), refused: vi.fn() })

describe('the follow of the client amer gen writes', () => {
    beforeEach(() => {
        FakeSocket.sockets = []
        vi.useFakeTimers()
        vi.stubGlobal('WebSocket', FakeSocket)
        vi.stubGlobal('location', { href: 'http://localhost:3000/admin' })
        vi.spyOn(Math, 'random').mockReturnValue(1)
    })

    afterEach(() => {
        vi.useRealTimers()
        vi.unstubAllGlobals()
        vi.restoreAllMocks()
    })

    it.each([
        [
            'a visitor on an http base',
            () => createClient({ base: 'http://x' }).follow({}, handlers()),
            'ws://x/ws?as=visitor'
        ],
        [
            'a visitor on an https base',
            () => createClient({ base: 'https://x' }).follow({}, handlers()),
            'wss://x/ws?as=visitor'
        ],
        [
            'a user, without query',
            () => createUserClient({ base: 'http://x' }).follow({}, handlers()),
            'ws://x/ws'
        ],
        [
            'a visitor with no base, relative to the page',
            () => createClient().follow({}, handlers()),
            'ws://localhost:3000/ws?as=visitor'
        ]
    ])('connects to the socket of %s', (_name, connect, url) => {
        connect()

        expect(latest().url).toBe(url)
    })

    it('subscribes to what it follows as soon as the socket opens', () => {
        createClient({ base: 'http://x' }).follow(
            { tables: ['notes'], channels: ['news'] },
            handlers()
        )

        latest().open()

        expect(latest().sent.map((data) => JSON.parse(data))).toEqual([
            { type: 'subscribe', tables: ['notes'], channels: ['news'] }
        ])
    })

    it('tells each table it follows at every subscribed, first and later', () => {
        const followed = { tables: ['notes', 'tags'] } as Followed<'notes', 'news'>
        const told = handlers()
        createClient({ base: 'http://x' }).follow(followed, told)

        latest().open()
        latest().receive({ type: 'subscribed' })
        latest().receive({ type: 'subscribed' })

        expect(told.changed.mock.calls).toEqual([['notes'], ['tags'], ['notes'], ['tags']])
    })

    it('passes the changes and the messages on', () => {
        const told = handlers()
        createClient({ base: 'http://x' }).follow({ tables: ['notes'], channels: ['news'] }, told)

        latest().receive({ type: 'changed', table: 'notes' })
        latest().receive({ type: 'message', channel: 'news', data: { a: 1 } })

        expect(told.changed).toHaveBeenCalledWith('notes')
        expect(told.message).toHaveBeenCalledWith('news', { a: 1 })
    })

    it.each([
        ['not_found', 404, {}],
        ['invalid', 400, { path: 'tables' }]
    ])('stops for good when refused with %s', (code, status, params) => {
        const told = handlers()
        createClient({ base: 'http://x' }).follow({ tables: ['notes'] }, told)

        latest().receive({ type: 'refused', code, params })
        latest().receive({ type: 'changed', table: 'notes' })
        latest().drop()
        vi.advanceTimersByTime(60_000)

        expect(told.refused).toHaveBeenCalledOnce()
        expect(told.refused.mock.calls[0][0]).toBeInstanceOf(AmerError)
        expect(told.refused.mock.calls[0][0]).toMatchObject({ status, code, params })
        expect(told.changed).not.toHaveBeenCalled()
        expect(FakeSocket.sockets).toHaveLength(1)
    })

    it.each([
        [1, [1, 2, 4, 8, 16, 30, 30]],
        [0, [0.5, 1, 2, 4, 8, 15, 15]]
    ])(
        'reconnects after the delays of a random at %s, not reset by an opening',
        (random, seconds) => {
            vi.spyOn(Math, 'random').mockReturnValue(random)
            createClient({ base: 'http://x' }).follow({ tables: ['notes'] }, handlers())
            let known = 1

            for (const delay of seconds) {
                latest().drop()
                vi.advanceTimersByTime(delay * 1000 - 1)
                expect(FakeSocket.sockets).toHaveLength(known)
                vi.advanceTimersByTime(1)
                known += 1
                expect(FakeSocket.sockets).toHaveLength(known)
                latest().open()
            }
        }
    )

    it('starts the delays again at the first one once subscribed', () => {
        createClient({ base: 'http://x' }).follow({ tables: ['notes'] }, handlers())

        latest().drop()
        vi.advanceTimersByTime(1000)
        latest().drop()
        vi.advanceTimersByTime(2000)
        latest().open()
        latest().receive({ type: 'subscribed' })
        latest().drop()
        vi.advanceTimersByTime(999)
        expect(FakeSocket.sockets).toHaveLength(3)
        vi.advanceTimersByTime(1)

        expect(FakeSocket.sockets).toHaveLength(4)
    })

    it('stops while waiting to reconnect', () => {
        const stop = createClient({ base: 'http://x' }).follow({ tables: ['notes'] }, handlers())

        latest().drop()
        stop()
        vi.advanceTimersByTime(60_000)

        expect(FakeSocket.sockets).toHaveLength(1)
    })

    it('stops while opening, the socket never subscribing', () => {
        const stop = createClient({ base: 'http://x' }).follow({ tables: ['notes'] }, handlers())

        stop()
        latest().open()

        expect(latest().closed).toBe(true)
        expect(latest().sent).toEqual([])
        vi.advanceTimersByTime(60_000)
        expect(FakeSocket.sockets).toHaveLength(1)
    })

    it('stops from within a handler, telling no other table nor reconnecting', () => {
        const seen: string[] = []
        const followed = { tables: ['notes', 'tags'] } as Followed<'notes', 'news'>
        const stop: () => void = createClient({ base: 'http://x' }).follow(followed, {
            changed: (table) => {
                seen.push(table)
                stop()
            }
        })

        latest().open()
        latest().receive({ type: 'subscribed' })
        latest().drop()
        vi.advanceTimersByTime(60_000)

        expect(seen).toEqual(['notes'])
        expect(FakeSocket.sockets).toHaveLength(1)
    })

    it('logs a throwing handler and still tells the others', () => {
        const failure = vi.spyOn(console, 'error').mockImplementation(() => {})
        const seen: string[] = []
        const followed = { tables: ['notes', 'tags'] } as Followed<'notes', 'news'>
        createClient({ base: 'http://x' }).follow(followed, {
            changed: (table) => {
                if (table === 'notes') throw new Error('boom')
                seen.push(table)
            }
        })

        latest().open()
        latest().receive({ type: 'subscribed' })
        latest().receive({ type: 'changed', table: 'tags' })

        expect(failure).toHaveBeenCalledOnce()
        expect(seen).toEqual(['tags', 'tags'])
        expect(latest().closed).toBe(false)
    })
})
