import { describe, expect, it } from 'vitest'
import { projectionOf, type Projection } from '@/views/records/map/projecting'
import { boundsOf, rowFeatures } from '../rowFeatures'

const POINT = { type: 'Point', coordinates: [2, 46] }
const LINE = {
    type: 'LineString',
    coordinates: [
        [-1, 45],
        [5, 50]
    ]
}
const POLYGON = {
    type: 'Polygon',
    coordinates: [
        [
            [0, 40],
            [3, 40],
            [3, 42],
            [0, 40]
        ]
    ]
}
const COLLECTION = { type: 'GeometryCollection', geometries: [POINT, LINE] }
const OUT_OF_RANGE = { type: 'Point', coordinates: [2, 91] }

const setupProjection = (srid: number): Projection => {
    const projection = projectionOf(srid)
    if (projection === null) throw new Error(`no projection of ${srid}`)
    return projection
}

const wgs84 = setupProjection(4326)

describe('rowFeatures', () => {
    it('gives each feature the rank of its row as id', () => {
        const features = rowFeatures([{ a: POINT }, { a: LINE }], 'a', wgs84)

        expect(features.map(({ properties }) => properties.id)).toEqual(['0', '1'])
        expect(features[0]).toEqual({ type: 'Feature', geometry: POINT, properties: { id: '0' } })
    })

    it('gives one feature per member of a collection, all with the rank of its row', () => {
        const features = rowFeatures([{ a: POINT }, { a: COLLECTION }], 'a', wgs84)

        expect(features.map(({ properties }) => properties.id)).toEqual(['0', '1', '1'])
        expect(features.slice(1).map(({ geometry }) => geometry.type)).toEqual([
            'Point',
            'LineString'
        ])
    })

    it('skips an absent, null, empty or unconvertible geometry without shifting the ranks', () => {
        const features = rowFeatures(
            [
                { a: POINT },
                {},
                { a: null },
                { a: { type: 'GeometryCollection', geometries: [] } },
                { a: OUT_OF_RANGE },
                { a: LINE }
            ],
            'a',
            wgs84
        )

        expect(features.map(({ properties }) => properties.id)).toEqual(['0', '5'])
    })

    it('converts the positions by the projection', () => {
        const features = rowFeatures(
            [{ a: { type: 'Point', coordinates: [111319.4907932736, 0] } }],
            'a',
            setupProjection(3857)
        )

        expect(features[0]?.geometry).toEqual({
            type: 'Point',
            coordinates: [expect.closeTo(1, 6), expect.closeTo(0, 6)]
        })
    })
})

describe('boundsOf', () => {
    it('gives west, south, east and north over every shape', () => {
        const features = rowFeatures([{ a: POINT }, { a: LINE }, { a: POLYGON }], 'a', wgs84)

        expect(boundsOf(features)).toEqual([-1, 40, 5, 50])
    })

    it('gives the position of a single point as both corners', () => {
        expect(boundsOf(rowFeatures([{ a: POINT }], 'a', wgs84))).toEqual([2, 46, 2, 46])
    })

    it('gives null for no feature', () => {
        expect(boundsOf([])).toBeNull()
    })
})
