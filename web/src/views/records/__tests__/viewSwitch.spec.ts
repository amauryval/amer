import { flushPromises } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import { jsonResponse } from '@/test/fixtures'
import { included, item, recordsSchema, setupRecords, type Answer } from '@/test/records'
import { isShown, press, type } from '@/test/server'
import { recentChanges } from '../recentChanges'

vi.mock('../map/RecordMap.vue', () => ({ default: { render: () => null } }))

const TILES = '/api/table/items/tiles/'
const MAP = '/records/items?view=map&field=place'
const AT = '3.00/48.000000/2.000000'

const geo = recordsSchema([
    { name: 'title', type: 'text', required: true },
    { name: 'place', type: 'geometry' }
])

const emptyMap: Answer = ({ url }) =>
    url.startsWith(TILES) ? jsonResponse({ bounds: null, count: 0 }) : undefined

const holding =
    (id: string, method: string, reply: Response): Answer =>
    (asked) => {
        if (asked.method === method) return reply
        if (asked.method === 'GET' && asked.url.startsWith(`/api/table/items/${id}`))
            return jsonResponse({ item: item({ id }), included })
        return undefined
    }

describe('the switch between the list and the map', () => {
    const open = setupRecords()

    it.each([
        { $desc: 'a table with a geometry field', path: '/records/items', shown: true },
        { $desc: 'a table without one', path: '/records/tags', shown: false }
    ])('is shown for $desc only', async ({ path, shown }) => {
        await open(path, undefined, geo)

        expect(isShown('Carte')).toBe(shown)
        expect(isShown('Liste')).toBe(shown)
    })

    it('puts view=map in the address, and takes it out to go back to the list', async () => {
        const { router, urls } = await open('/records/items', emptyMap, geo)

        await press('Carte')
        expect(router.currentRoute.value.query).toEqual({ view: 'map' })
        await vi.waitFor(() => expect(urls().some((url) => url.startsWith(TILES))).toBe(true))
        await press('Liste')
        expect(router.currentRoute.value.query).toEqual({})
    })

    it('makes no list request in the map view', async () => {
        const { urls } = await open(MAP, emptyMap, geo)

        await vi.waitFor(() => expect(urls().some((url) => url.startsWith(TILES))).toBe(true))
        expect(urls().some((url) => url.includes('limit=50'))).toBe(false)
    })

    it.each([
        {
            $desc: 'the list',
            path: `/records/items?field=place&at=${AT}`,
            kept: { field: 'place', at: AT }
        },
        {
            $desc: 'the map',
            path: `${MAP}&at=${AT}`,
            kept: { view: 'map', field: 'place', at: AT }
        }
    ])(
        'keeps the view, the field and the place when the filters change, in $desc',
        async ({ path, kept }) => {
            const { router } = await open(path, emptyMap, geo)
            await vi.waitFor(() => expect(isShown('Filtrer')).toBe(true))

            await press('Filtrer')
            expect(router.currentRoute.value.query).toEqual(kept)

            vi.useFakeTimers()
            await type('Valeur du filtre 1', 'one')
            await vi.advanceTimersByTimeAsync(300)
            await flushPromises()
            expect(router.currentRoute.value.query).toMatchObject(kept)
            expect(
                Object.keys(router.currentRoute.value.query).some((name) =>
                    name.startsWith('filter[')
                )
            ).toBe(true)

            await press('Retirer les filtres')
            expect(router.currentRoute.value.query).toEqual(kept)
        }
    )

    it('names the way back of a form opened from the map Carte, and keeps the query', async () => {
        const query = {
            view: 'map',
            field: 'place',
            at: AT,
            'filter[title][contains]': 'abc'
        }
        const { router } = await open(
            `/records/items/a?view=map&field=place&at=${AT}&filter[title][contains]=abc`,
            undefined,
            geo
        )

        await press('Carte')

        expect(router.currentRoute.value.name).toBe('records-table')
        expect(router.currentRoute.value.query).toEqual(query)
    })

    it('notes the record created', async () => {
        await open(
            '/new-record/items',
            ({ method }) =>
                method === 'POST' ? jsonResponse({ item: item({ id: 'new' }) }, 201) : undefined,
            geo
        )

        await type('title (obligatoire)', 'one')
        await press('Enregistrer')

        expect(recentChanges('items').ids).toContain('new')
    })

    it('notes the record updated', async () => {
        await open(
            '/records/items/u',
            holding(
                'u',
                'PATCH',
                jsonResponse({ item: item({ id: 'u', title: 'two', _version: 2 }) })
            ),
            geo
        )

        await type('title (obligatoire)', 'two')
        await press('Enregistrer')

        expect(recentChanges('items').ids).toContain('u')
    })

    it('notes the record deleted', async () => {
        await open(
            '/records/items/d',
            holding('d', 'DELETE', new Response(null, { status: 204 })),
            geo
        )

        await press('Supprimer')
        await press('Confirmer')

        expect(recentChanges('items').ids).toContain('d')
    })
})
