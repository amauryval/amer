import { flushPromises } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import type { FieldDefinition } from '@/api/schema'
import { jsonResponse } from '@/test/fixtures'
import { addressOf, LIST_URL, recordsSchema, setupRecords } from '@/test/records'
import { byLabel, isShown, NBSP, press, screenText, type } from '@/test/server'

const fields: FieldDefinition[] = [
    { name: 'title', type: 'text' },
    { name: 'n', type: 'integer' },
    { name: 'done', type: 'boolean' },
    { name: 'tag', type: 'relation', table: 'tags' },
    { name: 'day', type: 'date' },
    { name: 'at', type: 'instant' }
]
const schema = recordsSchema(fields)

const optionsOf = (label: string) =>
    [...byLabel(label).querySelectorAll('option')].map((option) => option.textContent.trim())

const choose = async (label: string, text: string) => {
    const option = [...byLabel(label).querySelectorAll('option')].find(
        (other) => other.textContent.trim() === text
    )
    if (!option) throw new Error(`no choice ${text} for ${label}`)
    await type(label, option.value)
}

const picked = [
    { id: 't2', label: 'blue' },
    { id: 't3', label: 'cyan' }
]

const search = ({ url }: { url: string }) => {
    if (url.startsWith('/api/table/tags/t1'))
        return jsonResponse({ item: { id: 't1', label: 'red' } })
    if (url.startsWith('/api/table/tags?')) return jsonResponse({ items: picked, next: null })
    return undefined
}

