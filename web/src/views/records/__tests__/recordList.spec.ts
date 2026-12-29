import { flushPromises } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import type { FieldDefinition } from '@/api/schema'
import { jsonResponse } from '@/test/fixtures'
import { addressOf, item, LIST_URL, recordsSchema, setupRecords } from '@/test/records'
import { isShown, NBSP, press, screenText, type, type Asked } from '@/test/server'

const fields: FieldDefinition[] = [
    { name: 'title', type: 'text', required: true },
    { name: 'n', type: 'integer' },
    { name: 'done', type: 'boolean' },
    { name: 'tag', type: 'relation', table: 'tags' }
]
const schema = recordsSchema(fields)
const withFiles = recordsSchema([...fields, { name: 'pics', type: 'files' }])
const columns = recordsSchema([
    { name: 'title', type: 'text', required: true },
    { name: 'tag', type: 'relation', table: 'tags' },
    { name: 'pic', type: 'file' },
    { name: 'pics', type: 'files' },
    { name: 'labels', type: 'relations', table: 'tags' },
    { name: 'data', type: 'json' }
])

const headerOf = (title: string) => {
    const cell = [...document.querySelectorAll('th')].find((th) => th.textContent.trim() === title)
    if (!cell) throw new Error(`no column ${title}`)
    return cell
}

const pressSort = async (title: string) => {
    headerOf(title).querySelector('button')?.click()
    await flushPromises()
}

