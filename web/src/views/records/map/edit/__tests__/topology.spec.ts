import { describe, expect, it } from 'vitest'
import { draggedTo, handleAt, putOnEdges, startDrag, type Handle } from '../drag'
import { vertexAt, type Geometry, type Position } from '../shapes'
import { snapAt, type Pixel, type Screen, type Snap } from '../snapping'
import {
    droppedAt,
    insertedOn,
    insertedWithin,
    linkedAt,
    merged,
    movedTo,
    removedAt,
    sharedVertices,
    type Neighbour
} from '../topology'

const SHARED: Position = [5, 5]
const MOVED: Position = [6, 6]

const setupNeighbour = (id: string, geometry: Geometry, version = 1): Neighbour => ({
    id,
    version,
    geometry
})

const setupScreen = (): Screen => ({
    pixel: ([x = 0, y = 0]) => [x, y],
    position: ([x, y]) => [x, y]
})

const LINE_THROUGH: Geometry = {
    type: 'LineString',
    coordinates: [
        [0, 0],
        [5, 5],
        [9, 9]
    ]
}
const POLYGON_TWICE: Geometry = {
    type: 'Polygon',
    coordinates: [
        [
            [5, 5],
            [9, 0],
            [5, 5],
            [0, 9],
            [5, 5]
        ]
    ]
}
const FAR: Geometry = {
    type: 'LineString',
    coordinates: [
        [20, 20],
        [30, 30]
    ]
}

describe('linkedAt and movedTo', () => {
    it.each<[string, Geometry, Geometry]>([
        [
            'a line',
            LINE_THROUGH,
            {
                type: 'LineString',
                coordinates: [
                    [0, 0],
                    [6, 6],
                    [9, 9]
                ]
            }
        ],
        [
            'a polygon that has it twice',
            POLYGON_TWICE,
            {
                type: 'Polygon',
                coordinates: [
                    [
                        [6, 6],
                        [9, 0],
                        [6, 6],
                        [0, 9],
                        [6, 6]
                    ]
                ]
            }
        ],
        [
            'the members of a collection',
            {
                type: 'GeometryCollection',
                geometries: [
                    { type: 'Point', coordinates: [5, 5, 70] },
                    {
                        type: 'LineString',
                        coordinates: [
                            [5, 5],
                            [1, 1]
                        ]
                    }
                ]
            },
            {
                type: 'GeometryCollection',
                geometries: [
                    { type: 'Point', coordinates: [6, 6, 70] },
                    {
                        type: 'LineString',
                        coordinates: [
                            [6, 6],
                            [1, 1]
                        ]
                    }
                ]
            }
        ],
        [
            'a member of a collection, and not the other member',
            {
                type: 'GeometryCollection',
                geometries: [
                    { type: 'Point', coordinates: [5, 5] },
                    {
                        type: 'LineString',
                        coordinates: [
                            [1, 1],
                            [2, 2]
                        ]
                    }
                ]
            },
            {
                type: 'GeometryCollection',
                geometries: [
                    { type: 'Point', coordinates: [6, 6] },
                    {
                        type: 'LineString',
                        coordinates: [
                            [1, 1],
                            [2, 2]
                        ]
                    }
                ]
            }
        ]
    ])('moves a shared vertex in %s', (_, geometry, expected) => {
        expect(
            movedTo(linkedAt([setupNeighbour('a', geometry)], SHARED), MOVED).map(
                (one) => one.geometry
            )
        ).toEqual([expected])
    })

    it('leaves out the neighbours without the vertex', () => {
        const neighbours = [setupNeighbour('a', LINE_THROUGH), setupNeighbour('b', FAR)]
        expect(movedTo(linkedAt(neighbours, SHARED), MOVED).map(({ id }) => id)).toEqual(['a'])
    })
})

const BENT: Geometry = {
    type: 'LineString',
    coordinates: [
        [0, 0],
        [10, 0],
        [10, 10]
    ]
}
const EDGE: [Position, Position] = [
    [0, 0],
    [10, 0]
]
const REVERSED: [Position, Position] = [
    [10, 0],
    [0, 0]
]
const ZIGZAG: Geometry = {
    type: 'LineString',
    coordinates: [
        [0, 0],
        [10, 0],
        [0, 0],
        [10, 0]
    ]
}

