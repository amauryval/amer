import { flushPromises } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { FileColumn } from '@/api/dataFiles'
import { jsonResponse } from '@/test/fixtures'
import { addressOf } from '@/test/records'
import {
    COLUMNS_URL,
    type DataAnswer,
    FILE,
    ROWS,
    row,
    setupDataFiles,
    table
} from '@/test/dataFiles'
import { byLabel, isShown, NBSP, pick, press, screenText, type } from '@/test/server'
import type { MapContent } from '@/views/records/map/geometryLayers'
import type { Picked } from '@/views/records/map/picking'

const stub = vi.hoisted(() => ({
    current: undefined as { content?: MapContent; bounds?: unknown; revision?: number } | undefined,
    pick: undefined as ((picked: Picked) => void) | undefined,
    unsupported: undefined as (() => void) | undefined,
    failed: undefined as (() => void) | undefined
}))

vi.mock('@/views/records/map/TileMap.vue', async () => {
    const { defineComponent, h } = await import('vue')
    return {
        default: defineComponent({
            props: ['content', 'bounds', 'revision'],
            emits: ['pick', 'unsupported', 'failed'],
            setup(props, { emit }) {
                stub.current = props
                stub.pick = (picked) => emit('pick', picked)
                stub.unsupported = () => emit('unsupported')
                stub.failed = () => emit('failed')
                return () => h('div')
            }
        })
    }
})

const PATH = '/files/a/data'
const MAP = `${PATH}?view=map&field=place`
const TILES = `${FILE}/tiles/place`
const PANEL = 'Lignes cliquées'
const TOO_LONG =
    'La lecture a pris trop de temps. Ajoutez un filtre, ou remplacez le fichier par un Parquet.'
const UNAVAILABLE = `La carte ne peut pas être dressée pour le moment${NBSP}; la liste des lignes fonctionne.`
const PARTIAL = 'Une partie de la carte n’a pas pu être dressée.'
const title: FileColumn = { name: 'title', type: 'text', found: 'text' }
const place: FileColumn = { name: 'place', type: 'geometry', found: 'geometry', srid: 4326 }
const point = (x: number, y: number) => ({ type: 'Point', coordinates: [x, y] })
const BOUNDS: [number, number, number, number] = [2, 48, 3, 49]
const EXTENT = { bounds: BOUNDS, count: 2 }
const firstPage = [
    row({ place: point(2.35, 48.85) }),
    row({ title: 'two', place: point(2.36, 48.86) })
]
const stacked = Array.from({ length: 20 }, (_, n) => row({ title: `stacked ${n}` }))

const served =
    (
        columns: FileColumn[] = [title, place],
        items: object[] = firstPage,
        extent: object = EXTENT
    ): DataAnswer =>
    ({ url }) => {
        if (url === COLUMNS_URL) return jsonResponse(table({ columns, rows: 3 }))
        if (url.startsWith(TILES)) return jsonResponse(extent)
        if (url.startsWith(`${FILE}/rows/`)) return jsonResponse(row({ place: point(2.35, 48.85) }))
        if (!url.startsWith(ROWS)) return undefined
        if (url.includes('bbox')) return jsonResponse({ items: stacked, next: null })
        return url.includes('cursor=c2')
            ? jsonResponse({
                  items: [row({ title: 'three', place: point(2.4, 48.9) })],
                  next: null
              })
            : jsonResponse({ items, next: 'c2' })
    }

const terms = (panel: HTMLElement) =>
    [...panel.querySelectorAll('dt')].map((term) => term.textContent.trim())

