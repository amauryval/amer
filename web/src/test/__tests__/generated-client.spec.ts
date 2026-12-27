import { describe, expect, it, vi } from 'vitest'
import { AmerError, createClient } from '../../../../internal/gen/testdata/client.gen'
import { jsonResponse } from '@/test/fixtures'

const setup = (response: Response = jsonResponse({ items: [], next: null })) => {
    const send = vi.fn<typeof fetch>(() => Promise.resolve(response))
    const sent = () => {
        const [url, init] = send.mock.calls[0]
        const address = new URL(String(url))
        return { path: address.pathname, params: [...address.searchParams], init }
    }
    return { client: createClient({ base: 'http://x', fetch: send }), send, sent }
}

describe('the client amer gen writes', () => {
    it('lists as a visitor, with its filters, sort, page and relations', async () => {
        const { client, sent } = setup()

        await client.list('notes', {
            filter: {
                status: 'draft',
                n: { gte: 1, in: [1, 2], lt: undefined },
                tags: { has: ['a', 'b&c'] },
                done: false,
                title: undefined
            },
            sort: ['-n', 'title'],
            include: ['tags', 'main'],
            limit: 2,
            cursor: 'next'
        })

        expect(sent().path).toBe('/api/t/notes')
        expect(sent().params).toEqual([
            ['as', 'visitor'],
            ['filter[status]', 'draft'],
            ['filter[n][gte]', '1'],
            ['filter[n][in]', '1'],
            ['filter[n][in]', '2'],
            ['filter[tags][has]', 'a'],
            ['filter[tags][has]', 'b&c'],
            ['filter[done]', 'false'],
            ['sort', '-n,title'],
            ['limit', '2'],
            ['cursor', 'next'],
            ['include', 'tags,main']
        ])
    })

    it('finds nothing among no value, without asking', async () => {
        const { client, send } = setup()

        await expect(client.list('notes', { filter: { n: { in: [] } } })).resolves.toEqual({
            items: [],
            next: null
        })
        expect(send).not.toHaveBeenCalled()
    })

    it('gets one record, its id escaped', async () => {
        const { client, sent } = setup(jsonResponse({ item: { id: 'a/b' } }))

        await expect(client.get('notes', 'a/b')).resolves.toEqual({ item: { id: 'a/b' } })
        expect(sent().path).toBe('/api/t/notes/a%2Fb')
        expect(sent().params).toEqual([['as', 'visitor']])
    })

    it('calls a function with a JSON body, and gives its response', async () => {
        const { client, sent } = setup(new Response('ok'))

        const response = await client.call('contact', { body: { a: 1 } })

        await expect(response.text()).resolves.toBe('ok')
        expect(sent().path).toBe('/api/rpc/contact')
        expect(sent().init).toMatchObject({
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: '{"a":1}'
        })
    })

    it('calls a function without a body', async () => {
        const { client, sent } = setup(new Response())

        await client.call('contact')

        expect(sent().init?.body).toBeUndefined()
    })

    it.each([
        [jsonResponse({ code: 'locked', params: { by: 'x' } }, 422), 422, 'locked', { by: 'x' }],
        [jsonResponse({ code: 'not_found' }, 404), 404, 'not_found', {}],
        [new Response('<html>', { status: 502 }), 502, 'internal', {}],
        [jsonResponse(null, 500), 500, 'internal', {}]
    ])('throws the failure of a response', async (response, status, code, params) => {
        const { client } = setup(response)

        const failure = await client.get('notes', 'a').catch((error: unknown) => error)

        expect(failure).toBeInstanceOf(AmerError)
        expect(failure).toMatchObject({ status, code, params })
    })

    it('leaves a network failure as it is', async () => {
        const cause = new TypeError('offline')
        const client = createClient({ fetch: () => Promise.reject(cause) })

        await expect(client.list('tags')).rejects.toBe(cause)
    })
})
