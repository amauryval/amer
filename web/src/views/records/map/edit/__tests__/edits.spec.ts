import { describe, expect, it } from 'vitest'
import {
    addDrawn,
    dropVertex,
    insertVertex,
    moveVertex,
    removeVertex,
    turnChanged,
    type Tool
} from '../edits'
import type { Geometry, Position, VertexRef } from '../shapes'

const POINT: Geometry = { type: 'Point', coordinates: [1, 1] }
const MULTI_POINT: Geometry = {
    type: 'MultiPoint',
    coordinates: [
        [2, 46],
        [3, 47]
    ]
}
const LINE: Geometry = {
    type: 'LineString',
    coordinates: [
        [0, 0],
        [4, 0],
        [4, 3]
    ]
}
const LINE_OF_TWO: Geometry = {
    type: 'LineString',
    coordinates: [
        [0, 0],
        [9, 9]
    ]
}
const MULTI_LINE: Geometry = {
    type: 'MultiLineString',
    coordinates: [
        [
            [0, 0],
            [4, 0]
        ],
        [
            [5, 5],
            [6, 6],
            [7, 5]
        ]
    ]
}
const TRIANGLE: Geometry = {
    type: 'Polygon',
    coordinates: [
        [
            [0, 0],
            [4, 0],
            [4, 3],
            [0, 0]
        ]
    ]
}
const FAR_TRIANGLE: Geometry = {
    type: 'Polygon',
    coordinates: [
        [
            [10, 10],
            [12, 10],
            [12, 12],
            [10, 10]
        ]
    ]
}
const MULTI_POLYGON: Geometry = {
    type: 'MultiPolygon',
    coordinates: [
        [
            [
                [0, 0],
                [4, 0],
                [4, 3],
                [0, 0]
            ]
        ],
        [
            [
                [10, 10],
                [12, 10],
                [12, 12],
                [10, 10]
            ]
        ]
    ]
}
const OUTER: Geometry = {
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
}
const HOLED: Geometry = {
    type: 'Polygon',
    coordinates: [
        [
            [0, 0],
            [10, 0],
            [10, 10],
            [0, 10],
            [0, 0]
        ],
        [
            [2, 2],
            [4, 2],
            [4, 4],
            [2, 2]
        ]
    ]
}
const HOLED_WITHOUT_VERTEX: Geometry = {
    type: 'Polygon',
    coordinates: [
        [
            [0, 0],
            [10, 10],
            [0, 10],
            [0, 0]
        ],
        [
            [2, 2],
            [4, 2],
            [4, 4],
            [2, 2]
        ]
    ]
}
const SQUARE: Geometry = {
    type: 'Polygon',
    coordinates: [
        [
            [0, 0],
            [0, 4],
            [4, 4],
            [4, 0],
            [0, 0]
        ]
    ]
}
const SQUARE_CCW: Geometry = {
    type: 'Polygon',
    coordinates: [
        [
            [0, 0],
            [4, 0],
            [4, 4],
            [0, 4],
            [0, 0]
        ]
    ]
}
const MOVED: Geometry = {
    type: 'Polygon',
    coordinates: [
        [
            [0, 0],
            [0, 4],
            [5, 4],
            [4, 0],
            [0, 0]
        ]
    ]
}
const MOVED_CCW: Geometry = {
    type: 'Polygon',
    coordinates: [
        [
            [0, 0],
            [4, 0],
            [5, 4],
            [0, 4],
            [0, 0]
        ]
    ]
}
const HOLE_CCW: Geometry = {
    type: 'Polygon',
    coordinates: [
        [
            [0, 0],
            [4, 0],
            [4, 4],
            [0, 4],
            [0, 0]
        ],
        [
            [1, 1],
            [2, 1],
            [2, 2],
            [1, 2],
            [1, 1]
        ]
    ]
}
const HOLE_CW: Geometry = {
    type: 'Polygon',
    coordinates: [
        [
            [0, 0],
            [4, 0],
            [4, 4],
            [0, 4],
            [0, 0]
        ],
        [
            [1, 1],
            [1, 2],
            [2, 2],
            [2, 1],
            [1, 1]
        ]
    ]
}
const LAMBERT_CW: Geometry = {
    type: 'Polygon',
    coordinates: [
        [
            [700000, 6600000],
            [700000, 6600100],
            [700100, 6600100],
            [700100, 6600000],
            [700000, 6600000]
        ]
    ]
}
const LAMBERT_CCW: Geometry = {
    type: 'Polygon',
    coordinates: [
        [
            [700000, 6600000],
            [700100, 6600000],
            [700100, 6600100],
            [700000, 6600100],
            [700000, 6600000]
        ]
    ]
}

