import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { ref } from 'vue'
import type { FieldDefinition, Shape } from '@/api/schema'
import { controlledFetch, jsonResponse } from '@/test/fixtures'
import { item } from '@/test/records'
import BaseMap from '../../BaseMap.vue'
import EditMap from '../EditMap.vue'
import { fakeDrawing, fakeForm, fakeMap, pointer } from './editing'

const stub = vi.hoisted(() => ({ map: undefined as unknown }))

vi.mock('../../BaseMap.vue', async () => {
    const vue = await import('vue')
    return {
        default: vue.defineComponent({
            setup(_, { emit }) {
                vue.onMounted(() => emit('map-ready', stub.map))
                return () => vue.h('div')
            }
        })
    }
})

vi.mock('../../useBackground', async () => {
    const vue = await import('vue')
    return {
        useBackground: () => ({
            background: vue.shallowRef({}),
            defaultPlace: vue.shallowRef(null)
        })
    }
})

const INVALID =
    'La carte ne peut pas montrer ce texte\u00a0: il n’est pas une géométrie de ce champ.'
const MANY = 'Plus de 2\u202f000 enregistrements en vue\u00a0: zoomez pour accrocher le dessin.'
const FAILED =
    'Les enregistrements alentour n’ont pas pu être lus\u00a0: déplacez la carte pour réessayer.'
const READING = 'Lecture des enregistrements alentour, un instant.'
const SHARED_NONE =
    'Aucun sommet partagé avec les enregistrements alentour\u00a0: accrochez un sommet à l’un des leurs pour les lier.'
const SHARED_ONE = '1 sommet partagé avec les enregistrements alentour\u00a0: il change chez tous.'
const SHARED_TWO =
    '2 sommets partagés avec les enregistrements alentour\u00a0: ils changent chez tous.'
const HOLE_OUTSIDE = 'Un trou se dessine à l’intérieur d’un polygone.'
const TOPOLOGY = 'Édition topologique'

const json = (geometry: object) => JSON.stringify(geometry)
const POINT = json({ type: 'Point', coordinates: [0, 0] })
const LINE = json({
    type: 'LineString',
    coordinates: [
        [0, 0],
        [10, 0]
    ]
})
const SQUARE = json({
    type: 'Polygon',
    coordinates: [
        [
            [0, 0],
            [10, 0],
            [10, 10],
            [0, 10],
            [0, 0]
        ]
    ]
})

const pages: VueWrapper[] = []
let fetching: ReturnType<typeof controlledFetch>

afterEach(() => {
    pages.forEach((page) => page.unmount())
    pages.length = 0
    vi.unstubAllGlobals()
})

const mounted = (shape: Shape, text: string, form = fakeForm()) => {
    const fake = fakeMap()
    stub.map = fake.map
    fetching = controlledFetch()
    const drawing = fakeDrawing(ref('place'), form)
    const field: FieldDefinition = { name: 'place', type: 'geometry', shape }
    const page = mount(EditMap, { props: { field, drawing, modelValue: text } })
    pages.push(page)
    return { fake, page }
}

const answerList = async (outcome: Response) => {
    await vi.waitFor(() => expect(fetching.requests).toHaveLength(1))
    fetching.answer(outcome)
    await flushPromises()
}

describe('the map of a geometry', () => {
    it.each<[string, Shape, string]>([
        ['an invalid text', 'polygon', POINT],
        [
            'a collection in the collection',
            'geometrycollection',
            json({
                type: 'GeometryCollection',
                geometries: [
                    {
                        type: 'GeometryCollection',
                        geometries: [{ type: 'Point', coordinates: [0, 0] }]
                    }
                ]
            })
        ]
    ])('shows the sentence of %s, and no toolbar', (_, shape, text) => {
        const { page } = mounted(shape, text)

        expect(page.text()).toContain(INVALID)
        expect(page.find('[role="toolbar"]').exists()).toBe(false)
    })

    it('keeps the cross that closes the map, for an invalid text', () => {
        const { page } = mounted('polygon', POINT)

        expect(page.find('[aria-label="Fermer la carte"]').exists()).toBe(true)
    })

    it('says the records around are too many to snap to', async () => {
        const { page } = mounted('point', POINT)

        await answerList(jsonResponse({ items: [], next: 'more' }))

        expect(page.text()).toContain(MANY)
    })

    it('the notice of the records around takes no room from the map', async () => {
        const { page } = mounted('point', POINT)

        await answerList(jsonResponse({ items: [], next: 'more' }))

        const notice = page
            .findAll('[role="status"]')
            .find((element) => element.text().includes(MANY))

        expect(notice?.classes()).toContain('absolute')
        expect(notice?.text()).toBe(MANY)
        expect(notice?.element.parentElement).toBe(
            page.findComponent(BaseMap).element.parentElement
        )
    })

    it('says the records around failed to be read', async () => {
        const { page } = mounted('point', POINT)

        await answerList(jsonResponse({ code: 'internal' }, 500))

        expect(page.text()).toContain(FAILED)
    })

    it('says the records around are read once topology is on', async () => {
        const { page } = mounted('point', POINT)

        expect(page.text()).not.toContain(READING)
        await page.find(`[aria-label="${TOPOLOGY}"]`).trigger('click')

        expect(page.text()).toContain(READING)
    })

    it.each([
        ['no vertex', [], SHARED_NONE],
        [
            'one vertex',
            [
                {
                    id: 'b',
                    place: {
                        type: 'LineString',
                        coordinates: [
                            [10, 0],
                            [20, 0]
                        ]
                    }
                }
            ],
            SHARED_ONE
        ],
        [
            'two vertices',
            [
                {
                    id: 'b',
                    place: {
                        type: 'LineString',
                        coordinates: [
                            [0, 0],
                            [10, 0]
                        ]
                    }
                }
            ],
            SHARED_TWO
        ]
    ])('counts the vertices shared with %s', async (_, others, sentence) => {
        const { page } = mounted('linestring', LINE)
        await page.find(`[aria-label="${TOPOLOGY}"]`).trigger('click')

        await answerList(jsonResponse({ items: others.map((given) => item(given)), next: null }))

        expect(page.text()).toContain(sentence)
    })

    it('says that a hole is drawn inside a polygone, when its tap falls outside', async () => {
        const { fake, page } = mounted('polygon', SQUARE)
        await page.find('[aria-label="Créer un trou"]').trigger('click')

        const outside: [number, number][] = [
            [20, 20],
            [35, 20],
            [27, 32]
        ]
        outside.forEach((pixel) => fake.fire('click', pointer(pixel)))
        await flushPromises()
        await page.find('[aria-label="Terminer"]').trigger('click')

        expect(page.text()).toContain(HOLE_OUTSIDE)
    })

    it('frames the geometry of a map made the first time', () => {
        const { fake } = mounted('linestring', LINE)

        expect(fake.fitBounds).toHaveBeenCalled()
    })

    it('keeps the place of a map made again, and does not frame its geometry', () => {
        const form = fakeForm({ place: ref({ zoom: 4, latitude: 1, longitude: 2 }) })
        const { fake } = mounted('linestring', LINE, form)

        expect(fake.fitBounds).not.toHaveBeenCalled()
    })
})
