import { mount, type VueWrapper } from '@vue/test-utils'
import { afterEach, describe, expect, it } from 'vitest'
import { nextTick } from 'vue'
import type { Shape } from '@/api/schema'
import type { Pixel } from '../snapping'
import EditToolbar from '../EditToolbar.vue'
import type { GeometryEditor } from '../useGeometryEditor'
import { setupEditor, type Given } from './editing'

const open = setupEditor()
const pages: VueWrapper[] = []

afterEach(() => {
    pages.forEach((page) => page.unmount())
    pages.length = 0
})

const LABEL = {
    point: 'Dessiner un point',
    line: 'Dessiner une ligne',
    polygon: 'Dessiner un polygone',
    hole: 'Dessiner un trou',
    finish: 'Terminer',
    cancel: 'Annuler le tracé',
    removeVertex: 'Retirer le sommet choisi',
    removePart: 'Retirer la partie du sommet choisi',
    undo: 'Annuler',
    redo: 'Rétablir',
    clear: 'Effacer',
    snap: 'Accrocher aux sommets et aux arêtes',
    topology: 'Édition topologique',
    fit: 'Cadrer la géométrie'
}
const TOOLS = [LABEL.point, LABEL.line, LABEL.polygon, LABEL.hole]

const json = (geometry: object) => JSON.stringify(geometry)
const geometryOf = (text: string) => JSON.parse(text)

const POINT = json({ type: 'Point', coordinates: [1, 2] })
const LINE = json({
    type: 'LineString',
    coordinates: [
        [0, 0],
        [100, 0],
        [200, 0]
    ]
})
const TWO = json({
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
            [100, 0],
            [100, 100],
            [0, 100],
            [0, 0]
        ]
    ]
})
const HOLED = json({
    type: 'Polygon',
    coordinates: [
        [
            [0, 0],
            [100, 0],
            [100, 100],
            [0, 100],
            [0, 0]
        ],
        [
            [20, 20],
            [40, 20],
            [30, 40],
            [20, 20]
        ]
    ]
})
const MULTI = json({
    type: 'MultiLineString',
    coordinates: [
        [
            [0, 0],
            [100, 0]
        ],
        [
            [0, 50],
            [100, 50]
        ]
    ]
})
const COLLECTION = json({
    type: 'GeometryCollection',
    geometries: [
        { type: 'Point', coordinates: [0, 0] },
        { type: 'Point', coordinates: [50, 50] }
    ]
})
const NEIGHBOUR = [
    {
        id: 'b',
        version: 3,
        geometry: {
            type: 'LineString',
            coordinates: [
                [10, 0],
                [20, 0]
            ]
        }
    }
]
const NEIGHBOUR_POINT = [{ id: 'b', version: 1, geometry: { type: 'Point', coordinates: [30, 0] } }]

const toolbar = (given: Given = {}) => {
    const { text, held, write, editor } = open(given)
    const page = mount(EditToolbar, { props: { editor, shape: given.shape ?? 'point' } })
    pages.push(page)
    return { text, held, write, editor, page }
}

const button = (page: VueWrapper, label: string) => page.find(`[aria-label="${label}"]`)
const click = async (page: VueWrapper, label: string) => {
    await button(page, label).trigger('click')
}
const isDisabled = (page: VueWrapper, label: string) =>
    button(page, label).attributes('disabled') !== undefined
const pressed = (page: VueWrapper, label: string) => button(page, label).attributes('aria-pressed')

const tap = async (editor: GeometryEditor, pixel: Pixel) => {
    editor.tap(pixel, 11)
    await nextTick()
}
const drag = async (editor: GeometryEditor, from: Pixel, to: Pixel) => {
    editor.press(from, 11)
    editor.dragTo(to)
    editor.release()
    await nextTick()
}