describe('the map of a data file', () => {
    const open = setupDataFiles()

    beforeEach(() => {
        stub.current = undefined
        stub.pick = undefined
        stub.unsupported = undefined
        stub.failed = undefined
    })

    const openMap = async (path: string, answer: DataAnswer = served()) => {
        const page = await open(path, answer)
        await vi.waitFor(() => expect(stub.current).toBeDefined())
        await flushPromises()
        return page
    }

    const clickOn = async (picked: Picked) => {
        stub.pick?.(picked)
        await flushPromises()
    }

    it.each([
        { $desc: 'no geometry column', columns: [title], shown: false },
        { $desc: 'a geometry column', columns: [title, place], shown: true }
    ])(
        'is offered with the list only given a geometry column: $desc',
        async ({ columns, shown }) => {
            await open(PATH, served(columns))

            expect(isShown('Affichage des enregistrements')).toBe(shown)
        }
    )

    it('shows no pager on the map, and the pager back on the list', async () => {
        const { router } = await openMap(MAP)

        expect(isShown('Page suivante')).toBe(false)
        await router.push(PATH)

        await vi.waitFor(() => expect(isShown('Page suivante')).toBe(true))
    })

    it('asks the tiles of the geometry, and gives them to the map with the rows named', async () => {
        const { urls } = await openMap(MAP)

        expect(urls()).toContain(`${TILES}?as=admin`)
        expect(stub.current?.content).toMatchObject({
            field: 'place',
            records: `${window.location.origin}${TILES}/{z}/{x}/{y}?as=admin`,
            naming: { property: 'row', type: 'number' }
        })
    })

    it('asks the tiles under the filters', async () => {
        const { urls } = await openMap(`${MAP}&filter[title][contains]=abc`)

        expect(urls()).toContain(`${TILES}?as=admin&filter[title][contains]=abc`)
        expect(decodeURIComponent(stub.current?.content?.records ?? '')).toBe(
            `${window.location.origin}${TILES}/{z}/{x}/{y}?as=admin&filter[title][contains]=abc`
        )
    })

    it.each([
        { $desc: 'a null code', srid: null },
        { $desc: 'no code', srid: undefined }
    ])('says the rows cannot be placed without a code EPSG: $desc', async ({ srid }) => {
        const { urls } = await open(MAP, served([title, { ...place, srid }]))

        await vi.waitFor(() =>
            expect(screenText()).toContain(
                `Ces géométries n’ont pas de code EPSG${NBSP}: la carte ne sait pas où les placer.`
            )
        )
        expect(urls().some((url) => url.startsWith(TILES))).toBe(false)
        expect(stub.current).toBeUndefined()
    })

    it('says the projection is not known, and draws no map', async () => {
        const ok = served([title, { ...place, srid: 9999 }])
        await open(MAP, (asked) =>
            asked.url.startsWith(TILES)
                ? jsonResponse({ code: 'unknown_srid', params: { srid: 9999 } }, 422)
                : ok(asked)
        )

        await vi.waitFor(() =>
            expect(screenText()).toContain(
                `La projection EPSG:9999 n’est pas connue${NBSP}: pas de carte.`
            )
        )
        expect(stub.current).toBeUndefined()
    })

    it.each([
        [1, '1 ligne avec une géométrie'],
        [3, '3 lignes avec une géométrie']
    ])('says the rows with a geometry, %i of them', async (count, text) => {
        await openMap(MAP, served(undefined, undefined, { bounds: BOUNDS, count }))

        expect(screenText()).toContain(text)
    })

    it('says that no row has a geometry, and offers no clearing without filters', async () => {
        await openMap(MAP, served(undefined, undefined, { bounds: null, count: 0 }))

        expect(screenText()).toContain('Aucune ligne n’a de géométrie.')
        expect(isShown('Retirer les filtres')).toBe(false)
    })

    it('says that no geometry is under the filters, and clears them keeping the map', async () => {
        const { router } = await openMap(
            `${MAP}&from=/records/items&filter[title][contains]=abc`,
            served(undefined, undefined, { bounds: null, count: 0 })
        )

        expect(screenText()).toContain('Aucune géométrie sous ces filtres.')
        await press('Retirer les filtres')

        expect(router.currentRoute.value.query).toEqual({
            view: 'map',
            field: 'place',
            from: '/records/items'
        })
    })

    it('reads the row clicked, shows it without its geometry, and goes to the next and back', async () => {
        const { urls } = await openMap(MAP)

        await clickOn({ kind: 'records', ids: ['7', '9'] })

        expect(urls()).toContain(`${FILE}/rows/7?as=admin`)
        expect(byLabel(PANEL).textContent).toContain('Ligne 7 du fichier')
        expect(terms(byLabel(PANEL))).toEqual(['title'])
        expect(stub.current?.content?.selected).toEqual(['7', '9'])

        await press('Ligne cliquée suivante')
        expect(urls().at(-1)).toBe(`${FILE}/rows/9?as=admin`)
        expect(byLabel(PANEL).textContent).toContain('Ligne 9 du fichier')

        await press('Ligne cliquée précédente')
        expect(urls().filter((url) => url === `${FILE}/rows/7?as=admin`)).toHaveLength(1)
        expect(byLabel(PANEL).textContent).toContain('Ligne 7 du fichier')
    })

    it('gathers the rows of a stack in its own rectangle, and says how many are not listed', async () => {
        const { urls } = await openMap(MAP)

        await clickOn({ kind: 'stacked', id: '3', count: 25 })

        expect(urls().slice(-2)[0]).toBe(`${FILE}/rows/3?as=admin`)
        expect(urls().at(-1)?.startsWith(`${ROWS}as=admin&limit=20&filter[place][bbox]=`)).toBe(
            true
        )
        expect(byLabel(PANEL).textContent).toContain('Ligne au même endroit')
        expect(byLabel(PANEL).textContent).toContain('Et 5 autres au même endroit.')
    })

    it('shows the failure of a row, and reads it again', async () => {
        let fails = true
        const ok = served()
        await openMap(MAP, (asked) =>
            fails && asked.url.startsWith(`${FILE}/rows/7?`)
                ? jsonResponse({ code: 'too_long' }, 422)
                : ok(asked)
        )

        await clickOn({ kind: 'records', ids: ['7'] })
        expect(byLabel(PANEL).textContent).toContain(TOO_LONG)

        fails = false
        await press('Réessayer')

        expect(byLabel(PANEL).textContent).toContain('Ligne 7 du fichier')
    })

    it('closes the panel when the filters change', async () => {
        const { router } = await openMap(`${MAP}&filter[title][contains]=abc`)
        await clickOn({ kind: 'records', ids: ['7'] })
        expect(isShown(PANEL)).toBe(true)

        await router.push(`${MAP}&filter[title][contains]=xyz`)
        await flushPromises()

        expect(isShown(PANEL)).toBe(false)
    })

    it('closes the panel when the file is read again', async () => {
        await openMap(MAP)
        await clickOn({ kind: 'records', ids: ['7'] })

        await press('Relire le fichier')
        await flushPromises()

        expect(isShown(PANEL)).toBe(false)
    })

    it('closes the panel with its close button', async () => {
        await openMap(MAP)
        await clickOn({ kind: 'records', ids: ['7'] })

        byLabel('Fermer', byLabel(PANEL)).click()
        await flushPromises()

        expect(isShown(PANEL)).toBe(false)
    })

    it.each([
        { $desc: 'unavailable', status: 503, code: 'unavailable', text: UNAVAILABLE },
        { $desc: 'too long', status: 422, code: 'too_long', text: TOO_LONG }
    ])('says the map cannot be drawn, $desc, and asks again', async ({ status, code, text }) => {
        let fails = true
        const ok = served()
        const { urls } = await openMap(MAP, (asked) =>
            fails && asked.url.startsWith(TILES) ? jsonResponse({ code }, status) : ok(asked)
        )

        expect(screenText()).toContain(text)
        fails = false
        await press('Réessayer')

        expect(urls().filter((url) => url.startsWith(TILES))).toHaveLength(2)
        expect(screenText()).not.toContain(text)
    })

    it('says part of the map could not be drawn, and asks again', async () => {
        const { urls } = await openMap(MAP)

        stub.failed?.()
        await flushPromises()
        expect(screenText()).toContain(PARTIAL)

        await press('Réessayer')

        expect(urls().filter((url) => url.startsWith(TILES))).toHaveLength(2)
        expect(screenText()).not.toContain(PARTIAL)
    })

    it('says the browser cannot draw the map, and that the list still works', async () => {
        await openMap(MAP)

        stub.unsupported?.()
        await flushPromises()

        expect(screenText()).toContain(
            `Ce navigateur ne peut pas dessiner la carte (WebGL${NBSP}2 absent). La liste des lignes fonctionne.`
        )
    })

    it('keeps the map, its field and the from when a filter is added', async () => {
        const { router } = await openMap(`${MAP}&from=/records/items`)

        await press('Filtrer')
        await pick('Champ du filtre 1', 'title')
        await pick('Condition du filtre 1', 'contient')
        await type('Valeur du filtre 1', 'o')

        await vi.waitFor(() => expect(addressOf(router)).toContain('filter[title][contains]=o'))
        expect(addressOf(router)).toContain('view=map')
        expect(addressOf(router)).toContain('field=place')
        expect(addressOf(router)).toContain('from=/records/items')
    })
})