describe('the filters of the records', () => {
    const open = setupRecords()

    it.each([
        [
            'a text',
            { name: 'f', type: 'text' },
            ['contient', 'est', 'n’est pas', 'est vide', 'n’est pas vide']
        ],
        [
            'a required text',
            { name: 'f', type: 'text', required: true },
            ['contient', 'est', 'n’est pas']
        ],
        [
            'an integer',
            { name: 'f', type: 'integer' },
            [
                'est',
                'n’est pas',
                'supérieur à',
                'au moins',
                'inférieur à',
                'au plus',
                'est vide',
                'n’est pas vide'
            ]
        ],
        [
            'a decimal',
            { name: 'f', type: 'decimal' },
            [
                'est',
                'n’est pas',
                'supérieur à',
                'au moins',
                'inférieur à',
                'au plus',
                'est vide',
                'n’est pas vide'
            ]
        ],
        [
            'a date',
            { name: 'f', type: 'date' },
            ['à partir du', 'avant le', 'est', 'est vide', 'n’est pas vide']
        ],
        [
            'an instant',
            { name: 'f', type: 'instant' },
            ['à partir du', 'avant le', 'est vide', 'n’est pas vide']
        ],
        ['a boolean', { name: 'f', type: 'boolean' }, ['est', 'est vide', 'n’est pas vide']],
        [
            'a relation',
            { name: 'f', type: 'relation', table: 'tags' },
            ['est', 'n’est pas', 'est vide', 'n’est pas vide']
        ],
        ['a list of relations', { name: 'f', type: 'relations', table: 'tags' }, ['contient']],
        ['a structured value', { name: 'f', type: 'json' }, ['est vide', 'n’est pas vide']],
        [
            'a text of allowed values',
            { name: 'f', type: 'text', values: ['a', 'b'] },
            ['est', 'n’est pas', 'est vide', 'n’est pas vide']
        ]
    ] as [string, FieldDefinition, string[]][])(
        'offers the operators of %s',
        async (_name, field, labels) => {
            await open('/records/items', undefined, recordsSchema([field]))
            await press('Filtrer')

            expect(optionsOf('Condition du filtre 1')).toEqual(labels)
        }
    )

    it('offers the fields of the table, then the dates and the id, not those that cannot be filtered', async () => {
        await open(
            '/records/items',
            undefined,
            recordsSchema([
                ...fields,
                { name: 'pics', type: 'files' },
                { name: 'data', type: 'json', required: true }
            ])
        )
        await press('Filtrer')

        expect(optionsOf('Champ du filtre 1')).toEqual([
            'title',
            'n',
            'done',
            'tag',
            'day',
            'at',
            'Créé le',
            'Modifié le',
            'Identifiant (id)'
        ])
    })

    it('applies a typed value once typing stops, replacing the address', async () => {
        const { router, urls } = await open('/records/items', undefined, schema)
        const replace = vi.spyOn(router, 'replace')
        await press('Filtrer')
        vi.useFakeTimers()
        await type('Valeur du filtre 1', 'ab')

        expect(urls().at(-1)).toBe(LIST_URL)
        await vi.advanceTimersByTimeAsync(300)
        await flushPromises()
        expect(replace).toHaveBeenLastCalledWith({ query: { 'filter[title][contains]': ['ab'] } })
        expect(urls().at(-1)).toBe(`${LIST_URL}&filter[title][contains]=ab`)
    })

    it('applies a chosen value at once, pushed in the address', async () => {
        const { router, urls } = await open('/records/items', undefined, schema)
        const push = vi.spyOn(router, 'push')
        await press('Filtrer')
        await choose('Champ du filtre 1', 'done')
        await choose('Valeur du filtre 1', 'Oui')

        expect(push).toHaveBeenLastCalledWith({ query: { 'filter[done]': ['true'] } })
        expect(urls().at(-1)).toBe(`${LIST_URL}&filter[done]=true`)
    })

    it('applies an operator without a value at once', async () => {
        const { router, urls } = await open('/records/items', undefined, schema)
        await press('Filtrer')
        await choose('Condition du filtre 1', 'est vide')

        expect(addressOf(router)).toBe('/records/items?filter[title][null]=true')
        expect(urls().at(-1)).toBe(`${LIST_URL}&filter[title][null]=true`)
        expect(isShown('Valeur du filtre 1')).toBe(false)
    })

    it('tells a wrong value under its line, asks nothing and keeps the address', async () => {
        const { router, urls } = await open('/records/items', undefined, schema)
        await press('Filtrer')
        await choose('Champ du filtre 1', 'n')
        vi.useFakeTimers()
        await type('Valeur du filtre 1', 'x')
        await vi.advanceTimersByTimeAsync(300)
        await flushPromises()

        expect(byLabel('Valeur du filtre 1').closest('li')?.textContent).toContain(
            `Ce n’est pas une valeur du type «${NBSP}Nombre entier${NBSP}».`
        )
        expect(urls().at(-1)).toBe(LIST_URL)
        expect(addressOf(router)).toBe('/records/items')
    })

    it('removes the parameter when the value is emptied', async () => {
        const { router, urls } = await open(
            '/records/items?filter[title][contains]=ab',
            undefined,
            schema
        )
        vi.useFakeTimers()
        await type('Valeur du filtre 1', '')
        await vi.advanceTimersByTimeAsync(300)
        await flushPromises()

        expect(addressOf(router)).toBe('/records/items')
        expect(urls().at(-1)).toBe(LIST_URL)
    })

    it('writes an instant as ISO UTC', async () => {
        const { urls } = await open('/records/items?sort=-title', undefined, schema)
        await press('Filtrer')
        await choose('Champ du filtre 1', 'at')
        vi.useFakeTimers()
        await type('Valeur du filtre 1', '2026-01-31T10:00')
        await vi.advanceTimersByTimeAsync(300)
        await flushPromises()

        const instant = new Date(2026, 0, 31, 10, 0).toISOString()
        expect(urls().at(-1)).toBe(`${LIST_URL}&sort=-title&filter[at][gte]=${instant}`)
    })

    it('removes a condition with its parameter', async () => {
        const { router, urls } = await open(
            '/records/items?filter[title][contains]=ab',
            undefined,
            schema
        )
        await press('Retirer le filtre 1')

        expect(addressOf(router)).toBe('/records/items')
        expect(urls().at(-1)).toBe(LIST_URL)
    })

    describe('a relation', () => {
        it('is shown by its label, read once after a reload', async () => {
            const { urls } = await open('/records/items?filter[tag]=t1', search, schema)
            await flushPromises()

            expect(screenText()).toContain('red')
            expect(urls().filter((url) => url.startsWith('/api/table/tags/t1'))).toEqual([
                '/api/table/tags/t1?as=admin'
            ])
        })

        it('is chosen among the labels containing what is typed, and withdrawn', async () => {
            const { router, urls } = await open('/records/items', search, schema)
            await press('Filtrer')
            await choose('Champ du filtre 1', 'tag')
            vi.useFakeTimers()
            await type('Chercher pour tag', 'b')
            await vi.advanceTimersByTimeAsync(300)
            await flushPromises()
            expect(urls().at(-1)).toBe(
                '/api/table/tags?as=admin&limit=20&sort=label&filter[label][contains]=b'
            )

            const input = byLabel('Chercher pour tag')
            input.dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowDown' }))
            input.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter' }))
            await flushPromises()

            expect(screenText()).toContain('blue')
            expect(urls().at(-1)).toBe(`${LIST_URL}&filter[tag]=t2`)
            await press('Retirer le lien tag')
            expect(addressOf(router)).toBe('/records/items')
        })
    })

    it('tells a problem of its value under its line', async () => {
        await open('/records/items?filter[title][contains]=abc', ({ url }) =>
            url.startsWith('/api/table/items?')
                ? jsonResponse(
                      {
                          code: 'invalid',
                          params: {
                              problems: [{ path: 'filter[title][contains]', code: 'required' }]
                          }
                      },
                      400
                  )
                : undefined
        )

        expect(byLabel('Valeur du filtre 1').closest('li')?.textContent).toContain('Obligatoire.')
    })

    it('says that nothing matches, and offers to remove the conditions, keeping the sort', async () => {
        const { router } = await open(
            '/records/items?sort=-title&filter[title][contains]=zz',
            ({ url }) =>
                url.startsWith('/api/table/items?')
                    ? jsonResponse({ items: [], next: null })
                    : undefined,
            schema
        )

        expect(screenText()).toContain('Aucun enregistrement ne correspond aux filtres.')
        expect(screenText()).toContain('Changez une condition, ou retirez-les.')
        await press('Retirer les filtres')

        expect(router.currentRoute.value.query).toEqual({ sort: '-title' })
        expect(isShown('Valeur du filtre 1')).toBe(false)
    })

    it('offers to remove the conditions only while there are some', async () => {
        await open('/records/items', undefined, schema)
        expect(isShown('Retirer les filtres')).toBe(false)

        await press('Filtrer')
        expect(isShown('Retirer les filtres')).toBe(true)
    })
})
