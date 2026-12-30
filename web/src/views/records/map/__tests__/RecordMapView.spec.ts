import { flushPromises } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import type { FieldDefinition } from '@/api/schema'
import { jsonResponse } from '@/test/fixtures'
import { item, recordsSchema, setupRecords, type Answer } from '@/test/records'
import { byLabel, isShown, press, screenText, selectOf, type } from '@/test/server'
import type { Picked } from '../picking'

const stub = vi.hoisted(() => ({
    mounts: [] as unknown[],
    current: undefined as { bounds?: unknown } | undefined,
    pick: undefined as ((picked: Picked) => void) | undefined
}))

vi.mock('../RecordMap.vue', async () => {
    const { defineComponent, h } = await import('vue')
    return {
        default: defineComponent({
            props: ['bounds'],
            emits: ['pick'],
            setup(props, { emit }) {
                stub.mounts.push(props.bounds)
                stub.current = props
                stub.pick = (picked) => emit('pick', picked)
                return () => h('div')
            }
        })
    }
})

const TILES = '/api/table/items/tiles/'
const LIST = '/api/table/items?'
const READ = '/api/table/items?as=admin&limit=20'
const MAP = '/records/items?view=map&field=place'
const AT = '3.00/48.000000/2.000000'
const BOUNDS: [number, number, number, number] = [2, 48, 3, 49]
const AREA: [number, number, number, number] = [5, 45, 6, 46]
const EXTENT = { bounds: BOUNDS, count: 2 }
const PANEL = 'Enregistrements cliqués'
const UNAVAILABLE =
    'La carte ne peut pas être dressée pour le moment\u00a0; la liste des enregistrements fonctionne.'

const base: FieldDefinition[] = [
    { name: 'title', type: 'text', required: true },
    { name: 'place', type: 'geometry' },
    { name: 'a', type: 'text' },
    { name: 'b', type: 'text' },
    { name: 'c', type: 'text' },
    { name: 'd', type: 'text' },
    { name: 'e', type: 'text' },
    { name: 'f', type: 'text' }
]
const mapped = recordsSchema(base)
const twoPlaces = recordsSchema([...base, { name: 'area', type: 'geometry', shape: 'polygon' }])

const answering =
    (extent: object = EXTENT, items: (url: string) => object[] = () => [item()]): Answer =>
    ({ url }) => {
        if (url.startsWith(TILES)) return jsonResponse(extent)
        if (url.startsWith(LIST)) return jsonResponse({ items: items(url), next: null })
        return undefined
    }

