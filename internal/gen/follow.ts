export interface Followed<T extends string, C extends string> {
    tables?: T[]
    channels?: C[]
}

export interface Handlers<T extends string, C extends string> {
    changed(table: T): void
    message?(channel: C, data: unknown): void
    refused?(error: AmerError): void
}

type Signal<T extends string, C extends string> =
    | { type: 'subscribed' }
    | { type: 'changed'; table: T }
    | { type: 'message'; channel: C; data: unknown }
    | { type: 'refused'; code: string; params?: Record<string, unknown> }

const firstDelay = 1000
const longestDelay = 30000

function socketAddress(base: string, query: string): string {
    const url = new URL(`${base}/ws${query}`, globalThis.location?.href)
    url.protocol = url.protocol.replace('http', 'ws')
    return url.href
}

// A handler that fails must keep neither the others from being told nor the connection from living.
function guarded(handler: () => void): void {
    try {
        handler()
    } catch (error) {
        console.error(error)
    }
}

function follower<T extends string, C extends string>(base: string, query: string) {
    return (followed: Followed<T, C>, handlers: Handlers<T, C>): (() => void) => {
        let socket: WebSocket
        let timer: ReturnType<typeof setTimeout> | undefined
        let delay = firstDelay
        let stopped = false

        function stop(): void {
            stopped = true
            clearTimeout(timer)
            socket.close()
        }

        function tell(handler: () => void): void {
            if (!stopped) guarded(handler)
        }

        function receive(signal: Signal<T, C>): void {
            if (stopped) return
            switch (signal.type) {
                case 'subscribed':
                    delay = firstDelay
                    for (const table of followed.tables ?? []) tell(() => handlers.changed(table))
                    break
                case 'changed':
                    tell(() => handlers.changed(signal.table))
                    break
                case 'message':
                    tell(() => handlers.message?.(signal.channel, signal.data))
                    break
                case 'refused': {
                    stop()
                    const status = signal.code === 'not_found' ? 404 : 400
                    const error = new AmerError(status, signal.code, signal.params)
                    guarded(() => handlers.refused?.(error))
                }
            }
        }

        function open(): void {
            socket = new WebSocket(socketAddress(base, query))
            socket.onopen = () => socket.send(JSON.stringify({ type: 'subscribe', ...followed }))
            socket.onmessage = (event) => receive(JSON.parse(String(event.data)) as Signal<T, C>)
            socket.onclose = () => {
                if (stopped) return
                timer = setTimeout(open, delay * (0.5 + Math.random() / 2))
                delay = Math.min(delay * 2, longestDelay)
            }
        }

        open()
        return stop
    }
}
