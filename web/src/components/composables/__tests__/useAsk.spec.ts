import { describe, expect, it, vi } from 'vitest'
import { useAsk } from '@/components/composables/useAsk'

const deferred = () => {
    let resolve: () => void = () => {}
    const promise = new Promise<void>((done) => {
        resolve = done
    })
    return { promise, resolve }
}

const setup = () => {
    const asked = vi.fn()
    const fail = vi.fn()
    const clear = vi.fn()
    const { ask } = useAsk({ asked, fail, clear })
    return { asked, fail, clear, ask }
}

describe('useAsk', () => {
    it('resolves true when the server accepts, and follows the request once', async () => {
        const { asked, fail, ask } = setup()

        await expect(ask(() => Promise.resolve())).resolves.toBe(true)

        expect(asked).toHaveBeenCalledTimes(1)
        expect(fail).not.toHaveBeenCalled()
    })

    it('resolves false when refused, gives the error to fail, and follows the request once', async () => {
        const { asked, fail, ask } = setup()
        const error = new Error('refused')

        await expect(ask(() => Promise.reject(error))).resolves.toBe(false)

        expect(fail).toHaveBeenCalledWith(error)
        expect(asked).toHaveBeenCalledTimes(1)
    })

    it('clears what the last attempt told before the request is sent', async () => {
        const calls: string[] = []
        const asked = vi.fn()
        const { ask } = useAsk({
            asked,
            fail: vi.fn(),
            clear: () => calls.push('clear')
        })

        await ask(() => {
            calls.push('request')
            return Promise.resolve()
        })

        expect(calls).toEqual(['clear', 'request'])
    })

    it('sends nothing while one request is under way, and resolves false', async () => {
        const { asked, ask } = setup()
        const first = deferred()
        const second = vi.fn(() => Promise.resolve())

        const pending = ask(() => first.promise)

        await expect(ask(second)).resolves.toBe(false)
        expect(second).not.toHaveBeenCalled()

        first.resolve()
        await expect(pending).resolves.toBe(true)
        expect(asked).toHaveBeenCalledTimes(1)
    })
})