describe('insertedOn', () => {
    it.each<[string, [Position, Position]]>([
        ['forward', EDGE],
        ['backward', REVERSED]
    ])('adds the vertex on an edge that runs %s', (_, ends) => {
        const links = insertedOn([setupNeighbour('a', BENT)], ends, [5, 0])
        expect(links.map(({ neighbour }) => neighbour.geometry)).toEqual([
            {
                type: 'LineString',
                coordinates: [
                    [0, 0],
                    [5, 0],
                    [10, 0],
                    [10, 10]
                ]
            }
        ])
    })

    it('points the refs at the new vertices, the same edge coming back in one line', () => {
        const links = insertedOn([setupNeighbour('a', ZIGZAG)], EDGE, [5, 0])
        expect(
            links.flatMap(({ neighbour, refs }) =>
                refs.map((ref) => vertexAt(neighbour.geometry, ref))
            )
        ).toEqual([
            [5, 0],
            [5, 0],
            [5, 0]
        ])
    })
})

describe('insertedWithin', () => {
    it('gives the geometry back when no edge is the one given', () => {
        const result = insertedWithin(
            BENT,
            [
                [7, 7],
                [8, 8]
            ],
            [7.5, 7.5]
        )
        expect(result.geometry).toBe(BENT)
        expect(result.refs).toEqual([])
    })
})

describe('droppedAt', () => {
    it('drops the vertex wherever enough others remain', () => {
        expect(droppedAt(LINE_THROUGH, SHARED)).toEqual({
            type: 'LineString',
            coordinates: [
                [0, 0],
                [9, 9]
            ]
        })
    })

    it('drops one of the two vertices of a ring, and leaves the ring at its minimum', () => {
        expect(droppedAt(POLYGON_TWICE, SHARED)).toEqual({
            type: 'Polygon',
            coordinates: [
                [
                    [5, 5],
                    [9, 0],
                    [0, 9],
                    [5, 5]
                ]
            ]
        })
    })

    it('never drops a point', () => {
        const points: Geometry = {
            type: 'MultiPoint',
            coordinates: [
                [5, 5],
                [1, 1]
            ]
        }
        expect(droppedAt(points, SHARED)).toBe(points)
    })
})

describe('removedAt', () => {
    it.each<[string, Geometry]>([
        [
            'a line of two positions',
            {
                type: 'LineString',
                coordinates: [
                    [5, 5],
                    [9, 9]
                ]
            }
        ],
        ['a lone Point', { type: 'Point', coordinates: [5, 5] }],
        [
            'a MultiPoint point',
            {
                type: 'MultiPoint',
                coordinates: [
                    [5, 5],
                    [1, 1]
                ]
            }
        ],
        [
            'a polygon at its minimum',
            {
                type: 'Polygon',
                coordinates: [
                    [
                        [5, 5],
                        [9, 0],
                        [0, 9],
                        [5, 5]
                    ]
                ]
            }
        ],
        [
            'a hole at its minimum',
            {
                type: 'Polygon',
                coordinates: [
                    [
                        [0, 0],
                        [20, 0],
                        [20, 20],
                        [0, 0]
                    ],
                    [
                        [5, 5],
                        [7, 5],
                        [6, 7],
                        [5, 5]
                    ]
                ]
            }
        ],
        [
            'a collection of one Point',
            {
                type: 'GeometryCollection',
                geometries: [{ type: 'Point', coordinates: [5, 5] }]
            }
        ]
    ])('leaves out %s, which cannot lose the vertex', (_, geometry) => {
        expect(removedAt([setupNeighbour('a', geometry)], SHARED)).toEqual([])
    })

    it('removes the vertex from a hole that keeps three, and from the neighbours that can lose it', () => {
        const neighbours = [
            setupNeighbour('a', {
                type: 'LineString',
                coordinates: [
                    [5, 5],
                    [9, 9],
                    [1, 1]
                ]
            }),
            setupNeighbour('b', {
                type: 'LineString',
                coordinates: [
                    [5, 5],
                    [9, 9]
                ]
            }),
            setupNeighbour('c', {
                type: 'Polygon',
                coordinates: [
                    [
                        [0, 0],
                        [20, 0],
                        [20, 20],
                        [0, 0]
                    ],
                    [
                        [5, 5],
                        [7, 5],
                        [7, 7],
                        [6, 8],
                        [5, 5]
                    ]
                ]
            })
        ]
        expect(removedAt(neighbours, SHARED)).toEqual([
            setupNeighbour('a', {
                type: 'LineString',
                coordinates: [
                    [9, 9],
                    [1, 1]
                ]
            }),
            setupNeighbour('c', {
                type: 'Polygon',
                coordinates: [
                    [
                        [0, 0],
                        [20, 0],
                        [20, 20],
                        [0, 0]
                    ],
                    [
                        [7, 5],
                        [7, 7],
                        [6, 8],
                        [7, 5]
                    ]
                ]
            })
        ])
    })

    it('drops the vertex of the member of a collection that can lose it, and keeps the others', () => {
        const triangle = {
            type: 'Polygon',
            coordinates: [
                [
                    [5, 5],
                    [9, 0],
                    [0, 9],
                    [5, 5]
                ]
            ]
        }
        expect(
            removedAt(
                [
                    setupNeighbour('a', {
                        type: 'GeometryCollection',
                        geometries: [
                            triangle,
                            {
                                type: 'LineString',
                                coordinates: [
                                    [5, 5],
                                    [9, 9],
                                    [1, 1]
                                ]
                            }
                        ]
                    })
                ],
                SHARED
            )
        ).toEqual([
            setupNeighbour('a', {
                type: 'GeometryCollection',
                geometries: [
                    triangle,
                    {
                        type: 'LineString',
                        coordinates: [
                            [9, 9],
                            [1, 1]
                        ]
                    }
                ]
            })
        ])
    })
})