const RING_VERTEX: VertexRef = { member: 0, part: 0, ring: 0, index: 1 }

describe('moveVertex', () => {
    it('moves a vertex and keeps its altitude', () => {
        expect(
            moveVertex(
                {
                    type: 'LineString',
                    coordinates: [
                        [0, 0],
                        [1, 2, 30],
                        [9, 9]
                    ]
                },
                { member: 0, part: 0, ring: 0, index: 1 },
                [5, 6]
            )
        ).toEqual({
            type: 'LineString',
            coordinates: [
                [0, 0],
                [5, 6, 30],
                [9, 9]
            ]
        })
    })

    it('moves the first vertex of a ring with its closing position', () => {
        expect(moveVertex(SQUARE, { member: 0, part: 0, ring: 0, index: 0 }, [1, 1])).toEqual({
            type: 'Polygon',
            coordinates: [
                [
                    [1, 1],
                    [0, 4],
                    [4, 4],
                    [4, 0],
                    [1, 1]
                ]
            ]
        })
    })
})

describe('insertVertex', () => {
    it('inserts a vertex of two numbers, whatever the altitude given', () => {
        expect(
            insertVertex(LINE_OF_TWO, { member: 0, part: 0, ring: 0, index: 1 }, [5, 6, 7])
        ).toEqual({
            type: 'LineString',
            coordinates: [
                [0, 0],
                [5, 6],
                [9, 9]
            ]
        })
    })
})

const DROPS: [string, Geometry, VertexRef, Geometry][] = [
    [
        'a vertex of a line left with two or more',
        LINE,
        { member: 0, part: 0, ring: 0, index: 1 },
        {
            type: 'LineString',
            coordinates: [
                [0, 0],
                [4, 3]
            ]
        }
    ],
    [
        'a vertex of a ring left with three',
        HOLED,
        { member: 0, part: 0, ring: 0, index: 1 },
        HOLED_WITHOUT_VERTEX
    ]
]

const HELD: [string, Geometry, VertexRef][] = [
    ['a line of two positions', LINE_OF_TWO, { member: 0, part: 0, ring: 0, index: 0 }],
    ['a hole at its minimum', HOLED, { member: 0, part: 0, ring: 1, index: 0 }],
    ['a lone Point', POINT, { member: 0, part: 0, ring: 0, index: 0 }],
    ['a point of a MultiPoint', MULTI_POINT, { member: 0, part: 0, ring: 0, index: 0 }]
]

describe('dropVertex', () => {
    it.each(DROPS)('drops %s alone', (_, geometry, ref, expected) => {
        expect(dropVertex(geometry, ref)).toEqual(expected)
    })

    it.each(HELD)('gives back the same object for %s', (_, geometry, ref) => {
        expect(dropVertex(geometry, ref)).toBe(geometry)
    })
})

