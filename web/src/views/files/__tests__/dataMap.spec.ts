import { flushPromises } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { FileColumn } from '@/api/dataFiles'
import { jsonResponse } from '@/test/fixtures'
import { addressOf } from '@/test/records'
import { COLUMNS_URL, type DataAnswer, ROWS, row, setupDataFiles, table } from '@/test/dataFiles'
import { byLabel, isShown, NBSP, pick, press, screenText, type } from '@/test/server'

const stub = vi.hoisted(() => ({
    current: undefined as { features?: { properties: { id: string } }[] } | undefined,
    pick: undefined as ((ids: string[]) => void) | undefined,
    unsupported: undefined as (() => void) | undefined
}))

vi.mock('../RowsLayer.vue', async () => {
    const { defineComponent, h } = await import('vue')
    return {
        default: defineComponent({
            props: ['background', 'features', 'bounds', 'selected'],
            emits: ['pick', 'silent', 'unsupported'],
            setup(props, { emit }) {
                stub.current = props
                stub.pick = (ids) => emit('pick', ids)
                stub.unsupported = () => emit('unsupported')
                return () => h('div')
            }
        })
    }
})

const PATH = '/files/a/data'
const MAP = `${PATH}?view=map&field=place`
const title: FileColumn = { name: 'title', type: 'text', found: 'text' }
const place: FileColumn = { name: 'place', type: 'geometry', found: 'geometry', srid: 4326 }
const point = (x: number, y: number) => ({ type: 'Point', coordinates: [x, y] })
const firstPage = [
    row({ place: point(2.35, 48.85) }),
    row({ title: 'two', place: point(2.36, 48.86) })
]

const served =
    (columns: FileColumn[] = [title, place], items: object[] = firstPage): DataAnswer =>
    ({ url }) => {
        if (url === COLUMNS_URL) return jsonResponse(table({ columns, rows: 3 }))
        if (!url.startsWith(ROWS)) return undefined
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
    })

    const openMap = async (path: string, answer: DataAnswer = served()) => {
        const page = await open(path, answer)
        await vi.waitFor(() => expect(stub.current).toBeDefined())
        await flushPromises()
        return page
    }

    const featureIds = () => stub.current?.features?.map(({ properties }) => properties.id)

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

    it('says the map shows the rows of page 1 of the list, and only them', async () => {
        await openMap(MAP)

        expect(screenText()).toContain(
            'La carte montre les lignes de la page 1 de la liste, et elles seules.'
        )
        expect(featureIds()).toEqual(['0', '1'])
    })

    it('keeps the pager, and shows the rows of the next page with its number', async () => {
        await openMap(MAP)

        await press('Page suivante')

        expect(screenText()).toContain(
            'La carte montre les lignes de la page 2 de la liste, et elles seules.'
        )
        expect(featureIds()).toEqual(['0'])
    })

    it.each([
        {
            $desc: 'without a code EPSG',
            srid: null,
            text: `Ces géométries n’ont pas de code EPSG${NBSP}: la carte ne sait pas où les placer.`
        },
        {
            $desc: 'of a projection not drawn',
            srid: 9999,
            text: `L’administration ne dessine pas la projection EPSG:9999${NBSP}: pas de carte.`
        }
    ])('says the map cannot place the rows, $desc', async ({ srid, text }) => {
        await open(MAP, served([title, { ...place, srid }]))

        await vi.waitFor(() => expect(screenText()).toContain(text))
        expect(stub.current).toBeUndefined()
    })

    it('says no row of the page has a geometry to place', async () => {
        await openMap(MAP, served([title, place], [row(), row({ title: 'two' })]))

        expect(screenText()).toContain(
            'Aucune ligne de cette page n’a de géométrie à placer sur la carte.'
        )
        expect(featureIds()).toEqual([])
    })

    it('shows the row picked, its rank in the page, and every column but the geometry', async () => {
        await openMap(MAP)

        stub.pick?.(['0'])
        await flushPromises()

        const panel = byLabel('Lignes cliquées')
        expect(panel.textContent).toContain('Ligne 1 de la page')
        expect(terms(panel)).toEqual(['title'])
        expect(panel.textContent).toContain('one')
        expect(isShown('Ligne cliquée suivante')).toBe(false)
    })

    it('goes from one picked row to the next, and back', async () => {
        await openMap(MAP)

        stub.pick?.(['0', '1'])
        await flushPromises()
        expect(byLabel('Lignes cliquées').textContent).toContain('Ligne 1 de la page')

        await press('Ligne cliquée suivante')
        expect(byLabel('Lignes cliquées').textContent).toContain('Ligne 2 de la page')

        await press('Ligne cliquée précédente')
        expect(byLabel('Lignes cliquées').textContent).toContain('Ligne 1 de la page')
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
