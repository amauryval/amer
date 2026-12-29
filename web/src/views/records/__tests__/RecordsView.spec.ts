import { flushPromises } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import { formatNumber } from '@/i18n/formats'
import { jsonResponse } from '@/test/fixtures'
import { item, recordsSchema, setupRecords, type Answer } from '@/test/records'
import {
    byLabel,
    dialog,
    isShown,
    makeSchema,
    makeTable,
    press,
    screenText,
    type
} from '@/test/server'

const conflict = (current: object) => jsonResponse({ code: 'conflict', params: { current } }, 409)

const counted = makeSchema({
    items: makeTable({ fields: [{ name: 'title', type: 'text' }], records: 1284 }),
    tags: makeTable({ fields: [{ name: 'label', type: 'text' }] })
})
const numbered = recordsSchema([
    { name: 'title', type: 'text', required: true },
    { name: 'n', type: 'decimal' }
])

describe('RecordsView', () => {
    const open = setupRecords()

    describe('the list', () => {
        it('shows the values as one reads them', async () => {
            const { urls } = await open('/records/items')

            expect(urls()).toEqual(['/api/table/items?as=admin&include=tag&limit=50'])
            const row = document.querySelector('tbody tr')
            expect(row?.querySelector('th[scope="row"]')?.textContent.trim()).toBe('one')
            const cells = [...(row?.querySelectorAll('td') ?? [])].map((cell) =>
                cell.textContent.trim()
            )
            expect(cells.slice(0, 2)).toEqual(['Oui', 'red'])
            expect(byLabel('Modifier one').getAttribute('href')).toBe('/records/items/a')
            expect(screenText()).not.toContain('shape')
        })

        it('opens a record from anywhere on its row', async () => {
            const { router } = await open('/records/items')
            document
                .querySelector('tbody td:last-child')
                ?.dispatchEvent(new MouseEvent('click', { bubbles: true }))
            await flushPromises()

            expect(router.currentRoute.value.fullPath).toBe('/records/items/a')
            expect(byLabel('title (obligatoire)')).toHaveProperty('value', 'one')
        })

        it('goes to the next page and back, and keeps the page on return', async () => {
            const { router, urls } = await open('/records/items', ({ url }) => {
                if (!url.startsWith('/api/table/items?')) return undefined
                return url.includes('cursor=c2')
                    ? jsonResponse({ items: [item({ id: 'b', title: 'two' })], next: null })
                    : jsonResponse({ items: [item()], next: 'c2' })
            })
            await press('Page suivante')
            expect(screenText()).toContain('two')
            expect(byLabel('Page suivante')).toHaveProperty('disabled', true)

            await router.push('/records/items/b')
            await flushPromises()
            await router.push('/records/items')
            await flushPromises()
            expect(screenText()).toContain('Page 2')
            expect(urls().at(-1)).toContain('cursor=c2')
            await press('Page précédente')
            expect(screenText()).toContain('Page 1')
        })

        it('says that a table is empty', async () => {
            await open('/records/items', ({ url }) =>
                url.startsWith('/api/table/items?')
                    ? jsonResponse({ items: [], next: null })
                    : undefined
            )

            expect(screenText()).toContain('Aucun enregistrement')
            expect(isShown('Créer un enregistrement')).toBe(true)
        })

        it('names each record by a link to it, on its first cell', async () => {
            await open('/records/items')

            const link = document.querySelector('tbody th[scope="row"] a')
            expect(link?.getAttribute('href')).toBe('/records/items/a')
            expect(link?.textContent.trim()).toBe('one')
        })

        it('counts the records of the table in the pager', async () => {
            await open('/records/items', undefined, counted)

            expect(screenText()).toContain(`1–1 sur ${formatNumber(1284)}`)
        })

        it('shows only the number of the page when a filter is set', async () => {
            await open('/records/items?filter[title][contains]=one', undefined, counted)

            expect(screenText()).toContain('Page 1')
            expect(screenText()).not.toContain('sur')
        })

        it('aligns a number at the right of its column, with every digit', async () => {
            await open(
                '/records/items',
                ({ url }) =>
                    url.startsWith('/api/table/items?')
                        ? jsonResponse({ items: [item({ n: '90071992547409931' })], next: null })
                        : undefined,
                numbered
            )
            const index = [...document.querySelectorAll('thead th')].findIndex(
                (th) => th.textContent.trim() === 'n'
            )
            const cell = document.querySelector('tbody tr')?.children[index]

            expect(cell?.classList.contains('text-right')).toBe(true)
            expect(cell?.textContent.replace(/\D/g, '')).toBe('90071992547409931')
        })

        it('has one create button and no toolbar when the table is empty', async () => {
            await open('/records/items', ({ url }) =>
                url.startsWith('/api/table/items?')
                    ? jsonResponse({ items: [], next: null })
                    : undefined
            )

            const creates = [...document.querySelectorAll('a')].filter((link) =>
                link.textContent.includes('Créer un enregistrement')
            )
            expect(creates).toHaveLength(1)
            expect(isShown('Filtrer')).toBe(false)
        })

        it('shows a failure, and reads again', async () => {
            let fails = true
            await open('/records/items', ({ url }) =>
                fails && url.startsWith('/api/table/')
                    ? jsonResponse({ code: 'internal' }, 500)
                    : undefined
            )
            expect(screenText()).toContain('Le serveur a rencontré une erreur.')

            fails = false
            await press('Réessayer')
            expect(screenText()).toContain('one')
        })
    })

    describe('the form', () => {
        it('creates with what was typed alone, then shows the record', async () => {
            const { changes, router } = await open('/new-record/items', ({ method }) =>
                method === 'POST' ? jsonResponse({ item: item() }, 201) : undefined
            )
            await type('title (obligatoire)', 'one\ntwo')
            await press('Enregistrer')

            expect(changes()).toEqual([
                { method: 'POST', url: '/api/table/items?as=admin', body: { title: 'one\ntwo' } }
            ])
            expect(router.currentRoute.value.fullPath).toBe('/records/items/a')
            expect(screenText()).toContain('Enregistrement créé.')
        })

        it('sends the fields changed, over the version read', async () => {
            const { changes } = await open('/records/items/a', ({ method }) =>
                method === 'PATCH'
                    ? jsonResponse({ item: item({ done: null, _version: 2 }) })
                    : undefined
            )
            await type('done', '')
            await press('Enregistrer')

            expect(changes()).toEqual([
                {
                    method: 'PATCH',
                    url: '/api/table/items/a?as=admin',
                    body: { done: null, _version: 1 }
                }
            ])
            expect(isShown('Annuler les modifications')).toBe(false)
        })

        it('holds Save, and sends nothing, when nothing changed', async () => {
            const { changes } = await open('/records/items/a')

            expect(byLabel('Enregistrer')).toHaveProperty('disabled', true)
            expect(changes()).toEqual([])
        })

        it('shows a refusal beside its field until it is typed again', async () => {
            const problems = [{ path: 'title', code: 'required' }]
            await open('/records/items/a', ({ method }) =>
                method === 'PATCH'
                    ? jsonResponse({ code: 'invalid', params: { problems } }, 400)
                    : undefined
            )
            await type('title (obligatoire)', '')
            await press('Enregistrer')
            expect(screenText()).toContain('Obligatoire.')

            await type('title (obligatoire)', 'two')
            expect(screenText()).not.toContain('Obligatoire.')
        })

        it('tells the code of a hook of the project', async () => {
            await open('/records/items/a', ({ method }) =>
                method === 'PATCH' ? jsonResponse({ code: 'too_late' }, 422) : undefined
            )
            await type('title (obligatoire)', 'two')
            await press('Enregistrer')

            expect(screenText()).toContain('too_late')
        })

        it('says that a record does not exist', async () => {
            await open('/records/items/z', ({ url }) =>
                url.startsWith('/api/table/items/z')
                    ? jsonResponse({ code: 'not_found' }, 404)
                    : undefined
            )

            expect(screenText()).toContain('Enregistrement introuvable')
        })
    })

    describe('a conflict', () => {
        const meet = async () => {
            const current = item({ title: 'theirs', done: false, _version: 5 })
            const page = await open('/records/items/a', ({ method, body }) => {
                if (method !== 'PATCH') return undefined
                const over = typeof body === 'object' && body !== null && '_version' in body
                return over && body._version === 5
                    ? jsonResponse({ item: item({ title: 'mine', done: false, _version: 6 }) })
                    : conflict(current)
            })
            await type('title (obligatoire)', 'mine')
            await press('Enregistrer')
            return page
        }

        it('shows both versions, field by field', async () => {
            await meet()

            expect(dialog()?.textContent).toMatch(/title\s*En place\s*theirs\s*Saisi\s*mine/)
            expect(dialog()?.textContent).toMatch(/done\s*En place\s*Non\s*Avant\s*Oui/)
        })

        it('keeps what was typed over the version in place', async () => {
            const { changes } = await meet()
            await press('Garder ma saisie')

            expect(changes()[1]?.body).toEqual({ title: 'mine', _version: 5 })
            expect(dialog()).toBeNull()
        })

        it('takes the record as it is', async () => {
            const { changes } = await meet()
            await press('Prendre l’enregistrement tel qu’il est')

            expect(byLabel('title (obligatoire)')).toHaveProperty('value', 'theirs')
            expect(changes()).toHaveLength(1)
        })
    })

    describe('a deletion', () => {
        const remove = async (answer: () => Response) => {
            const page = await open('/records/items/a', ({ method }) =>
                method === 'DELETE' ? answer() : undefined
            )
            await press('Supprimer')
            expect(dialog()?.textContent).toContain('«\u00a0one\u00a0»')
            await press('Confirmer')
            return page
        }

        it('is confirmed, then shows the list', async () => {
            const { changes, router } = await remove(() => new Response(null, { status: 204 }))

            expect(changes().map(({ url }) => url)).toEqual([
                '/api/table/items/a?as=admin&_version=1'
            ])
            expect(router.currentRoute.value.fullPath).toBe('/records/items')
        })

        it.each([
            [
                'still pointed at',
                { code: 'referenced', params: { table: 'notes', field: 'item' } },
                409,
                'notes'
            ],
            [
                'changed meanwhile',
                { code: 'conflict', params: { current: item({ title: 'new' }) } },
                409,
                'n’a pas été supprimé'
            ],
            ['already gone', { code: 'not_found' }, 404, 'a été supprimé entre-temps']
        ])('of a record %s is told', async (_name, failure, status, text) => {
            await remove(() => jsonResponse(failure, status))

            expect(screenText()).toContain(text)
        })
    })

    describe('a relation', () => {
        const search: Answer = ({ url }) =>
            url.startsWith('/api/table/tags?')
                ? jsonResponse({
                      items: [
                          { id: 't2', label: 'blue' },
                          { id: 't3', label: 'cyan' }
                      ],
                      next: null
                  })
                : undefined

        it('is chosen among the labels containing what is typed', async () => {
            const { urls, changes } = await open('/records/items/a', search)
            expect(screenText()).toContain('red')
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
            await press('Enregistrer')
            expect(changes()[0]?.body).toEqual({ tag: 't2', _version: 1 })
        })

        it('says Aucun while no record is held', async () => {
            await open('/records/items/a', ({ method, url }) =>
                method === 'GET' && url.startsWith('/api/table/items/')
                    ? jsonResponse({ item: item({ tag: null }) })
                    : undefined
            )

            expect(
                [...document.querySelectorAll('span')].some(
                    (span) => span.textContent.trim() === 'Aucun'
                )
            ).toBe(true)
        })

        it('is withdrawn', async () => {
            const { changes } = await open('/records/items/a')
            await press('Retirer le lien tag')
            await press('Enregistrer')

            expect(changes()[0]?.body).toEqual({ tag: null, _version: 1 })
        })
    })

    it('asks before leaving what is not saved', async () => {
        const { router } = await open('/records/items/a')
        await type('title (obligatoire)', 'two')
        void router.push('/records/items')
        await flushPromises()

        expect(dialog()?.textContent).toContain('Les abandonner')
        expect(router.currentRoute.value.fullPath).toBe('/records/items/a')
    })
})
