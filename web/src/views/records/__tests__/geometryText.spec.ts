import { describe, expect, it } from 'vitest'
import type { Shape } from '@/api/schema'
import { geometryHint, geometryText } from '../geometryText'

describe('geometryText', () => {
    it.each([
        ['a point', '{"type":"Point","coordinates":[2.35,48.85]}', 'Point (2,35\u00a0; 48,85)'],
        [
            'a multiple form of one point',
            '{"type":"MultiPoint","coordinates":[[2.35,48.85]]}',
            'Point (2,35\u00a0; 48,85)'
        ],
        [
            'a multiple form of three points',
            '{"type":"MultiPoint","coordinates":[[0,0],[1,1],[2,2]]}',
            'Point, 3 sommets'
        ],
        [
            'a line of two positions',
            '{"type":"LineString","coordinates":[[0,0],[1,1]]}',
            'Ligne, 2 sommets'
        ],
        [
            'a polygon, its closing position aside',
            '{"type":"Polygon","coordinates":[[[0,0],[1,0],[1,1],[0,1],[0,0]]]}',
            'Polygone, 4 sommets'
        ],
        [
            'the rings of a polygon, added up',
            '{"type":"Polygon","coordinates":[[[0,0],[4,0],[4,4],[0,4],[0,0]],[[1,1],[2,1],[2,2],[1,1]]]}',
            'Polygone, 7 sommets'
        ],
        [
            'the parts of a multiple line, added up',
            '{"type":"MultiLineString","coordinates":[[[0,0],[1,1]],[[2,2],[3,3]]]}',
            'Ligne, 4 sommets'
        ],
        [
            'a point with an altitude',
            '{"type":"Point","coordinates":[2.35,48.85,35]}',
            'Point (2,35\u00a0; 48,85\u00a0; 35)'
        ],
        [
            'a multiple form of one point with an altitude',
            '{"type":"MultiPoint","coordinates":[[2.35,48.85,35]]}',
            'Point (2,35\u00a0; 48,85\u00a0; 35)'
        ],
        [
            'a line of two positions with altitudes',
            '{"type":"LineString","coordinates":[[0,0,1],[1,1,2]]}',
            'Ligne, 2 sommets'
        ],
        [
            'a polygon with altitudes, its closing position aside',
            '{"type":"Polygon","coordinates":[[[0,0,1],[1,0,1],[1,1,1],[0,1,1],[0,0,1]]]}',
            'Polygone, 4 sommets'
        ],
        ['an empty collection', '{"type":"GeometryCollection","geometries":[]}', 'Collection vide'],
        [
            'a collection of one geometry',
            '{"type":"GeometryCollection","geometries":[{"type":"Point","coordinates":[1,1]}]}',
            'Collection, 1 géométrie'
        ],
        [
            'a collection of three geometries, not their vertices',
            '{"type":"GeometryCollection","geometries":[{"type":"Point","coordinates":[0,0]},{"type":"LineString","coordinates":[[0,0],[1,1],[2,2]]},{"type":"Polygon","coordinates":[[[0,0],[1,0],[1,1],[0,0]]]}]}',
            'Collection, 3 géométries'
        ]
    ])('gives %s', (_name, text, expected) => {
        expect(geometryText(text)).toBe(expected)
    })

    it('keeps every digit of a coordinate beyond the safe integers', () => {
        const text = geometryText('{"type":"Point","coordinates":[9007199254740993,1]}')

        expect(text.replace(/\D/g, '')).toBe('90071992547409931')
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
