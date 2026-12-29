import { afterEach, describe, expect, it, vi } from 'vitest'
import {
    AmerError,
    createUserClient,
    type Changes
} from '../../../../internal/gen/testdata/client.gen'
import { jsonResponse } from '@/test/fixtures'
import { setupClient } from '@/test/generated'

const setup = (response?: Response) => setupClient(createUserClient, response)

const pageAt = (pathname: string, search: string) => {
    const assign = vi.fn()
    vi.stubGlobal('location', { pathname, search, assign })
    return assign
}

describe('the user client amer gen writes', () => {
    afterEach(() => {
        vi.restoreAllMocks()
        vi.unstubAllGlobals()
        document.body.replaceChildren()
    })

    it('reads as the user, with the same query as a visitor', async () => {
        const { client, sent } = setup()

        await client.list('private', { limit: 1 })

        expect(sent().path).toBe('/api/table/private')
        expect(sent().params).toEqual([
            ['as', 'user'],
            ['limit', '1']
        ])
    })

    it('gets one record as the user, its id escaped', async () => {
        const { client, sent } = setup(jsonResponse({ item: { id: 'a/b' } }))

        await expect(client.get('private', 'a/b')).resolves.toEqual({ item: { id: 'a/b' } })
        expect(sent().path).toBe('/api/table/private/a%2Fb')
        expect(sent().params).toEqual([['as', 'user']])
    })

    it('creates a record and gives its item', async () => {
        const { client, sent } = setup(jsonResponse({ item: { id: 'a', title: 'a' } }))

        await expect(client.create('notes', { title: 'a' })).resolves.toEqual({
            id: 'a',
            title: 'a'
        })
        expect(sent().path).toBe('/api/table/notes')
        expect(sent().init).toMatchObject({ method: 'POST', body: '{"title":"a"}' })
    })

    it('updates a record with its version in the body', async () => {
        const { client, sent } = setup(jsonResponse({ item: { id: 'a' } }))

        await client.update('notes', 'a', 3, { title: 'b' })

        expect(sent().path).toBe('/api/table/notes/a')
        expect(sent().init).toMatchObject({ method: 'PATCH' })
        expect(JSON.parse(String(sent().init?.body))).toEqual({ title: 'b', _version: 3 })
    })

    it('lets the version of the argument win over one smuggled in the changes', async () => {
        const { client, sent } = setup(jsonResponse({ item: { id: 'a' } }))

        await client.update('notes', 'a', 3, { title: 'b', _version: 9 } as Changes<'notes'>)

        expect(JSON.parse(String(sent().init?.body))).toEqual({ title: 'b', _version: 3 })
    })

    it('deletes a record by its version in the query, its id escaped', async () => {
        const { client, sent } = setup(new Response())

        await client.delete('notes', 'a/b', 3)

        expect(sent().path).toBe('/api/table/notes/a%2Fb')
        expect(sent().params).toEqual([['_version', '3']])
        expect(sent().init).toMatchObject({ method: 'DELETE' })
    })

    it('batches writes and gives their items, null for a delete', async () => {
        const { client, sent } = setup(jsonResponse({ items: [{ id: 'a' }, null] }))
        const writes = [
            { op: 'create', table: 'notes', values: { title: 'a' } },
            { op: 'delete', table: 'notes', id: 'b', _version: 2 }
        ] as const

        await expect(client.batch(writes)).resolves.toEqual([{ id: 'a' }, null])
        expect(sent().path).toBe('/api/batch')
        expect(JSON.parse(String(sent().init?.body))).toEqual({ writes })
    })

    it.each([
        [jsonResponse({ code: 'locked', write: 1 }, 409), 1],
        [jsonResponse({ code: 'not_found' }, 404), undefined]
    ])('gives the write a failed batch stopped at, if any', async (response, write) => {
        const { client } = setup(response)

        const failure = await client
            .batch([{ op: 'delete', table: 'notes', id: 'a', _version: 1 }])
            .catch((error: unknown) => error)

        expect(failure).toBeInstanceOf(AmerError)
        expect(failure).toHaveProperty('write', write)
    })

    it('reads the session', async () => {
        const { client, sent } = setup(jsonResponse({ logged_in: false, authorized: false }))

        await expect(client.session()).resolves.toEqual({ logged_in: false, authorized: false })
        expect(sent().path).toBe('/api/auth/session')
        expect(sent().init?.method ?? 'GET').toBe('GET')
    })

    it('calls a function as the user', async () => {
        const { client, sent } = setup(new Response('ok'))

        await client.call('mine')

        expect(sent().path).toBe('/api/rpc/mine')
        expect(sent().init).toMatchObject({ method: 'POST' })
    })

    it.each([
        [undefined, '/admin/x?a=1'],
        ['/home', '/home']
    ])('signs in, returning to %s', (returnTo, back) => {
        const assign = pageAt('/admin/x', '?a=1')
        const { client } = setup()

        client.signIn(returnTo)

        expect(assign).toHaveBeenCalledWith(
            `http://x/api/auth/login?return_to=${encodeURIComponent(back)}`
        )
    })

    it.each([
        [undefined, '/admin/x?a=1'],
        ['/home', '/home']
    ])('signs out with a form, returning to %s', (returnTo, back) => {
        pageAt('/admin/x', '?a=1')
        const submit = vi.spyOn(HTMLFormElement.prototype, 'submit').mockImplementation(() => {})
        const { client } = setup()

        client.signOut(returnTo)

        const form = document.querySelector('form')
        const field = form?.querySelector<HTMLInputElement>('input[name="return_to"]')
        expect(submit).toHaveBeenCalledOnce()
        expect(form?.method).toBe('post')
        expect(form?.action).toBe('http://x/api/auth/logout')
        expect(form?.enctype).toBe('application/x-www-form-urlencoded')
        expect(field?.type).toBe('hidden')
        expect(field?.value).toBe(back)
    })
})