describe('the drawing tools', () => {
    it.each([
        ['point', [LABEL.point]],
        ['linestring', [LABEL.line]],
        ['polygon', [LABEL.polygon, LABEL.hole]],
        ['geometrycollection', TOOLS]
    ] as [Shape, string[]][])('offers the tools of a %s', (shape, labels) => {
        const { page } = toolbar({ shape })

        expect(TOOLS.filter((label) => button(page, label).exists())).toEqual(labels)
    })

    it('draws a point at one tap, and gives the tool up on a second click', async () => {
        const { text, editor, page } = toolbar()

        await click(page, LABEL.point)
        expect(pressed(page, LABEL.point)).toBe('true')
        await tap(editor, [5, 5])
        expect(geometryOf(text.value)).toEqual({ type: 'Point', coordinates: [5, 5] })
        expect(pressed(page, LABEL.point)).toBe('false')
    })

    it('gives the point tool up on a second click, and then a tap writes nothing', async () => {
        const { text, editor, page } = toolbar()

        await click(page, LABEL.point)
        await click(page, LABEL.point)
        await tap(editor, [5, 5])

        expect(pressed(page, LABEL.point)).toBe('false')
        expect(text.value).toBe('')
    })

    it('ends a line by Terminer, which waits for two points', async () => {
        const { text, editor, page } = toolbar({ shape: 'linestring' })
        expect(button(page, LABEL.finish).exists()).toBe(false)

        await click(page, LABEL.line)
        await tap(editor, [0, 0])
        expect(isDisabled(page, LABEL.finish)).toBe(true)
        await tap(editor, [100, 0])
        expect(isDisabled(page, LABEL.finish)).toBe(false)

        await click(page, LABEL.finish)

        expect(geometryOf(text.value)).toEqual({
            type: 'LineString',
            coordinates: [
                [0, 0],
                [100, 0]
            ]
        })
        expect(button(page, LABEL.finish).exists()).toBe(false)
    })

    it('ends a polygon by Terminer once it has three points', async () => {
        const { text, editor, page } = toolbar({ shape: 'polygon' })

        await click(page, LABEL.polygon)
        await tap(editor, [0, 0])
        await tap(editor, [100, 0])
        await tap(editor, [0, 100])
        await click(page, LABEL.finish)

        expect(geometryOf(text.value)).toEqual({
            type: 'Polygon',
            coordinates: [
                [
                    [0, 0],
                    [100, 0],
                    [0, 100],
                    [0, 0]
                ]
            ]
        })
    })

    it('is disabled for a hole without a polygon, and does nothing on a click', async () => {
        const { text, page } = toolbar({ shape: 'polygon' })

        expect(isDisabled(page, LABEL.hole)).toBe(true)
        await click(page, LABEL.hole)

        expect(pressed(page, LABEL.hole)).toBe('false')
        expect(text.value).toBe('')
    })

    it('draws a hole inside a polygon', async () => {
        const { text, editor, page } = toolbar({ shape: 'polygon', text: SQUARE })
        expect(isDisabled(page, LABEL.hole)).toBe(false)

        await click(page, LABEL.hole)
        await tap(editor, [20, 20])
        await tap(editor, [40, 20])
        await tap(editor, [30, 40])
        await click(page, LABEL.finish)

        expect(geometryOf(text.value).coordinates).toEqual([
            [
                [0, 0],
                [100, 0],
                [100, 100],
                [0, 100],
                [0, 0]
            ],
            [
                [20, 20],
                [30, 40],
                [40, 20],
                [20, 20]
            ]
        ])
    })

    it('drops the points under way when another tool is chosen', async () => {
        const { text, editor, page } = toolbar({ shape: 'geometrycollection' })

        await click(page, LABEL.line)
        await tap(editor, [0, 0])
        await tap(editor, [100, 0])
        await click(page, LABEL.polygon)

        expect(editor.view.value.points).toEqual([])
        expect(pressed(page, LABEL.polygon)).toBe('true')
        expect(pressed(page, LABEL.line)).toBe('false')
        expect(text.value).toBe('')
    })

    it('gives the drawing up on Annuler le tracé, and writes nothing', async () => {
        const { text, write, editor, page } = toolbar({ shape: 'linestring' })

        await click(page, LABEL.line)
        await tap(editor, [0, 0])
        await tap(editor, [100, 0])
        await click(page, LABEL.cancel)

        expect(button(page, LABEL.cancel).exists()).toBe(false)
        expect(write).not.toHaveBeenCalled()
        expect(text.value).toBe('')
    })
})