describe('the records of a table', () => {
    const open = setupRecords()

    describe('the sort', () => {
        it('cycles ascending, descending, then as at first, each pushed in the address', async () => {
            const { router, urls } = await open('/records/items', undefined, schema)

            expect(headerOf('title').getAttribute('aria-sort')).toBeNull()
            await pressSort('title')
            expect(headerOf('title').getAttribute('aria-sort')).toBe('ascending')
            expect(addressOf(router)).toBe('/records/items?sort=title')
            await pressSort('title')
            expect(headerOf('title').getAttribute('aria-sort')).toBe('descending')
            expect(addressOf(router)).toBe('/records/items?sort=-title')
            await pressSort('title')
            expect(headerOf('title').getAttribute('aria-sort')).toBeNull()
            expect(addressOf(router)).toBe('/records/items')
            expect(urls().at(-1)).toBe(LIST_URL)
        })

        it.each(['tag', 'pic', 'pics', 'labels', 'data'])(
            'has no sort button on the column %s',
            async (name) => {
                await open('/records/items', undefined, columns)

                expect(headerOf(name).querySelector('button')).toBeNull()
            }
        )

        it.each(['tag', 'shape', 'zzz'])('does not send a sort on %s', async (name) => {
            const { urls } = await open(`/records/items?sort=${name}`, undefined, schema)

            expect(urls().at(-1)).toBe(LIST_URL)
        })
    })

    describe('the address', () => {
        it.each([
            'sort=-title&filter[title][contains]=abc',
            'filter[n][gt]=90071992547409931',
            'filter[title]=one',
            'filter[done][null]=true',
            'filter[n][gte]=1&filter[n][lt]=5'
        ])('asks the list as it is written: %s', async (query) => {
            const { urls } = await open(`/records/items?${query}`, undefined, schema)

            expect(urls()).toEqual([`${LIST_URL}&${query}`])
        })

        it.each([
            'filter[zzz][contains]=x',
            'filter[title][foo]=x',
            'filter[title][null]=true',
            'filter[title][null]=false',
            'filter[done][null]=maybe',
            'filter[pics][null]=true'
        ])('drops %s without a line nor a request', async (query) => {
            const { urls } = await open(`/records/items?${query}`, undefined, withFiles)

            expect(urls().every((url) => !url.includes('filter'))).toBe(true)
            expect(isShown('Champ du filtre 1')).toBe(false)
        })

        it('shows the line of an unreadable value, asks nothing and keeps it in the address', async () => {
            const { router, urls } = await open('/records/items?filter[n][gt]=x', undefined, schema)

            expect(urls().every((url) => !url.includes('filter'))).toBe(true)
            expect(isShown('Valeur du filtre 1')).toBe(true)
            expect(screenText()).toContain(
                `Ce n’est pas une valeur du type «${NBSP}Nombre entier${NBSP}».`
            )
            expect(addressOf(router)).toBe('/records/items?filter[n][gt]=x')
        })

        it('carries the address to a record and back to the list', async () => {
            const query = { sort: '-title', 'filter[title][contains]': 'abc' }
            const { router } = await open(
                '/records/items?sort=-title&filter[title][contains]=abc',
                undefined,
                schema
            )

            await press('Modifier one')
            expect(router.currentRoute.value.name).toBe('record')
            expect(router.currentRoute.value.query).toEqual(query)
            await press('Revenir aux enregistrements')
            expect(router.currentRoute.value.name).toBe('records-table')
            expect(router.currentRoute.value.query).toEqual(query)
        })

        it.each([
            {
                $desc: 'a record is created',
                path: '/new-record/items?sort=-title',
                answer: ({ method }: Asked) =>
                    method === 'POST' ? jsonResponse({ item: item() }, 201) : undefined,
                act: async () => {
                    await type('title (obligatoire)', 'one')
                    await press('Enregistrer')
                },
                name: 'record'
            },
            {
                $desc: 'a record is saved',
                path: '/records/items/a?sort=-title',
                answer: ({ method }: Asked) =>
                    method === 'PATCH'
                        ? jsonResponse({ item: item({ title: 'two', _version: 2 }) })
                        : undefined,
                act: async () => {
                    await type('title (obligatoire)', 'two')
                    await press('Enregistrer')
                },
                name: 'record'
            },
            {
                $desc: 'a record is deleted',
                path: '/records/items/a?sort=-title',
                answer: ({ method }: Asked) =>
                    method === 'DELETE' ? new Response(null, { status: 204 }) : undefined,
                act: async () => {
                    await press('Supprimer')
                    await press('Confirmer')
                },
                name: 'records-table'
            },
            {
                $desc: 'the list is left',
                path: '/records/items/a?sort=-title',
                answer: undefined,
                act: async () => {
                    await press('Revenir à la liste')
                },
                name: 'records-table'
            }
        ])('keeps the address when $desc', async ({ path, answer, act, name }) => {
            const { router } = await open(path, answer, schema)
            await act()

            expect(router.currentRoute.value.name).toBe(name)
            expect(router.currentRoute.value.query).toEqual({ sort: '-title' })
        })

        it('drops the address when another table is chosen', async () => {
            const { router } = await open(
                '/records/items?sort=-title&filter[title][contains]=abc',
                undefined,
                schema
            )

            const tags = [...document.querySelectorAll('button')].find(
                (button) => button.querySelector('.font-semibold')?.textContent.trim() === 'tags'
            )
            tags?.click()
            await flushPromises()
            expect(router.currentRoute.value.params.table).toBe('tags')
            expect(router.currentRoute.value.query).toEqual({})
        })
    })

    describe('the pages', () => {
        it('asks the first page again when the sort changes', async () => {
            const { urls } = await open(
                '/records/items',
                ({ url }) => {
                    if (!url.startsWith('/api/table/items?')) return undefined
                    return url.includes('cursor=c2')
                        ? jsonResponse({ items: [item({ id: 'b', title: 'two' })], next: null })
                        : jsonResponse({ items: [item()], next: 'c2' })
                },
                schema
            )
            await press('Page suivante')
            expect(screenText()).toContain('Page 2')

            await pressSort('title')
            expect(urls().at(-1)).toBe(`${LIST_URL}&sort=title`)
            expect(screenText()).toContain('Page 1')
        })
    })
})
