import { describe, expect, it } from 'vitest'
import { isWkt, readWkt, writeWkt } from '../wkt'

const textOf = (wkt: string): string => {
    const read = readWkt(wkt, 4326)
    if (!read.ok) throw new Error(`${wkt} is not read: ${read.reason}`)
    return read.text
}

const readable: [string, string][] = [
    ['point(2.350 48.85)', '{"type":"Point","coordinates":[2.350,48.85]}'],
    ['SRID=4326;POINTZ(+.5 5. 007)', '{"type":"Point","coordinates":[0.5,5,7]}'],
    ['MULTIPOINT (1 2, (3 4))', '{"type":"MultiPoint","coordinates":[[1,2],[3,4]]}'],
    ['LINESTRING Z (1 2 3, 4 5 6)', '{"type":"LineString","coordinates":[[1,2,3],[4,5,6]]}'],
    ['POLYGON((0 0,1 0,1 1,0 0))', '{"type":"Polygon","coordinates":[[[0,0],[1,0],[1,1],[0,0]]]}'],
    [
        'MULTILINESTRING ((0 0, 1 1), (2 2, 3 3))',
        '{"type":"MultiLineString","coordinates":[[[0,0],[1,1]],[[2,2],[3,3]]]}'
    ],
    [
        'MULTIPOLYGON (((0 0,4 0,4 4,0 4,0 0),(1 1,2 1,2 2,1 1)))',
        '{"type":"MultiPolygon","coordinates":[[[[0,0],[4,0],[4,4],[0,4],[0,0]],[[1,1],[2,1],[2,2],[1,1]]]]}'
    ],
    [
        'GEOMETRYCOLLECTION (POINT (1 2), GEOMETRYCOLLECTION (LINESTRING (0 0, 1 1)))',
        '{"type":"GeometryCollection","geometries":[{"type":"Point","coordinates":[1,2]},{"type":"GeometryCollection","geometries":[{"type":"LineString","coordinates":[[0,0],[1,1]]}]}]}'
    ],
    ['MULTIPOINT EMPTY', '{"type":"MultiPoint","coordinates":[]}'],
    ['GEOMETRYCOLLECTION EMPTY', '{"type":"GeometryCollection","geometries":[]}']
]

describe('readWkt', () => {
    it.each(readable)('reads %s', (wkt, text) => {
        expect(readWkt(wkt, 4326)).toEqual({ ok: true, text })
    })

    it.each(['POINT ZM (1 2 3 4)', 'POINTM(1 2 3)', 'POINT (1 2 3 4)'])(
        'refuses %s for its measures',
        (wkt) => {
            expect(readWkt(wkt, 4326)).toEqual({ ok: false, reason: 'measure' })
        }
    )

    it.each(['POINT EMPTY', 'POINT (1-2)', 'POINT Z (1 2)', 'POINT (1 2) x', 'POINT(1e999 0)'])(
        'refuses %s as a syntax error',
        (wkt) => {
            expect(readWkt(wkt, 4326)).toEqual({ ok: false, reason: 'syntax' })
        }
    )

    it('refuses collections nested 40 deep', () => {
        const deep = `${'GEOMETRYCOLLECTION ('.repeat(40)}POINT (1 2)${')'.repeat(40)}`

        expect(readWkt(deep, 4326)).toEqual({ ok: false, reason: 'syntax' })
    })

    it('refuses the srid of another projection, and gives it', () => {
        expect(readWkt('SRID=2154;POINT (1 2)', 4326)).toEqual({
            ok: false,
            reason: 'srid',
            given: 2154
        })
    })
})

describe('isWkt', () => {
    it.each([' point (1 2)', 'SRID=2154;POINT (1 2)', 'POINTZ (1 2 3)'])('takes %j', (text) => {
        expect(isWkt(text)).toBe(true)
    })

    it.each(['{"type":"Point","coordinates":[1,2]}', 'POINTX (1 2)', ''])('refuses %j', (text) => {
        expect(isWkt(text)).toBe(false)
    })
})

describe('writeWkt', () => {
    it.each([
        [
            'a multiple point',
            '{"type":"MultiPoint","coordinates":[[1,2],[3,4]]}',
            'MULTIPOINT ((1 2), (3 4))'
        ],
        ['altitudes', '{"type":"Point","coordinates":[2.35,48.85,35]}', 'POINT Z (2.35 48.85 35)'],
        [
            'positions of which some have no altitude',
            '{"type":"LineString","coordinates":[[1,2,3],[4,5]]}',
            'LINESTRING (1 2, 4 5)'
        ],
        [
            'digits beyond the safe integers',
            '{"type":"Point","coordinates":[9007199254740993,1.50]}',
            'POINT (9007199254740993 1.50)'
        ],
        [
            'an empty collection',
            '{"type":"GeometryCollection","geometries":[]}',
            'GEOMETRYCOLLECTION EMPTY'
        ]
    ])('writes %s', (_name, json, wkt) => {
        expect(writeWkt(json)).toBe(wkt)
    })

    it.each(['', '{}', 'POINT (1 2)', '{"type":"Point","coordinates":["1","2"]}'])(
        'gives null for %j',
        (text) => {
            expect(writeWkt(text)).toBeNull()
        }
    )

    it.each(readable)('keeps %s through a read, a write and a read', (wkt) => {
        const text = textOf(wkt)

        expect(readWkt(writeWkt(text) ?? '', 4326)).toEqual({ ok: true, text })
    })
})