describe('the removal of the vertex and the part chosen', () => {
    it('removes the vertex chosen, and is disabled before a choice', async () => {
        const { text, editor, page } = toolbar({ shape: 'linestring', text: LINE })
        expect(isDisabled(page, LABEL.removeVertex)).toBe(true)

        await tap(editor, [100, 0])
        expect(isDisabled(page, LABEL.removeVertex)).toBe(false)
        await click(page, LABEL.removeVertex)

        expect(geometryOf(text.value).coordinates).toEqual([
            [0, 0],
            [200, 0]
        ])
    })

    it('is disabled for the vertex of a lone point', async () => {
        const { editor, page } = toolbar({ text: POINT })

        await tap(editor, [1, 2])

        expect(isDisabled(page, LABEL.removeVertex)).toBe(true)
    })

    it('removes the part of the vertex chosen in a multiple form', async () => {
        const { text, editor, page } = toolbar({ shape: 'linestring', text: MULTI })
        expect(isDisabled(page, LABEL.removePart)).toBe(true)

        await tap(editor, [0, 50])
        expect(isDisabled(page, LABEL.removePart)).toBe(false)
        await click(page, LABEL.removePart)

        expect(geometryOf(text.value)).toEqual({
            type: 'MultiLineString',
            coordinates: [
                [
                    [0, 0],
                    [100, 0]
                ]
            ]
        })
    })

    it('removes a member of a collection', async () => {
        const { text, editor, page } = toolbar({ shape: 'geometrycollection', text: COLLECTION })

        await tap(editor, [50, 50])
        await click(page, LABEL.removePart)

        expect(text.value).not.toContain('50,50')
    })

    it('removes the hole chosen', async () => {
        const { text, editor, page } = toolbar({ shape: 'polygon', text: HOLED })

        await tap(editor, [20, 20])
        expect(isDisabled(page, LABEL.removePart)).toBe(false)
        await click(page, LABEL.removePart)

        expect(geometryOf(text.value).coordinates).toHaveLength(1)
    })
})

describe('Annuler and Rétablir', () => {
    it('are disabled with no step', () => {
        const { page } = toolbar({ shape: 'linestring' })

        expect(isDisabled(page, LABEL.undo)).toBe(true)
        expect(isDisabled(page, LABEL.redo)).toBe(true)
    })

    it('step back and forth through the text drawn', async () => {
        const { text, editor, page } = toolbar({ shape: 'linestring' })
        await click(page, LABEL.line)
        await tap(editor, [0, 0])
        await tap(editor, [100, 0])
        await click(page, LABEL.finish)

        await click(page, LABEL.undo)
        expect(text.value).toBe('')
        await click(page, LABEL.redo)

        expect(geometryOf(text.value)).toEqual({
            type: 'LineString',
            coordinates: [
                [0, 0],
                [100, 0]
            ]
        })
    })

    it('take back the last point under way first, and Rétablir waits for the drawing', async () => {
        const { text, editor, page } = toolbar({ shape: 'linestring' })
        await click(page, LABEL.line)
        await tap(editor, [0, 0])
        await tap(editor, [100, 0])

        await click(page, LABEL.undo)

        expect(editor.view.value.points).toEqual([[0, 0]])
        expect(isDisabled(page, LABEL.redo)).toBe(true)
        expect(text.value).toBe('')
    })

    it('restore the records held with the text', async () => {
        const { text, held, editor, page } = toolbar({
            shape: 'linestring',
            text: TWO,
            around: NEIGHBOUR
        })
        await click(page, LABEL.topology)
        await drag(editor, [10, 0], [12, 0])
        expect(held.value).toHaveLength(1)

        await click(page, LABEL.undo)
        expect(held.value).toEqual([])
        expect(geometryOf(text.value).coordinates).toEqual([
            [0, 0],
            [10, 0]
        ])

        await click(page, LABEL.redo)
        expect(held.value.map(({ id }) => id)).toEqual(['b'])
    })
})

