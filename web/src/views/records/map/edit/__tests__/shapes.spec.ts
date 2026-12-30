import type { Shape } from '@/api/schema'
import { describe, expect, it } from 'vitest'
import {
    edgesOf,
    formOf,
    readGeometry,
    ringsOf,
    singleFrom,
    verticesOf,
    type Geometry,
    type Single
} from '../shapes'

const POINT: Single = { type: 'Point', coordinates: [2, 46] }
const MULTI_POINT: Single = {
    type: 'MultiPoint',
    coordinates: [
        [2, 46],
        [3, 47, 120]
    ]
}
const LINE: Single = {
    type: 'LineString',
    coordinates: [
        [0, 0],
        [4, 0],
        [4, 3]
    ]
}
const MULTI_LINE: Single = {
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
const POLYGON: Single = {
    type: 'Polygon',
    coordinates: [
        [
            [0, 0],
            [4, 0],
            [4, 3],
            [0, 0]
        ],
        [
            [1, 1],
            [2, 1],
            [2, 2],
            [1, 1]
        ]
    ]
}
const MULTI_POLYGON: Single = {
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
const EMPTY: Geometry = { type: 'GeometryCollection', geometries: [] }
const NESTED: Geometry = {
    type: 'GeometryCollection',
    geometries: [POINT, { type: 'GeometryCollection', geometries: [LINE] }]
}
const COLLECTION: Geometry = { type: 'GeometryCollection', geometries: [POINT, POLYGON] }

const SINGLES: [string, Single][] = [
    ['a Point', POINT],
    ['a MultiPoint', MULTI_POINT],
    ['a LineString', LINE],
    ['a MultiLineString', MULTI_LINE],
    ['a Polygon with a hole', POLYGON],
    ['a MultiPolygon', MULTI_POLYGON]
]

const FORMS: [string, Shape, Geometry][] = [
    ['a Point', 'point', POINT],
    ['a MultiPoint', 'point', MULTI_POINT],
    ['a LineString', 'linestring', LINE],
    ['a MultiLineString', 'linestring', MULTI_LINE],
    ['a Polygon with a hole', 'polygon', POLYGON],
    ['a MultiPolygon', 'polygon', MULTI_POLYGON],
    ['an empty collection', 'geometrycollection', EMPTY]
]

const INVALID: [string, string, Shape][] = [
    ['a text that is no JSON', '{"type":"Point"', 'point'],
    ['a type the shape does not take', JSON.stringify(LINE), 'point'],
    ['a collection for a single shape', JSON.stringify(NESTED), 'point'],
    ['a collection with a nested one', JSON.stringify(NESTED), 'geometrycollection'],
    [
        'an unclosed ring',
        JSON.stringify({
            type: 'Polygon',
            coordinates: [
                [
                    [0, 0],
                    [4, 0],
                    [4, 3],
                    [0, 1]
                ]
            ]
        }),
        'polygon'
    ],
    ['a line of one position', '{"type":"LineString","coordinates":[[0,0]]}', 'linestring'],
    ['a position of one number', '{"type":"Point","coordinates":[2]}', 'point'],
    ['a position of four numbers', '{"type":"Point","coordinates":[2,46,1,2]}', 'point'],
    [
        'a member that is invalid',
        '{"type":"GeometryCollection","geometries":[{"type":"Point","coordinates":[2]}]}',
        'geometrycollection'
    ]
]

describe('readGeometry', () => {
    it.each(['', '   '])('reads %j as empty', (text) => {
        expect(readGeometry(text, 'point')).toEqual({ kind: 'empty' })
    })

    it.each(FORMS)('reads %s as a geometry of its shape', (_, shape, geometry) => {
        expect(readGeometry(JSON.stringify(geometry), shape)).toEqual({
            kind: 'geometry',
            geometry
        })
    })

    it.each(INVALID)('reads %s as invalid', (_, text, shape) => {
        expect(readGeometry(text, shape)).toEqual({ kind: 'invalid' })
    })
})

describe('ringsOf, edgesOf and verticesOf', () => {
    it('gives each ring without repeating its first position', () => {
        expect(ringsOf(POLYGON).map(({ positions }) => positions)).toEqual([
            [
                [0, 0],
                [4, 0],
                [4, 3]
            ],
            [
                [1, 1],
                [2, 1],
                [2, 2]
            ]
        ])
    })

    it('closes the last edge of a polygon ring and not that of a line', () => {
        expect(edgesOf(POLYGON)[2]?.ends).toEqual([
            [4, 3],
            [0, 0]
        ])
        expect(edgesOf(LINE).map(({ ends }) => ends)).toEqual([
            [
                [0, 0],
                [4, 0]
            ],
            [
                [4, 0],
                [4, 3]
            ]
        ])
    })

    it('gives the member, part and ring of each ring, and the index of each edge', () => {
        expect(ringsOf(COLLECTION).map(({ member, part, ring }) => [member, part, ring])).toEqual([
            [0, 0, 0],
            [1, 0, 0],
            [1, 0, 1]
        ])
        expect(edgesOf(MULTI_POLYGON).at(-1)?.ref).toEqual({
            member: 0,
            part: 1,
            ring: 0,
            index: 3
        })
    })

    it('gives every vertex, or all but the one left out', () => {
        expect(verticesOf(POLYGON)).toEqual([
            [0, 0],
            [4, 0],
            [4, 3],
            [1, 1],
            [2, 1],
            [2, 2]
        ])
        expect(verticesOf(POLYGON, { member: 0, part: 0, ring: 1, index: 0 })).toEqual([
            [0, 0],
            [4, 0],
            [4, 3],
            [2, 1],
            [2, 2]
        ])
    })

    it.each(SINGLES)('gives back %s as it was', (_, geometry) => {
        expect(singleFrom(formOf(geometry))).toEqual(geometry)
    })
})