describe('sharedVertices', () => {
    it('gives the vertices of the geometry that a neighbour has, altitude aside', () => {
        const line: Geometry = {
            type: 'LineString',
            coordinates: [
                [0, 0],
                [5, 5, 70],
                [9, 9]
            ]
        }
        expect(
            sharedVertices(line, [setupNeighbour('a', { type: 'Point', coordinates: [5, 5] })])
        ).toEqual([[5, 5, 70]])
    })

    it('gives each place once', () => {
        expect(
            sharedVertices(POLYGON_TWICE, [
                setupNeighbour('a', { type: 'Point', coordinates: [5, 5, 70] })
            ])
        ).toEqual([[5, 5]])
    })

    it('gives nothing without a neighbour that has a vertex there', () => {
        expect(sharedVertices(LINE_THROUGH, [setupNeighbour('a', FAR)])).toEqual([])
    })
})

describe('merged', () => {
    it('replaces the neighbours changed, by id, and puts them last', () => {
        const a: Geometry = { type: 'Point', coordinates: [1, 1] }
        const b: Geometry = { type: 'Point', coordinates: [2, 2] }
        const changed: Geometry = { type: 'Point', coordinates: [3, 3] }
        expect(
            merged(
                [setupNeighbour('a', a), setupNeighbour('b', b)],
                [setupNeighbour('a', changed, 2)]
            )
        ).toEqual([setupNeighbour('b', b), setupNeighbour('a', changed, 2)])
    })
})