describe('Effacer', () => {
    it('is disabled when empty', () => {
        const { page } = toolbar({ shape: 'linestring' })

        expect(isDisabled(page, LABEL.clear)).toBe(true)
    })

    it('clears the geometry, which Annuler brings back', async () => {
        const { text, page } = toolbar({ shape: 'linestring', text: LINE })

        await click(page, LABEL.clear)
        expect(text.value).toBe('')

        await click(page, LABEL.undo)
        expect(geometryOf(text.value).coordinates).toEqual([
            [0, 0],
            [100, 0],
            [200, 0]
        ])
    })

    it('gives the drawing under way up', async () => {
        const { text, editor, page } = toolbar({ shape: 'linestring', text: LINE })
        await click(page, LABEL.line)
        await tap(editor, [300, 0])

        await click(page, LABEL.clear)

        expect(editor.tool.value).toBeNull()
        expect(editor.view.value.points).toEqual([])
        expect(text.value).toBe('')
    })
})

describe('Accrocher', () => {
    it('is on by default, and a vertex takes the coordinates of a neighbour vertex', async () => {
        const { text, editor, page } = toolbar({
            shape: 'linestring',
            text: TWO,
            around: NEIGHBOUR_POINT
        })
        expect(pressed(page, LABEL.snap)).toBe('true')

        await drag(editor, [10, 0], [31, 2])

        expect(geometryOf(text.value).coordinates).toEqual([
            [0, 0],
            [30, 0]
        ])
    })

    it('off, a vertex keeps the position of the pointer', async () => {
        const { text, editor, page } = toolbar({
            shape: 'linestring',
            text: TWO,
            around: NEIGHBOUR_POINT
        })

        await click(page, LABEL.snap)
        expect(pressed(page, LABEL.snap)).toBe('false')
        await drag(editor, [10, 0], [31, 2])

        expect(geometryOf(text.value).coordinates).toEqual([
            [0, 0],
            [31, 2]
        ])
    })
})

describe('Édition topologique', () => {
    it('is off by default', () => {
        const { page } = toolbar({ shape: 'linestring', text: TWO, around: NEIGHBOUR })

        expect(pressed(page, LABEL.topology)).toBe('false')
    })

    it('on, a shared vertex moves at the neighbour’s', async () => {
        const { text, held, editor, page } = toolbar({
            shape: 'linestring',
            text: TWO,
            around: NEIGHBOUR
        })

        await click(page, LABEL.topology)
        expect(pressed(page, LABEL.topology)).toBe('true')
        await drag(editor, [10, 0], [12, 0])

        expect(geometryOf(text.value).coordinates).toEqual([
            [0, 0],
            [12, 0]
        ])
        expect(geometryOf(held.value[0].text).coordinates).toEqual([
            [12, 0],
            [20, 0]
        ])
    })

    it.each(['many', 'failed'] as const)(
        'is disabled when the records around are %s',
        async (status) => {
            const { page } = toolbar({ shape: 'linestring', text: TWO, around: NEIGHBOUR, status })

            expect(isDisabled(page, LABEL.topology)).toBe(true)
            await click(page, LABEL.topology)

            expect(pressed(page, LABEL.topology)).toBe('false')
        }
    )
})

describe('Cadrer la géométrie', () => {
    it('is disabled when empty', () => {
        const { page } = toolbar({ shape: 'linestring' })

        expect(isDisabled(page, LABEL.fit)).toBe(true)
    })

    it('emits fit with a geometry', async () => {
        const { page } = toolbar({ shape: 'linestring', text: LINE })

        await click(page, LABEL.fit)

        expect(page.emitted('fit')).toHaveLength(1)
    })
})
