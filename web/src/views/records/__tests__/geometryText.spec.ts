import { describe, expect, it } from 'vitest'
import type { Shape } from '@/api/schema'
import { geometryHint, geometryText } from '../geometryText'

describe('geometryText', () => {
    it.each([
        ['a point', '{"type":"Point","coordinates":[2.35,48.85]}', 'POINT (2.35 48.85)'],
        [
            'a point with an altitude',
            '{"type":"Point","coordinates":[2.35,48.85,35]}',
            'POINT Z (2.35 48.85 35)'
        ],
        ['a line', '{"type":"LineString","coordinates":[[0,0],[1,1]]}', 'LINESTRING (0 0, 1 1)'],
        [
            'a polygon',
            '{"type":"Polygon","coordinates":[[[0,0],[1,0],[1,1],[0,1],[0,0]]]}',
            'POLYGON ((0 0, 1 0, 1 1, 0 1, 0 0))'
        ],
        [
            'an empty collection',
            '{"type":"GeometryCollection","geometries":[]}',
            'GEOMETRYCOLLECTION EMPTY'
        ],
        [
            'a collection',
            '{"type":"GeometryCollection","geometries":[{"type":"Point","coordinates":[0,0]},{"type":"LineString","coordinates":[[0,0],[1,1],[2,2]]},{"type":"Polygon","coordinates":[[[0,0],[1,0],[1,1],[0,0]]]}]}',
            'GEOMETRYCOLLECTION (POINT (0 0), LINESTRING (0 0, 1 1, 2 2), POLYGON ((0 0, 1 0, 1 1, 0 0)))'
        ]
    ])('gives %s', (_name, text, expected) => {
        expect(geometryText(text)).toBe(expected)
    })

    it('keeps every digit of a coordinate beyond the safe integers', () => {
        expect(geometryText('{"type":"Point","coordinates":[9007199254740993,1]}')).toBe(
            'POINT (9007199254740993 1)'
        )
    })

    it('cuts a text longer than 200 characters to 200 and an ellipsis', () => {
        const coordinates = Array.from({ length: 100 }, () => [1, 1])
        const text = JSON.stringify({ type: 'LineString', coordinates })

        expect(geometryText(text)).toBe(`LINESTRING (${'1 1, '.repeat(37)}1 1…`)
    })

    it.each([
        ['a text that is no JSON', 'not json'],
        ['a JSON that is no geometry', '{"a":1}'],
        ['a type that is no geometry', '{"type":"Feature"}'],
        [
            'a collection whose geometries are no list',
            '{"type":"GeometryCollection","geometries":{}}'
        ]
    ])('leaves %s as it is', (_name, text) => {
        expect(geometryText(text)).toBe(text)
    })
})

describe('geometryHint', () => {
    it.each<[Shape, string]>([
        [
            'point',
            'GeoJSON attendu\u00a0: {"type":"Point","coordinates":[x,y]}, ou «\u00a0MultiPoint\u00a0» pour plusieurs. Coordonnées en EPSG:4326, x avant y, puis une altitude facultative. Le WKT est pris aussi.'
        ],
        [
            'linestring',
            'GeoJSON attendu\u00a0: {"type":"LineString","coordinates":[[x1,y1],[x2,y2]]}, ou «\u00a0MultiLineString\u00a0» pour plusieurs. Coordonnées en EPSG:4326, x avant y, puis une altitude facultative. Le WKT est pris aussi.'
        ],
        [
            'polygon',
            'GeoJSON attendu\u00a0: {"type":"Polygon","coordinates":[[[x1,y1],[x2,y2],[x3,y3],[x1,y1]]]}, ou «\u00a0MultiPolygon\u00a0» pour plusieurs. Coordonnées en EPSG:4326, x avant y, puis une altitude facultative. Le WKT est pris aussi.'
        ],
        [
            'geometrycollection',
            'GeoJSON attendu\u00a0: {"type":"GeometryCollection","geometries":[{"type":"Point","coordinates":[x,y]}]}. Coordonnées en EPSG:4326, x avant y, puis une altitude facultative. Le WKT est pris aussi.'
        ]
    ])('gives the GeoJSON expected for a %s', (shape, hint) => {
        expect(geometryHint({ name: 'place', type: 'geometry', shape })).toBe(hint)
    })
})
