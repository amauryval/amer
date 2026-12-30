import { describe, expect, it } from 'vitest'
import type { Measures } from '@/api/geometry'
import { formatArea, formatDegrees, formatDistance } from '@/i18n/formats'
import { countsOf, type Counts } from '../geometryCounts'
import type { Geometry, Single } from '../map/edit/shapes'
import { countLines, measureLines, type Line } from '../measureLines'

const RING = [
    [0, 0],
    [1, 0],
    [0, 1],
    [0, 0]
]
const HOLE = [
    [0.2, 0.2],
    [0.4, 0.2],
    [0.2, 0.4],
    [0.2, 0.2]
]

const point: Single = { type: 'Point', coordinates: [1, 2] }
const line: Single = {
    type: 'LineString',
    coordinates: [
        [0, 0],
        [1, 0],
        [1, 1]
    ]
}
const polygon: Single = { type: 'Polygon', coordinates: [RING, HOLE] }
const multiPoint: Single = {
    type: 'MultiPoint',
    coordinates: [
        [0, 0],
        [1, 0],
        [2, 0]
    ]
}
const multiPolygon: Single = { type: 'MultiPolygon', coordinates: [[RING], [RING]] }

const NONE: Measures = { length: null, area: null, perimeter: null, position: null }

const pairsOf = (lines: Line[]) => lines.map(({ label, value }) => [label, value])

describe('countsOf', () => {
    it.each<[string, Geometry, Counts]>([
        ['a point', point, { vertices: 1, parts: 0, holes: 0, objects: null }],
        ['a line', line, { vertices: 3, parts: 0, holes: 0, objects: null }],
        ['a polygon with a hole', polygon, { vertices: 6, parts: 0, holes: 1, objects: null }],
        [
            'a multiple point of one',
            { type: 'MultiPoint', coordinates: [[0, 0]] },
            { vertices: 1, parts: 0, holes: 0, objects: null }
        ],
        [
            'a multiple point of three',
            multiPoint,
            { vertices: 3, parts: 3, holes: 0, objects: null }
        ],
        [
            'a multiple polygon of two',
            multiPolygon,
            { vertices: 6, parts: 2, holes: 0, objects: null }
        ],
        [
            'a collection',
            {
                type: 'GeometryCollection',
                geometries: [point, multiPoint, line, { type: 'Polygon', coordinates: [RING] }]
            },
            { vertices: 10, parts: 0, holes: 0, objects: { point: 4, line: 1, polygon: 1 } }
        ],
        [
            'a collection with a hole',
            { type: 'GeometryCollection', geometries: [polygon] },
            { vertices: 6, parts: 0, holes: 1, objects: { point: 0, line: 0, polygon: 1 } }
        ]
    ])('counts %s', (_name, geometry, counts) => {
        expect(countsOf(geometry)).toEqual(counts)
    })
})

describe('countLines', () => {
    it.each<[string, Counts, string[][]]>([
        ['a point', { vertices: 1, parts: 0, holes: 0, objects: null }, [['Sommets', '1']]],
        [
            'a polygon with a hole',
            { vertices: 6, parts: 0, holes: 1, objects: null },
            [
                ['Sommets', '6'],
                ['Trous', '1']
            ]
        ],
        [
            'a multiple point of three',
            { vertices: 3, parts: 3, holes: 0, objects: null },
            [
                ['Sommets', '3'],
                ['Parties', '3']
            ]
        ],
        [
            'a collection',
            { vertices: 10, parts: 0, holes: 0, objects: { point: 4, line: 1, polygon: 1 } },
            [
                ['Sommets', '10'],
                ['Points', '4'],
                ['Lignes', '1'],
                ['Polygones', '1']
            ]
        ],
        [
            'a collection of points only',
            { vertices: 2, parts: 0, holes: 0, objects: { point: 2, line: 0, polygon: 0 } },
            [
                ['Sommets', '2'],
                ['Points', '2']
            ]
        ],
        [
            'a collection with a hole',
            { vertices: 6, parts: 0, holes: 1, objects: { point: 0, line: 0, polygon: 1 } },
            [
                ['Sommets', '6'],
                ['Trous', '1'],
                ['Polygones', '1']
            ]
        ]
    ])('lists the counts of %s', (_name, counts, expected) => {
        expect(pairsOf(countLines(counts))).toEqual(expected)
    })
})

describe('measureLines', () => {
    it.each<[string, Measures, string[][]]>([
        [
            'a position alone',
            { ...NONE, position: [2.35, 48.85] },
            [
                ['Longitude', '2,350000'],
                ['Latitude', '48,850000']
            ]
        ],
        [
            'every figure, in order',
            { position: [2.35, 48.85], length: 1500, area: 12345, perimeter: 0.004 },
            [
                ['Longitude', '2,350000'],
                ['Latitude', '48,850000'],
                ['Longueur', '1,5\u00a0km'],
                ['Surface', '1,23\u00a0ha'],
                ['Périmètre', '0,004\u00a0m']
            ]
        ],
        [
            'an area and a perimeter, without a length',
            { ...NONE, area: 42, perimeter: 10 },
            [
                ['Surface', '42\u00a0m²'],
                ['Périmètre', '10\u00a0m']
            ]
        ],
        ['a length of zero', { ...NONE, length: 0 }, [['Longueur', '0\u00a0m']]],
        ['no figure', NONE, []]
    ])('lists %s, the null figures left out', (_name, measures, expected) => {
        expect(pairsOf(measureLines(measures))).toEqual(expected)
    })
})

describe('formatDistance', () => {
    it.each<[number, string]>([
        [0, '0\u00a0m'],
        [0.004, '0,004\u00a0m'],
        [42.5, '42,5\u00a0m'],
        [999, '999\u00a0m'],
        [1000, '1\u00a0km'],
        [1500, '1,5\u00a0km'],
        [12345.6, '12,3\u00a0km']
    ])('formats %d metres', (metres, text) => {
        expect(formatDistance(metres)).toBe(text)
    })
})

describe('formatArea', () => {
    it.each<[number, string]>([
        [0.5, '0,5\u00a0m²'],
        [42, '42\u00a0m²'],
        [10_000, '1\u00a0ha'],
        [12_345, '1,23\u00a0ha'],
        [1_000_000, '1\u00a0km²'],
        [2_500_000, '2,5\u00a0km²']
    ])('formats %d square metres', (squareMetres, text) => {
        expect(formatArea(squareMetres)).toBe(text)
    })
})

describe('formatDegrees', () => {
    it.each<[number, string]>([
        [2.35, '2,350000'],
        [-0.5, '-0,500000'],
        [0, '0,000000']
    ])('formats %d degrees with six decimals', (degrees, text) => {
        expect(formatDegrees(degrees)).toBe(text)
    })
})