const REMOVALS: [string, Geometry, VertexRef, Geometry][] = [
    [
        'a vertex of a line left with two or more',
        LINE,
        { member: 0, part: 0, ring: 0, index: 1 },
        {
            type: 'LineString',
            coordinates: [
                [0, 0],
                [4, 3]
            ]
        }
    ],
    ['a hole at its minimum', HOLED, { member: 0, part: 0, ring: 1, index: 0 }, OUTER],
    [
        'a triangle of a multiple form left with one part',
        MULTI_POLYGON,
        { member: 0, part: 0, ring: 0, index: 0 },
        {
            type: 'MultiPolygon',
            coordinates: [
                [
                    [
                        [10, 10],
                        [12, 10],
                        [12, 12],
                        [10, 10]
                    ]
                ]
            ]
        }
    ],
    [
        'a point of a multiple form left with one part',
        MULTI_POINT,
        { member: 0, part: 1, ring: 0, index: 0 },
        {
            type: 'MultiPoint',
            coordinates: [[2, 46]]
        }
    ],
    [
        'a line of a multiple form left with one line',
        MULTI_LINE,
        { member: 0, part: 0, ring: 0, index: 0 },
        {
            type: 'MultiLineString',
            coordinates: [
                [
                    [5, 5],
                    [6, 6],
                    [7, 5]
                ]
            ]
        }
    ],
    [
        'a member of a collection when others remain',
        { type: 'GeometryCollection', geometries: [TRIANGLE, LINE] },
        { member: 0, part: 0, ring: 0, index: 0 },
        { type: 'GeometryCollection', geometries: [LINE] }
    ]
]

const KEPT: [string, Geometry, VertexRef][] = [
    ['a lone Point', POINT, { member: 0, part: 0, ring: 0, index: 0 }],
    ['a triangle outside a collection', TRIANGLE, { member: 0, part: 0, ring: 0, index: 0 }],
    [
        'the only member of a collection',
        { type: 'GeometryCollection', geometries: [TRIANGLE] },
        { member: 0, part: 0, ring: 0, index: 0 }
    ]
]

describe('removeVertex', () => {
    it.each(REMOVALS)('removes %s', (_, geometry, ref, expected) => {
        expect(removeVertex(geometry, ref)).toEqual(expected)
    })

    it.each(KEPT)('gives back the same object for %s', (_, geometry, ref) => {
        expect(removeVertex(geometry, ref)).toBe(geometry)
    })
})