describe('snapAt', () => {
    it.each<[number, Snap | null]>([
        [9, { position: [59, 0] }],
        [10, { position: [60, 0] }],
        [11, null]
    ])('snaps to a vertex %i px away, the tolerance being 10 px', (offset, expected) => {
        expect(
            snapAt([50, 0], [{ type: 'Point', coordinates: [50 + offset, 0] }], [], setupScreen())
        ).toEqual(expected)
    })

    it('gives a vertex over an edge nearer to the pointer', () => {
        expect(
            snapAt(
                [50, 1],
                [
                    {
                        type: 'LineString',
                        coordinates: [
                            [0, 0],
                            [55, 0],
                            [100, 0]
                        ]
                    }
                ],
                [],
                setupScreen()
            )
        ).toEqual({ position: [55, 0] })
    })

    it('gives the edge a pointer is on, and no edge at its end', () => {
        const line: Geometry = {
            type: 'LineString',
            coordinates: [
                [0, 0],
                [100, 0]
            ]
        }
        expect(snapAt([50, 3], [line], [], setupScreen())).toEqual({
            position: [50, 0],
            edge: [
                [0, 0],
                [100, 0]
            ]
        })
        expect(snapAt([100, 3], [line], [], setupScreen())).toEqual({ position: [100, 0] })
    })

    it('ignores an edge beyond the tolerance', () => {
        const line: Geometry = {
            type: 'LineString',
            coordinates: [
                [0, 0],
                [100, 0]
            ]
        }
        expect(snapAt([50, 11], [line], [], setupScreen())).toBeNull()
    })

    it.each<[string, Pixel, Geometry[], Position[], Snap]>([
        [
            'a vertex of a neighbour',
            [58, 0],
            [{ type: 'Point', coordinates: [60, 0, 120] }],
            [],
            { position: [60, 0] }
        ],
        ['a vertex being drawn', [58, 0], [], [[60, 0, 120]], { position: [60, 0] }],
        [
            'an edge of a neighbour',
            [50, 3],
            [
                {
                    type: 'LineString',
                    coordinates: [
                        [0, 0, 5],
                        [100, 0, 9]
                    ]
                }
            ],
            [],
            {
                position: [50, 0],
                edge: [
                    [0, 0, 5],
                    [100, 0, 9]
                ]
            }
        ]
    ])('keeps two numbers for the position of %s', (_, pointer, neighbours, vertices, expected) => {
        expect(snapAt(pointer, neighbours, vertices, setupScreen())).toEqual(expected)
    })

    it('ignores the neighbours far away', () => {
        expect(
            snapAt(
                [50, 3],
                [
                    { type: 'Point', coordinates: [500, 500] },
                    {
                        type: 'LineString',
                        coordinates: [
                            [1000, 1000],
                            [1100, 1000]
                        ]
                    }
                ],
                [],
                setupScreen()
            )
        ).toBeNull()
    })

    it('gives nothing when the screen converts no position', () => {
        const line: Geometry = {
            type: 'LineString',
            coordinates: [
                [0, 0],
                [100, 0]
            ]
        }
        expect(snapAt([50, 0], [line], [], { pixel: () => null, position: () => null })).toBeNull()
    })
})

describe('handleAt', () => {
    it('gives a vertex over the middle of an edge', () => {
        expect(handleAt(BENT, [1, 0], setupScreen(), 3)).toEqual({
            ref: { member: 0, part: 0, ring: 0, index: 0 },
            at: [0, 0]
        })
    })

    it('gives the middle of an edge as the place to add a vertex', () => {
        expect(handleAt(BENT, [5, 0], setupScreen(), 2)).toEqual({
            ref: { member: 0, part: 0, ring: 0, index: 1 },
            edge: [
                [0, 0],
                [10, 0]
            ],
            at: [5, 0]
        })
    })
})

const MIDDLE: Handle = {
    ref: { member: 0, part: 0, ring: 0, index: 1 },
    edge: [
        [0, 0],
        [10, 0]
    ],
    at: [5, 0]
}
const SEGMENT: Geometry = {
    type: 'LineString',
    coordinates: [
        [0, 0],
        [10, 0]
    ]
}
const SHARED_PARTS: Geometry = {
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
                [0, 0],
                [10, 10],
                [12, 10],
                [0, 0]
            ]
        ]
    ]
}
const AT_ORIGIN: Handle = { ref: { member: 0, part: 0, ring: 0, index: 0 }, at: [0, 0] }

