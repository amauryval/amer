import { vi } from 'vitest'
import type { ClientOptions } from '../../../internal/gen/testdata/client.gen'
import { jsonResponse } from '@/test/fixtures'

export function setupClient<C>(
    create: (options: ClientOptions) => C,
    response: Response = jsonResponse({ items: [], next: null })
) {
    const send = vi.fn<typeof fetch>(() => Promise.resolve(response))
    const sent = () => {
        const [url, init] = send.mock.calls[0]
        const address = new URL(String(url))
        return { path: address.pathname, params: [...address.searchParams], init }
    }
    return { client: create({ base: 'http://x', fetch: send }), send, sent }
}