describe('the map of the records', () => {
    const open = setupRecords()

    const openMap = async (path: string, answer: Answer = answering(), schema = mapped) => {
        stub.current = undefined
        const page = await open(path, answer, schema)
        await vi.waitFor(() => expect(stub.current).toBeDefined())
        await flushPromises()
        return page
    }

    const pick = async (picked: Picked) => {
        stub.pick?.(picked)
        await flushPromises()
    }

    const panel = () => byLabel(PANEL)

    const pressIn = async (label: string, within: ParentNode) => {
        byLabel(label, within).click()
        await flushPromises()
    }

    const chooseIn = async (text: string) => {
        const choice = [...panel().querySelectorAll('button')].find(
            (button) => button.textContent.trim() === text
        )
        choice?.click()
        await flushPromises()
    }

    const shownFields = () =>
        [...panel().querySelectorAll('dt')].map((term) => term.textContent.trim())

    describe('the count', () => {
        it.each([
            [1, '1 enregistrement avec une géométrie'],
            [3, '3 enregistrements avec une géométrie']
        ])('says the records with a geometry, %i of them', async (count, text) => {
            await openMap(MAP, answering({ bounds: BOUNDS, count }))

            expect(screenText()).toContain(text)
        })

        it('says that no record has a geometry, and offers no clearing without filters', async () => {
            await openMap(MAP, answering({ bounds: null, count: 0 }))

            expect(screenText()).toContain('Aucun enregistrement n’a de géométrie.')
            expect(isShown('Retirer les filtres')).toBe(false)
        })

        it('says that no geometry is under the filters, and clears them keeping the map', async () => {
            const { router } = await openMap(
                `${MAP}&at=${AT}&filter[title][contains]=abc`,
                answering({ bounds: null, count: 0 })
            )

            expect(screenText()).toContain('Aucune géométrie sous ces filtres.')
            await press('Retirer les filtres')
            expect(router.currentRoute.value.query).toEqual({
                view: 'map',
                field: 'place',
                at: AT
            })
        })

        it('says that no geometry can be placed when there are no bounds', async () => {
            await openMap(MAP, answering({ bounds: null, count: 3 }))

            expect(screenText()).toContain('3 enregistrements avec une géométrie')
            expect(screenText()).toContain(
                'Aucune de ces géométries ne peut être placée sur la carte.'
            )
        })
    })

    describe('the failure of the extent', () => {
        it('says that the map is unavailable, and asks again', async () => {
            let fails = true
            const ok = answering()
            const { urls } = await openMap(MAP, (asked) =>
                fails && asked.url.startsWith(TILES)
                    ? jsonResponse({ code: 'unavailable' }, 503)
                    : ok(asked)
            )

            expect(screenText()).toContain(UNAVAILABLE)
            fails = false
            await press('Réessayer')

            expect(urls().filter((url) => url.startsWith(TILES))).toHaveLength(2)
            expect(screenText()).toContain('2 enregistrements avec une géométrie')
        })

        it('shows the message of another code', async () => {
            await openMap(MAP, (asked) =>
                asked.url.startsWith(TILES) ? jsonResponse({ code: 'internal' }, 500) : undefined
            )

            expect(screenText()).toContain('Le serveur a rencontré une erreur.')
            expect(screenText()).not.toContain(UNAVAILABLE)
        })
    })

    describe('the field', () => {
        it.each([
            { $desc: 'one geometry field', schema: mapped, shown: false },
            { $desc: 'several geometry fields', schema: twoPlaces, shown: true }
        ])('is chosen only with several geometry fields: $desc', async ({ schema, shown }) => {
            await openMap(MAP, answering(), schema)

            expect(isShown('Champ de géométrie montré')).toBe(shown)
        })

        it('names the shape of each geometry field in the choice', async () => {
            await openMap(MAP, answering(), twoPlaces)

            expect(
                [...selectOf('Champ de géométrie montré').options].map(({ textContent }) =>
                    textContent.trim()
                )
            ).toEqual(['place (Point)', 'area (Polygone)'])
        })

        it('asks the extent of the other field, and never keeps the bounds of the former one', async () => {
            const ok = answering()
            const { urls } = await openMap(
                MAP,
                (asked) =>
                    asked.url.startsWith(`${TILES}area`)
                        ? jsonResponse({ bounds: AREA, count: 1 })
                        : ok(asked),
                twoPlaces
            )
            expect(stub.current?.bounds).toEqual(BOUNDS)

            await type('Champ de géométrie montré', 'area')

            expect(urls().at(-1)).toBe(`${TILES}area?as=admin`)
            expect(stub.mounts.at(-1)).toBeNull()
            expect(screenText()).toContain('1 enregistrement avec une géométrie')
            expect(stub.current?.bounds).toEqual(AREA)
        })
    })

    describe('a click on one record', () => {
        it('reads the record under the filters of the list, and shows at most five fields', async () => {
            const { urls } = await openMap(`${MAP}&filter[title][contains]=abc`)

            await pick({ kind: 'records', ids: ['a'] })

            expect(urls().at(-1)).toBe(`${READ}&filter[title][contains]=abc&filter[id][in]=a`)
            expect(shownFields()).toEqual(['a', 'b', 'c', 'd', 'e'])
            expect(isShown('Ouvrir la fiche')).toBe(true)
        })

        it('opens the record with the query of the map kept', async () => {
            const query = {
                view: 'map',
                field: 'place',
                at: AT,
                'filter[title][contains]': 'abc'
            }
            const { router } = await openMap(`${MAP}&at=${AT}&filter[title][contains]=abc`)

            await pick({ kind: 'records', ids: ['a'] })
            await pressIn('Ouvrir la fiche', panel())

            expect(router.currentRoute.value.name).toBe('record')
            expect(router.currentRoute.value.params.id).toBe('a')
            expect(router.currentRoute.value.query).toEqual(query)
        })
    })

    describe('a click on several records', () => {
        it('lists them, shows the one chosen, goes back to the list, and closes', async () => {
            const { urls } = await openMap(
                MAP,
                answering(EXTENT, () => [
                    item({ id: 'a', title: 'one' }),
                    item({ id: 'b', title: 'two' })
                ])
            )

            await pick({ kind: 'records', ids: ['a', 'b'] })

            expect(urls().at(-1)).toBe(`${READ}&filter[id][in]=a&filter[id][in]=b`)
            expect(panel().textContent).toContain('2 enregistrements ici')
            await chooseIn('two')
            expect(isShown('Ouvrir la fiche')).toBe(true)
            await pressIn('Revenir', panel())
            expect(panel().textContent).toContain('2 enregistrements ici')
            await pressIn('Fermer', panel())
            expect(isShown(PANEL)).toBe(false)
        })
    })

    describe('a click on a stack', () => {
        it.each([
            ['degrees', [2.35, 48.85]],
            ['metres', [652000, 6862000]]
        ])(
            'reads the stacked record, then the records in its own rectangle, in %s',
            async (_unit, coordinates) => {
                const place = { type: 'Point', coordinates }
                const { urls } = await openMap(
                    MAP,
                    answering(EXTENT, (url) =>
                        url.includes('bbox')
                            ? [item({ id: 'b', title: 'two' }), item({ id: 'c', title: 'three' })]
                            : [item({ id: 'a', place })]
                    )
                )

                await pick({ kind: 'stacked', id: 'a', count: 5 })

                const [first = '', second = ''] = urls().slice(-2)
                const bbox = `${READ}&filter[place][bbox]=`
                expect(first).toBe(`${READ}&filter[id][in]=a`)
                expect(second.startsWith(bbox)).toBe(true)
                const [west = NaN, south = NaN, east = NaN, north = NaN] = second
                    .slice(bbox.length)
                    .split(',')
                    .map(Number)
                const [x = NaN, y = NaN] = coordinates
                expect(west).toBeLessThan(x)
                expect(x).toBeLessThan(east)
                expect(south).toBeLessThan(y)
                expect(y).toBeLessThan(north)
                expect(east - west).toBeLessThan(1e-6 * Math.max(Math.abs(x), 1))
                expect(panel().textContent).toContain('5 enregistrements ici')
                expect(panel().textContent).toContain('Et 3 autres au même endroit.')
            }
        )

        it('asks the record alone when it has no geometry', async () => {
            const { urls } = await openMap(
                MAP,
                answering(EXTENT, () => [item({ id: 'a', title: 'one' })])
            )

            await pick({ kind: 'stacked', id: 'a', count: 2 })

            expect(urls().slice(-2)).toEqual([
                `${READ}&filter[id][in]=a`,
                `${READ}&filter[id][in]=a`
            ])
            expect(panel().textContent).toContain('Et 1 autre au même endroit.')
        })

        it('counts the larger of the stack and the records read, and tells none unlisted', async () => {
            await openMap(
                MAP,
                answering(EXTENT, (url) =>
                    url.includes('bbox')
                        ? [item({ id: 'b' }), item({ id: 'c' }), item({ id: 'd' })]
                        : [item({ id: 'a', place: { type: 'Point', coordinates: [2.35, 48.85] } })]
                )
            )

            await pick({ kind: 'stacked', id: 'a', count: 2 })

            expect(panel().textContent).toContain('3 enregistrements ici')
            expect(panel().textContent).not.toContain('au même endroit')
        })
    })

    describe('the measures of the clicked record', () => {
        const LABEL = 'Informations sur la géométrie'
        const POINT_VALUE = { type: 'Point', coordinates: [2.35, 48.85] }
        const measured: Answer = ({ url }) =>
            url === '/api/geometry/measure'
                ? jsonResponse({
                      length: null,
                      area: null,
                      perimeter: null,
                      position: [2.35, 48.85]
                  })
                : undefined
        const withMeasures = (items?: (url: string) => object[]): Answer => {
            const listing = answering(EXTENT, items)
            return (asked) => listing(asked) ?? measured(asked)
        }

        it('offers the measures of the one record clicked, when it has a geometry', async () => {
            await openMap(
                MAP,
                withMeasures(() => [item({ place: POINT_VALUE })])
            )

            await pick({ kind: 'records', ids: ['a'] })

            expect(isShown(LABEL)).toBe(true)
        })

        it('offers no measures for a list of several records', async () => {
            await openMap(
                MAP,
                withMeasures(() => [
                    item({ id: 'a', place: POINT_VALUE }),
                    item({ id: 'b', place: POINT_VALUE })
                ])
            )

            await pick({ kind: 'records', ids: ['a', 'b'] })

            expect(isShown(LABEL)).toBe(false)
        })

        it('disables the measures of a record without geometry', async () => {
            await openMap(
                MAP,
                withMeasures(() => [item({ place: null })])
            )

            await pick({ kind: 'records', ids: ['a'] })

            expect(byLabel(LABEL, panel()).hasAttribute('disabled')).toBe(true)
        })

        it('closes its panel on Escape and leaves the record panel open', async () => {
            await openMap(
                MAP,
                withMeasures(() => [item({ place: POINT_VALUE })])
            )
            await pick({ kind: 'records', ids: ['a'] })
            await pressIn(LABEL, panel())

            expect(panel().querySelector('[data-geometry-measures]')).not.toBeNull()
            byLabel(LABEL, panel()).dispatchEvent(
                new KeyboardEvent('keydown', { key: 'Escape', bubbles: true })
            )
            await flushPromises()

            expect(panel().querySelector('[data-geometry-measures]')).toBeNull()
            expect(isShown(PANEL)).toBe(true)
            expect(isShown('Ouvrir la fiche')).toBe(true)
        })
    })

    it('closes the panel when the filters change', async () => {
        const { router } = await openMap(`${MAP}&filter[title][contains]=abc`)
        await pick({ kind: 'records', ids: ['a'] })
        expect(isShown(PANEL)).toBe(true)

        await router.push(`${MAP}&filter[title][contains]=xyz`)
        await flushPromises()

        expect(isShown(PANEL)).toBe(false)
    })

    it('shows the failure of a read of the panel, and reads again', async () => {
        let fails = true
        const ok = answering()
        await openMap(MAP, (asked) =>
            fails && asked.url.startsWith(LIST)
                ? jsonResponse({ code: 'internal' }, 500)
                : ok(asked)
        )

        await pick({ kind: 'records', ids: ['a'] })
        expect(screenText()).toContain('Le serveur a rencontré une erreur.')

        fails = false
        await pressIn('Réessayer', panel())
        expect(isShown('Ouvrir la fiche')).toBe(true)
    })
})
