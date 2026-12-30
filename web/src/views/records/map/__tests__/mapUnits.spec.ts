import { describe, expect, it } from 'vitest'
import { backgroundOf, styleOf } from '../background'
import { boxOf } from '../sameBox'

const POINT = { type: 'Point', coordinates: [2, 46] }

const numbersOf = (box: string | null) => (box ?? '').split(',').map(Number)

const expectExtent = (geometry: unknown, extent: [number, number, number, number]) => {
    const box = numbersOf(boxOf(geometry))
    expect(box).toHaveLength(4)
    box.forEach((value, index) => expect(value).toBeCloseTo(extent[index], 6))
}

describe('boxOf', () => {
    it('gives a box just around a point, strictly larger than it', () => {
        const [west, south, east, north] = numbersOf(boxOf(POINT))

        expect(west).toBeCloseTo(2, 6)
        expect(south).toBeCloseTo(46, 6)
        expect(east).toBeCloseTo(2, 6)
        expect(north).toBeCloseTo(46, 6)
        expect(west).toBeLessThan(2)
        expect(south).toBeLessThan(46)
        expect(east).toBeGreaterThan(2)
        expect(north).toBeGreaterThan(46)
    })

    it.each([
        [
            'a LineString',
            {
                type: 'LineString',
                coordinates: [
                    [0, 1],
                    [3, 4]
                ]
            },
            [0, 1, 3, 4]
        ],
        [
            'a Polygon',
            {
                type: 'Polygon',
                coordinates: [
                    [
                        [0, 0],
                        [4, 0],
                        [4, 3],
                        [0, 3],
                        [0, 0]
                    ]
                ]
            },
            [0, 0, 4, 3]
        ],
        [
            'a MultiPolygon',
            {
                type: 'MultiPolygon',
                coordinates: [
                    [
                        [
                            [0, 0],
                            [1, 0],
                            [1, 1],
                            [0, 0]
                        ]
                    ],
                    [
                        [
                            [5, 5],
                            [6, 5],
                            [6, 7],
                            [5, 5]
                        ]
                    ]
                ]
            },
            [0, 0, 6, 7]
        ],
        [
            'a GeometryCollection',
            {
                type: 'GeometryCollection',
                geometries: [
                    { type: 'Point', coordinates: [-3, -2] },
                    {
                        type: 'LineString',
                        coordinates: [
                            [1, 1],
                            [2, 9]
                        ]
                    }
                ]
            },
            [-3, -2, 2, 9]
        ]
    ])('gives the extent of %s', (_, geometry, extent) => {
        expectExtent(geometry, extent as [number, number, number, number])
    })

    it('ignores the altitude of a position', () => {
        expectExtent({ type: 'Point', coordinates: [2, 46, 120] }, [2, 46, 2, 46])
        expectExtent(
            {
                type: 'LineString',
                coordinates: [
                    [0, 1, 50],
                    [3, 4, 90]
                ]
            },
            [0, 1, 3, 4]
        )
    })

    it.each([
        ['null', null],
        ['no coordinates', { type: 'Point' }],
        ['no position', { type: 'Point', coordinates: [] }],
        ['an empty collection', { type: 'GeometryCollection', geometries: [] }]
    ])('gives no box for %s', (_, geometry) => {
        expect(boxOf(geometry)).toBeNull()
    })
})

const COLOR = '#f1f3f5'
const IMAGES = 'https://tiles.example.test/{z}/{x}/{y}.png'
const STYLE = 'https://style.example.test/style.json'

describe('backgroundOf', () => {
    it('gives no attribution and no address for no background', () => {
        expect(backgroundOf('')).toEqual({ address: '' })
    })

    it.each([
        ['https://data.geopf.fr/wmts/{z}/{x}/{y}.png', '© IGN – Géoplateforme'],
        [IMAGES, 'tiles.example.test']
    ])('attributes the image tiles of %s', (address, attribution) => {
        expect(backgroundOf(address)).toEqual({ address, attribution })
    })

    it('gives no attribution to a style', () => {
        expect(backgroundOf(STYLE)).toEqual({ address: STYLE })
    })
})

describe('styleOf', () => {
    it('is a plain style for no background', () => {
        expect(styleOf({ address: '' }, COLOR)).toEqual({
            version: 8,
            sources: {},
            layers: [{ id: 'amer-plain', type: 'background', paint: { 'background-color': COLOR } }]
        })
    })

    it('is a raster source of the image tiles over the plain layer', () => {
        expect(styleOf({ address: IMAGES }, COLOR)).toEqual({
            version: 8,
            sources: {
                background: { type: 'raster', tiles: [IMAGES], tileSize: 256, maxzoom: 19 }
            },
            layers: [
                { id: 'amer-plain', type: 'background', paint: { 'background-color': COLOR } },
                { id: 'background', type: 'raster', source: 'background' }
            ]
        })
    })

    it('is the address itself for a style', () => {
        expect(styleOf({ address: STYLE }, COLOR)).toBe(STYLE)
    })
})
