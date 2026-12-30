import { nextTick } from 'vue'
import { describe, expect, it } from 'vitest'
import type { Pixel } from '../snapping'
import type { GeometryEditor } from '../useGeometryEditor'
import { setupEditor, type Given } from './editing'

const open = setupEditor()

const json = (geometry: object) => JSON.stringify(geometry)
const geometryOf = (text: string) => JSON.parse(text)

const POINT = json({ type: 'Point', coordinates: [0, 0] })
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
const PARTS = json({
    type: 'MultiLineString',
    coordinates: [
        [
            [0, 0],
            [10, 0]
        ],
        [
            [10, 0],
            [20, 0]
        ]
    ]
})
const THREE_PARTS = json({
    type: 'MultiLineString',
    coordinates: [
        [
            [0, 0],
            [10, 0],
            [20, 0]
        ],
        [
            [10, 0],
            [30, 0],
            [40, 0]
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
const SHARED_AROUND = [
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

const shared = (given: Given = {}) =>
    open({ shape: 'linestring', text: TWO, around: SHARED_AROUND, ...given })

const drag = (editor: GeometryEditor, from: Pixel, to: Pixel) => {
    editor.press(from, 11)
    editor.dragTo(to)
    editor.release()
}

describe('the drag of a vertex', () => {
    it('writes the moved vertex once, as one step', () => {
        const { text, write, editor } = open({ text: POINT })

        editor.press([0, 0], 11)
        editor.dragTo([10, 0])
        editor.dragTo([30, 40])
        editor.release()

        expect(write).toHaveBeenCalledTimes(1)
        expect(geometryOf(text.value)).toEqual({ type: 'Point', coordinates: [30, 40] })
        editor.undo()
        expect(geometryOf(text.value)).toEqual({ type: 'Point', coordinates: [0, 0] })
        expect(editor.canUndo.value).toBe(false)
    })

    it('writes nothing for a press without a move', () => {
        const { write, editor } = open({ text: POINT })

        editor.press([0, 0], 11)
        editor.release()

        expect(write).not.toHaveBeenCalled()
        expect(editor.canUndo.value).toBe(false)
    })

    it('leaves all as it was once given up', () => {
        const { text, write, editor } = open({ text: POINT })

        editor.press([0, 0], 11)
        editor.dragTo([30, 40])
        editor.giveUp()
        expect(editor.view.value.geometry).toEqual({ type: 'Point', coordinates: [0, 0] })
        editor.release()

        expect(write).not.toHaveBeenCalled()
        expect(text.value).toBe(POINT)
    })
})

describe('the steps', () => {
    it('undoes and redoes the text and the records held', () => {
        const { text, held, editor } = shared()
        editor.topology.value = true

        drag(editor, [10, 0], [12, 0])
        expect(geometryOf(text.value)).toEqual({
            type: 'LineString',
            coordinates: [
                [0, 0],
                [12, 0]
            ]
        })
        expect(held.value.map(({ id }) => id)).toEqual(['b'])

        editor.undo()
        expect(geometryOf(text.value)).toEqual({
            type: 'LineString',
            coordinates: [
                [0, 0],
                [10, 0]
            ]
        })
        expect(held.value).toEqual([])

        editor.redo()
        expect(geometryOf(text.value)).toEqual({
            type: 'LineString',
            coordinates: [
                [0, 0],
                [12, 0]
            ]
        })
        expect(held.value.map(({ id }) => id)).toEqual(['b'])
    })

    it('empties both steps when a text is written from outside', async () => {
        const { text, editor } = shared()
        drag(editor, [10, 0], [12, 0])
        drag(editor, [12, 0], [14, 0])
        editor.undo()
        expect(editor.canUndo.value).toBe(true)
        expect(editor.canRedo.value).toBe(true)

        text.value = POINT
        await nextTick()

        expect(editor.canUndo.value).toBe(false)
        expect(editor.canRedo.value).toBe(false)
    })

    it('refuses a redo while points are drawn, and takes back the last point first', () => {
        const { editor } = open({ shape: 'linestring', text: TWO })
        editor.clear()
        editor.undo()
        editor.startTool('LineString')
        editor.tap([50, 50], 11)
        editor.tap([60, 80], 11)
        expect(editor.canRedo.value).toBe(false)

        editor.undo()
        expect(editor.view.value.points).toEqual([[50, 50]])
        expect(editor.tool.value).toBe('LineString')
    })

    it('gives the drawing up on clear, and writes an empty text', () => {
        const { text, write, editor } = open({ shape: 'linestring', text: LINE })
        editor.startTool('LineString')
        editor.tap([0, 0], 11)

        editor.clear()

        expect(editor.tool.value).toBeNull()
        expect(editor.view.value.points).toEqual([])
        expect(write).toHaveBeenCalledWith(expect.objectContaining({ text: '' }))
        expect(text.value).toBe('')
    })
})

describe('the choice of a vertex', () => {
    it('chooses the vertex a tap falls within the tolerance of', () => {
        const { editor } = open({ shape: 'linestring', text: LINE })

        editor.tap([100, 2], 11)

        expect(editor.view.value.selected).toBeDefined()
    })

    it('chooses nothing on the middle of an edge', () => {
        const { editor } = open({ shape: 'linestring', text: LINE })

        editor.tap([50, 0], 11)

        expect(editor.view.value.selected).toBeUndefined()
    })

    it('removes the chosen vertex', () => {
        const { text, editor } = open({ shape: 'linestring', text: LINE })
        editor.tap([100, 2], 11)

        editor.removeSelected()

        expect(geometryOf(text.value)).toEqual({
            type: 'LineString',
            coordinates: [
                [0, 0],
                [200, 0]
            ]
        })
    })

    it('removes the part of the chosen vertex', () => {
        const { text, editor } = open({ shape: 'linestring', text: MULTI })
        editor.tap([0, 50], 11)

        editor.removeSelectedPart()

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

    it('can remove the chosen vertex of a line', () => {
        const { editor } = open({ shape: 'linestring', text: LINE })
        editor.tap([100, 2], 11)

        expect(editor.canRemoveVertex.value).toBe(true)
    })

    it('cannot remove the vertex of a lone point', () => {
        const { editor } = open({ text: json({ type: 'Point', coordinates: [1, 2] }) })
        editor.tap([1, 2], 11)

        expect(editor.canRemoveVertex.value).toBe(false)
    })
})

describe('the drawing', () => {
    it('ends a point at one tap', () => {
        const { text, editor } = open({ text: '' })

        editor.startTool('Point')
        editor.tap([5, 5], 11)

        expect(geometryOf(text.value)).toEqual({ type: 'Point', coordinates: [5, 5] })
        expect(editor.tool.value).toBeNull()
    })

    it('ends a line by finish, and not below two points', () => {
        const { text, write, editor } = open({ shape: 'linestring' })

        editor.startTool('LineString')
        editor.tap([0, 0], 11)
        editor.finish()
        expect(write).not.toHaveBeenCalled()
        expect(editor.tool.value).toBe('LineString')

        editor.tap([100, 0], 11)
        editor.tap([100, 100], 11)
        editor.finish()

        expect(geometryOf(text.value)).toEqual({
            type: 'LineString',
            coordinates: [
                [0, 0],
                [100, 0],
                [100, 100]
            ]
        })
    })

    it('ends a polygon on a tap near its first point once it has three', () => {
        const { text, editor } = open({ shape: 'polygon' })

        editor.startTool('Polygon')
        editor.tap([0, 0], 11)
        editor.tap([100, 0], 11)
        editor.tap([0, 100], 11)
        editor.tap([1, 1], 11)

        expect(editor.tool.value).toBeNull()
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

    it('takes a tap near the first point as a third point before it has three', () => {
        const { write, editor } = open({ shape: 'polygon' })

        editor.startTool('Polygon')
        editor.tap([0, 0], 11)
        editor.tap([100, 0], 11)
        editor.tap([1, 1], 11)

        expect(editor.tool.value).toBe('Polygon')
        expect(editor.view.value.points).toHaveLength(3)
        expect(write).not.toHaveBeenCalled()
    })

    it('ends a polygon by finish', () => {
        const { text, editor } = open({ shape: 'polygon' })

        editor.startTool('Polygon')
        editor.tap([0, 0], 11)
        editor.tap([100, 0], 11)
        editor.tap([0, 100], 11)
        editor.finish()

        expect(editor.tool.value).toBeNull()
        expect(geometryOf(text.value).coordinates[0]).toEqual([
            [0, 0],
            [100, 0],
            [0, 100],
            [0, 0]
        ])
    })

    it('adds nothing for a tap within 4 px of the last point', () => {
        const { editor } = open({ shape: 'linestring' })

        editor.startTool('LineString')
        editor.tap([0, 0], 11)
        editor.tap([2, 0], 11)

        expect(editor.view.value.points).toEqual([[0, 0]])
    })

    it('drops the last point on back', () => {
        const { editor } = open({ shape: 'linestring' })

        editor.startTool('LineString')
        editor.tap([0, 0], 11)
        editor.tap([100, 0], 11)
        editor.back()

        expect(editor.view.value.points).toEqual([[0, 0]])
    })

    it('writes nothing on cancel', () => {
        const { text, write, editor } = open({ shape: 'linestring' })

        editor.startTool('LineString')
        editor.tap([0, 0], 11)
        editor.tap([100, 0], 11)
        editor.cancel()

        expect(editor.tool.value).toBeNull()
        expect(write).not.toHaveBeenCalled()
        expect(text.value).toBe('')
    })

    it('gives the tool up when it is started again', () => {
        const { editor } = open({ text: '' })

        editor.startTool('Point')
        expect(editor.tool.value).toBe('Point')
        editor.startTool('Point')

        expect(editor.tool.value).toBeNull()
    })

    it('refuses a hole outside every polygon, and forgets it at the next change', () => {
        const { text, write, editor } = open({ shape: 'polygon', text: SQUARE })

        editor.startTool('Hole')
        editor.tap([200, 200], 11)
        editor.tap([300, 200], 11)
        editor.tap([250, 300], 11)
        editor.finish()

        expect(editor.refused.value).toBe(true)
        expect(write).not.toHaveBeenCalled()
        expect(text.value).toBe(SQUARE)

        drag(editor, [0, 0], [5, 5])
        expect(editor.refused.value).toBe(false)
    })

    it('adds one member to a collection', () => {
        const { text, editor } = open({
            shape: 'geometrycollection',
            text: json({
                type: 'GeometryCollection',
                geometries: [{ type: 'Point', coordinates: [0, 0] }]
            })
        })

        editor.startTool('Point')
        editor.tap([50, 50], 11)

        expect(geometryOf(text.value).geometries).toEqual([
            { type: 'Point', coordinates: [0, 0] },
            { type: 'Point', coordinates: [50, 50] }
        ])
    })
})

describe('the snapping', () => {
    const NEIGHBOUR_POINT = [
        { id: 'b', version: 1, geometry: { type: 'Point', coordinates: [30, 0] } }
    ]

    it('takes exactly the coordinates of a neighbour vertex, on by default', () => {
        const { text, editor } = open({ shape: 'linestring', text: TWO, around: NEIGHBOUR_POINT })

        drag(editor, [10, 0], [31, 2])

        expect(geometryOf(text.value).coordinates).toEqual([
            [0, 0],
            [30, 0]
        ])
    })

    it('keeps the pointer position when snapping is off', () => {
        const { text, editor } = open({ shape: 'linestring', text: TWO, around: NEIGHBOUR_POINT })
        editor.snapping.value = false

        drag(editor, [10, 0], [31, 2])

        expect(geometryOf(text.value).coordinates).toEqual([
            [0, 0],
            [31, 2]
        ])
    })

    it('keeps the pointer position when the records around are too many', () => {
        const { text, editor } = open({
            shape: 'linestring',
            text: TWO,
            around: NEIGHBOUR_POINT,
            status: 'many'
        })

        drag(editor, [10, 0], [31, 2])

        expect(geometryOf(text.value).coordinates).toEqual([
            [0, 0],
            [31, 2]
        ])
    })
})

describe('the topological editing', () => {
    it('is off by default, with no vertex shared', () => {
        const { editor } = shared()

        expect(editor.topology.value).toBe(false)
        expect(editor.topologyOn.value).toBe(false)
        expect(editor.shared.value).toEqual([])
    })

    it('shows the vertices shared with the records around, and none while dragging', () => {
        const { editor } = shared()
        editor.topology.value = true
        expect(editor.shared.value).toHaveLength(1)

        editor.press([10, 0], 11)
        editor.dragTo([12, 0])

        expect(editor.view.value.shared).toEqual([])
    })

    it('moves the shared vertex of the records around, which are held', () => {
        const { text, held, editor } = shared()
        editor.topology.value = true

        drag(editor, [10, 0], [12, 0])

        expect(geometryOf(text.value).coordinates).toEqual([
            [0, 0],
            [12, 0]
        ])
        expect(held.value).toEqual([{ id: 'b', version: 3, text: expect.any(String) }])
        expect(geometryOf(held.value[0].text)).toEqual({
            type: 'LineString',
            coordinates: [
                [12, 0],
                [20, 0]
            ]
        })
    })

    it('moves every vertex at one place together, and one alone without topology', () => {
        const alone = open({ shape: 'linestring', text: PARTS })
        drag(alone.editor, [10, 0], [40, 5])
        const onePlace = geometryOf(alone.text.value).coordinates.flat()
        expect(onePlace.filter(([x, y]) => x === 40 && y === 5)).toHaveLength(1)
        expect(onePlace.filter(([x, y]) => x === 10 && y === 0)).toHaveLength(1)

        const together = open({ shape: 'linestring', text: PARTS })
        together.editor.topology.value = true
        drag(together.editor, [10, 0], [40, 5])
        const moved = geometryOf(together.text.value).coordinates.flat()
        expect(moved.filter(([x, y]) => x === 40 && y === 5)).toHaveLength(2)
        expect(moved.filter(([x, y]) => x === 10 && y === 0)).toHaveLength(0)
    })

    it('removes a shared vertex with the others at its place, and one alone without topology', () => {
        const alone = open({ shape: 'linestring', text: THREE_PARTS })
        alone.editor.tap([10, 0], 11)
        alone.editor.removeSelected()
        expect(geometryOf(alone.text.value).coordinates.flat()).toHaveLength(5)

        const together = open({ shape: 'linestring', text: THREE_PARTS })
        together.editor.topology.value = true
        together.editor.tap([10, 0], 11)
        together.editor.removeSelected()
        expect(geometryOf(together.text.value).coordinates).toEqual([
            [
                [0, 0],
                [20, 0]
            ],
            [
                [30, 0],
                [40, 0]
            ]
        ])
    })

    it('removes a shared vertex from the records around, which are held', () => {
        const { text, held, editor } = open({
            shape: 'linestring',
            text: json({
                type: 'LineString',
                coordinates: [
                    [0, 0],
                    [10, 0],
                    [20, 5]
                ]
            }),
            around: [
                {
                    id: 'b',
                    version: 3,
                    geometry: {
                        type: 'LineString',
                        coordinates: [
                            [10, 0],
                            [30, 0],
                            [40, 0]
                        ]
                    }
                }
            ]
        })
        editor.topology.value = true
        editor.tap([10, 0], 11)

        editor.removeSelected()

        expect(geometryOf(text.value).coordinates).toEqual([
            [0, 0],
            [20, 5]
        ])
        expect(geometryOf(held.value[0].text).coordinates).toEqual([
            [30, 0],
            [40, 0]
        ])
        expect(held.value[0].version).toBe(3)
    })

    it('takes a neighbour out of those held once it is back to what it was read', () => {
        const { held, editor } = shared()
        editor.topology.value = true
        editor.snapping.value = false
        drag(editor, [10, 0], [12, 0])

        drag(editor, [12, 0], [10, 0])

        expect(held.value).toEqual([])
    })

    it('adds a vertex on a shared edge dragged from its middle', () => {
        const { text, held, editor } = open({
            shape: 'linestring',
            text: json({
                type: 'LineString',
                coordinates: [
                    [0, 0],
                    [100, 0]
                ]
            }),
            around: [
                {
                    id: 'b',
                    version: 2,
                    geometry: {
                        type: 'LineString',
                        coordinates: [
                            [0, 0],
                            [100, 0]
                        ]
                    }
                }
            ]
        })
        editor.topology.value = true

        drag(editor, [50, 0], [50, 40])

        expect(geometryOf(text.value).coordinates).toEqual([
            [0, 0],
            [50, 40],
            [100, 0]
        ])
        expect(geometryOf(held.value[0].text).coordinates).toEqual([
            [0, 0],
            [50, 40],
            [100, 0]
        ])
    })

    it('adds a vertex to a neighbour by snapping on its edge', () => {
        const { text, held, editor } = open({
            shape: 'linestring',
            text: json({
                type: 'LineString',
                coordinates: [
                    [0, 0],
                    [20, 0]
                ]
            }),
            around: [
                {
                    id: 'c',
                    version: 1,
                    geometry: {
                        type: 'LineString',
                        coordinates: [
                            [0, 10],
                            [20, 10]
                        ]
                    }
                }
            ]
        })
        editor.topology.value = true

        drag(editor, [20, 0], [10, 11])

        expect(geometryOf(text.value).coordinates).toEqual([
            [0, 0],
            [10, 10]
        ])
        expect(geometryOf(held.value[0].text).coordinates).toEqual([
            [0, 10],
            [10, 10],
            [20, 10]
        ])
    })

    it.each(['many', 'failed'] as const)(
        'is unavailable when the records around are %s',
        (status) => {
            const { editor } = shared({ status })
            editor.topology.value = true

            expect(editor.topologyAvailable.value).toBe(false)
            expect(editor.topologyOn.value).toBe(false)
        }
    )

    it('moves nothing where the records around are not known', () => {
        const { write, editor } = shared({ covers: () => false })
        editor.topology.value = true

        expect(editor.press([10, 0], 11)).toBe(true)
        editor.dragTo([12, 0])
        editor.release()

        expect(write).not.toHaveBeenCalled()
    })

    it('removes nothing where the records around are not known', () => {
        const { text, write, editor } = shared({ covers: () => false })
        editor.topology.value = true
        editor.tap([10, 0], 11)

        editor.removeSelected()

        expect(write).not.toHaveBeenCalled()
        expect(text.value).toBe(TWO)
    })

    it('drags where the records around are known, while they are read', () => {
        const { text, editor } = shared({ status: 'reading' })
        editor.topology.value = true

        drag(editor, [10, 0], [12, 0])

        expect(geometryOf(text.value).coordinates).toEqual([
            [0, 0],
            [12, 0]
        ])
    })

    it('removes a part without changing a neighbour', () => {
        const { text, held, write, editor } = open({
            shape: 'linestring',
            text: MULTI,
            around: [
                {
                    id: 'b',
                    version: 3,
                    geometry: {
                        type: 'LineString',
                        coordinates: [
                            [0, 50],
                            [-100, 50]
                        ]
                    }
                }
            ]
        })
        editor.topology.value = true
        editor.tap([0, 50], 11)

        editor.removeSelectedPart()

        expect(geometryOf(text.value)).toEqual({
            type: 'MultiLineString',
            coordinates: [
                [
                    [0, 0],
                    [100, 0]
                ]
            ]
        })
        expect(held.value).toEqual([])
        expect(write).toHaveBeenCalledTimes(1)
    })
})