describe('startDrag and draggedTo', () => {
    it('moves the one vertex alone without topological editing', () => {
        const drag = startDrag(SHARED_PARTS, AT_ORIGIN, null)
        expect(drag.refs).toEqual([AT_ORIGIN.ref])
        expect(draggedTo(drag, [6, 1]).geometry).toEqual({
            type: 'MultiPolygon',
            coordinates: [
                [
                    [
                        [6, 1],
                        [4, 0],
                        [4, 3],
                        [6, 1]
                    ]
                ],
                [
                    [
                        [0, 0],
                        [10, 10],
                        [12, 10],
                        [0, 0]
                    ]
                ]
            ]
        })
    })

    it('moves every vertex at the same place with topological editing, and leaves those out of own', () => {
        const drag = startDrag(SHARED_PARTS, AT_ORIGIN, [])
        expect(drag.own).toEqual([
            [4, 0],
            [4, 3],
            [10, 10],
            [12, 10]
        ])
        expect(draggedTo(drag, [6, 1]).geometry).toEqual({
            type: 'MultiPolygon',
            coordinates: [
                [
                    [
                        [6, 1],
                        [4, 0],
                        [4, 3],
                        [6, 1]
                    ]
                ],
                [
                    [
                        [6, 1],
                        [10, 10],
                        [12, 10],
                        [6, 1]
                    ]
                ]
            ]
        })
    })

    it('moves the point and the line end of a collection together', () => {
        const collection: Geometry = {
            type: 'GeometryCollection',
            geometries: [
                { type: 'Point', coordinates: [5, 5] },
                {
                    type: 'LineString',
                    coordinates: [
                        [0, 0],
                        [5, 5]
                    ]
                }
            ]
        }
        const drag = startDrag(
            collection,
            { ref: { member: 0, part: 0, ring: 0, index: 0 }, at: [5, 5] },
            []
        )
        expect(draggedTo(drag, [6, 6]).geometry).toEqual({
            type: 'GeometryCollection',
            geometries: [
                { type: 'Point', coordinates: [6, 6] },
                {
                    type: 'LineString',
                    coordinates: [
                        [0, 0],
                        [6, 6]
                    ]
                }
            ]
        })
    })

    it('adds the vertex on each edge the geometry has there, then moves them all', () => {
        const twice: Geometry = {
            type: 'GeometryCollection',
            geometries: [SEGMENT, SEGMENT]
        }
        const drag = startDrag(
            twice,
            { ref: { member: 0, part: 0, ring: 0, index: 1 }, edge: EDGE, at: [5, 0] },
            []
        )
        expect(draggedTo(drag, [6, 1]).geometry).toEqual({
            type: 'GeometryCollection',
            geometries: [
                {
                    type: 'LineString',
                    coordinates: [
                        [0, 0],
                        [6, 1],
                        [10, 0]
                    ]
                },
                {
                    type: 'LineString',
                    coordinates: [
                        [0, 0],
                        [6, 1],
                        [10, 0]
                    ]
                }
            ]
        })
    })

    it('adds then moves a vertex on an edge without topological editing, and changes no neighbour', () => {
        const drag = startDrag(BENT, MIDDLE, null)
        const { geometry, changed } = draggedTo(drag, [6, 1])
        expect(geometry).toEqual({
            type: 'LineString',
            coordinates: [
                [0, 0],
                [6, 1],
                [10, 0],
                [10, 10]
            ]
        })
        expect(changed).toEqual([])
    })

    it('inserts the vertex of a middle, then moves it, along a shared edge too', () => {
        const drag = startDrag(BENT, MIDDLE, [setupNeighbour('b', SEGMENT)])
        expect(drag.geometry).toEqual({
            type: 'LineString',
            coordinates: [
                [0, 0],
                [5, 0],
                [10, 0],
                [10, 10]
            ]
        })
        const { geometry, changed } = draggedTo(drag, [6, 1])
        expect(geometry).toEqual({
            type: 'LineString',
            coordinates: [
                [0, 0],
                [6, 1],
                [10, 0],
                [10, 10]
            ]
        })
        expect(changed).toEqual([
            setupNeighbour('b', {
                type: 'LineString',
                coordinates: [
                    [0, 0],
                    [6, 1],
                    [10, 0]
                ]
            })
        ])
    })
})

describe('putOnEdges', () => {
    it('puts a vertex on the neighbours of a snapped edge, and on no other', () => {
        const neighbours = [
            setupNeighbour('a', SEGMENT),
            setupNeighbour('b', {
                type: 'LineString',
                coordinates: [
                    [20, 0],
                    [30, 0]
                ]
            })
        ]
        const snaps: Snap[] = [
            {
                position: [5, 0],
                edge: [
                    [0, 0],
                    [10, 0]
                ]
            },
            { position: [25, 0] }
        ]
        expect(putOnEdges(neighbours, snaps)).toEqual([
            setupNeighbour('a', {
                type: 'LineString',
                coordinates: [
                    [0, 0],
                    [5, 0],
                    [10, 0]
                ]
            })
        ])
    })
})