const DRAWINGS: [string, Geometry | null, Tool, Position[], boolean, Geometry | null][] = [
    [
        'a MultiPoint from a Point and a Point',
        POINT,
        'Point',
        [[5, 5]],
        false,
        {
            type: 'MultiPoint',
            coordinates: [
                [1, 1],
                [5, 5]
            ]
        }
    ],
    [
        'a MultiPoint with a Point added to a MultiPoint',
        MULTI_POINT,
        'Point',
        [[5, 5]],
        false,
        {
            type: 'MultiPoint',
            coordinates: [
                [2, 46],
                [3, 47],
                [5, 5]
            ]
        }
    ],
    [
        'a MultiLineString from a LineString and a LineString',
        LINE,
        'LineString',
        [
            [5, 5],
            [6, 6]
        ],
        false,
        {
            type: 'MultiLineString',
            coordinates: [
                [
                    [0, 0],
                    [4, 0],
                    [4, 3]
                ],
                [
                    [5, 5],
                    [6, 6]
                ]
            ]
        }
    ],
    [
        'a MultiPolygon from a Polygon and a Polygon',
        TRIANGLE,
        'Polygon',
        [
            [10, 10],
            [12, 10],
            [12, 12]
        ],
        false,
        MULTI_POLYGON
    ],
    ['a Point alone', null, 'Point', [[1, 1]], false, POINT],
    [
        'a LineString alone',
        null,
        'LineString',
        [
            [0, 0],
            [4, 0],
            [4, 3]
        ],
        false,
        LINE
    ],
    [
        'a Polygon alone',
        null,
        'Polygon',
        [
            [0, 0],
            [4, 0],
            [4, 3]
        ],
        false,
        TRIANGLE
    ],
    [
        'a Polygon as a member beside a Point in a collection',
        POINT,
        'Polygon',
        [
            [10, 10],
            [12, 10],
            [12, 12]
        ],
        true,
        { type: 'GeometryCollection', geometries: [POINT, FAR_TRIANGLE] }
    ],
    [
        'a Point as a member beside a MultiPoint in a collection',
        MULTI_POINT,
        'Point',
        [[5, 5]],
        true,
        {
            type: 'GeometryCollection',
            geometries: [MULTI_POINT, { type: 'Point', coordinates: [5, 5] }]
        }
    ],
    [
        'the first member of a collection',
        null,
        'Point',
        [[1, 1]],
        true,
        { type: 'GeometryCollection', geometries: [POINT] }
    ],
    [
        'a hole under its first vertex',
        OUTER,
        'Hole',
        [
            [2, 2],
            [4, 2],
            [4, 4]
        ],
        false,
        HOLED
    ],
    [
        'a hole in the polygon of a collection',
        { type: 'GeometryCollection', geometries: [POINT, OUTER] },
        'Hole',
        [
            [2, 2],
            [4, 2],
            [4, 4]
        ],
        false,
        { type: 'GeometryCollection', geometries: [POINT, HOLED] }
    ],
    [
        'no hole under no polygon',
        OUTER,
        'Hole',
        [
            [20, 20],
            [22, 20],
            [22, 22]
        ],
        false,
        null
    ],
    [
        'no hole without a geometry',
        null,
        'Hole',
        [
            [2, 2],
            [4, 2],
            [4, 4]
        ],
        false,
        null
    ],
    [
        'no hole without a polygon',
        POINT,
        'Hole',
        [
            [2, 2],
            [4, 2],
            [4, 4]
        ],
        false,
        null
    ],
    [
        'no hole of too few positions',
        OUTER,
        'Hole',
        [
            [2, 2],
            [4, 2]
        ],
        false,
        null
    ],
    ['no Point without a position', null, 'Point', [], false, null],
    ['no LineString of one position', null, 'LineString', [[0, 0]], false, null],
    [
        'no Polygon of two positions',
        null,
        'Polygon',
        [
            [0, 0],
            [1, 1]
        ],
        false,
        null
    ]
]

describe('addDrawn', () => {
    it.each(DRAWINGS)('gives %s', (_, geometry, tool, positions, collection, expected) => {
        expect(addDrawn(geometry, tool, positions, collection)).toEqual(expected)
    })
})

describe('turnChanged', () => {
    it.each<[string, Geometry | null, Geometry, Geometry]>([
        ['a new polygon turns its outer ring counterclockwise', null, SQUARE, SQUARE_CCW],
        ['a new polygon turns its holes clockwise', null, HOLE_CCW, HOLE_CW],
        ['a changed polygon turns as a new one', SQUARE, MOVED, MOVED_CCW],
        ['large Lambert-93 coordinates turn the same way', null, LAMBERT_CW, LAMBERT_CCW],
        ['an unchanged polygon keeps its winding', SQUARE, SQUARE, SQUARE]
    ])('%s', (_, before, after, expected) => {
        expect(turnChanged(before, after)).toEqual(expected)
    })
})

describe('inputs', () => {
    it.each<[string, (geometry: Geometry) => unknown]>([
        ['moveVertex', (geometry) => moveVertex(geometry, RING_VERTEX, [9, 9])],
        ['insertVertex', (geometry) => insertVertex(geometry, RING_VERTEX, [9, 9])],
        ['dropVertex', (geometry) => dropVertex(geometry, RING_VERTEX)],
        ['removeVertex', (geometry) => removeVertex(geometry, RING_VERTEX)],
        [
            'addDrawn',
            (geometry) =>
                addDrawn(
                    geometry,
                    'Hole',
                    [
                        [2, 2],
                        [4, 2],
                        [4, 4]
                    ],
                    false
                )
        ],
        ['turnChanged', (geometry) => turnChanged(null, geometry)]
    ])('leaves the geometry given to %s as it was', (_, edit) => {
        const geometry = structuredClone(HOLED)
        edit(geometry)
        expect(geometry).toEqual(HOLED)
    })
})
