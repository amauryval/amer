import type { Map as MapLibreMap } from 'maplibre-gl'
import { describe, expect, it, vi } from 'vitest'
import { backgroundOf, styleOf } from '../background'
import { drawLayers, filterLayers, loadTiles, type MapContent } from '../geometryLayers'
import type { MapColors } from '../mapColors'
import { hitsOf, pickOf, type Hit, type Position } from '../picking'
import { boxOf } from '../sameBox'

const POINT = { type: 'Point', coordinates: [2, 46] }
const CLICKED: Position = [5, 44]

const feature = (
    properties: Record<string, unknown>,
    geometry: { type: string; coordinates?: unknown } = POINT
) => ({ properties, geometry })

const hit = (id: string, count = 1, at: Position = [2, 46]): Hit => ({ id, count, at })

describe('hitsOf', () => {
    it.each([
        ['no id', {}],
        ['an id that is no string', { id: 1 }]
    ])('ignores an object with %s', (_, properties) => {
        expect(hitsOf([feature(properties)], CLICKED)).toEqual([])
    })

    it('counts an object alone as 1, at its own point', () => {
        expect(hitsOf([feature({ id: 'a' })], CLICKED)).toEqual([
            { id: 'a', count: 1, at: [2, 46] }
        ])
    })

    it('gives the count of a merged object', () => {
        expect(hitsOf([feature({ id: 'a', count: 3 })], CLICKED)).toEqual([
            { id: 'a', count: 3, at: [2, 46] }
        ])
    })

    it.each([
        [
            'a LineString',
            {
                type: 'LineString',
                coordinates: [
                    [0, 0],
                    [1, 1]
                ]
            }
        ],
        [
            'a Polygon',
            {
                type: 'Polygon',
                coordinates: [
                    [
                        [0, 0],
                        [1, 0],
                        [1, 1],
                        [0, 0]
                    ]
                ]
            }
        ]
    ])('places a hit on %s at the click', (_, geometry) => {
        expect(hitsOf([feature({ id: 'a' }, geometry)], CLICKED)).toEqual([
            { id: 'a', count: 1, at: CLICKED }
        ])
    })
})

describe('pickOf', () => {
    it('picks nothing without a hit', () => {
        expect(pickOf([], 10, 22)).toBeNull()
    })

    it('picks the distinct records hit', () => {
        expect(pickOf([hit('a'), hit('b')], 10, 22)).toEqual({ kind: 'records', ids: ['a', 'b'] })
    })

    it('counts a record hit twice once', () => {
        expect(pickOf([hit('a'), hit('a')], 10, 22)).toEqual({ kind: 'records', ids: ['a'] })
    })

    it('zooms in on a merged object by 3, at its position', () => {
        expect(pickOf([hit('a', 4, [2, 46])], 10, 22)).toEqual({
            kind: 'zoom',
            at: [2, 46],
            zoom: 13
        })
    })

    it('caps the zoom at the maximum', () => {
        expect(pickOf([hit('a', 4)], 20, 22)).toEqual({ kind: 'zoom', at: [2, 46], zoom: 22 })
    })

    it('zooms in on the merged object of the greatest count', () => {
        expect(pickOf([hit('a', 3, [1, 1]), hit('b', 9, [5, 5])], 10, 22)).toEqual({
            kind: 'zoom',
            at: [5, 5],
            zoom: 13
        })
    })

    it('zooms in just under the maximum minus 0.5', () => {
        expect(pickOf([hit('a', 4)], 21.4, 22)).toEqual({ kind: 'zoom', at: [2, 46], zoom: 22 })
    })

    it.each([21.5, 22])('stacks a merged object at the zoom %s', (zoom) => {
        expect(pickOf([hit('a', 4)], zoom, 22)).toEqual({ kind: 'stacked', id: 'a', count: 4 })
    })
})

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

const COLORS: MapColors = {
    stroke: 'stroke',
    casing: 'casing',
    plain: 'plain',
    selected: 'selected',
    selectedCasing: 'selectedCasing'
}

const POINT_FILTER = ['==', ['geometry-type'], 'Point']
const EDGE_FILTER = [
    'any',
    ['==', ['geometry-type'], 'LineString'],
    ['==', ['geometry-type'], 'Polygon']
]
const MERGED_FILTER = ['has', 'count']
const chosenFilter = (ids: string[]) => ['in', ['get', 'id'], ['literal', ids]]

interface FakeLayer {
    id: string
    type?: string
    source?: string
    filter?: unknown
    layout?: Record<string, unknown>
}

const setupMap = (sources: Record<string, unknown> = {}) => {
    const layers: FakeLayer[] = []
    const fake = {
        layers,
        getStyle: () => ({ layers }),
        getLayer: vi.fn((id: string) => layers.find((layer) => layer.id === id)),
        getSource: vi.fn((id: string) => sources[id]),
        addSource: vi.fn(),
        addLayer: vi.fn((layer: FakeLayer) => {
            layers.push(layer)
        }),
        removeLayer: vi.fn((id: string) => {
            layers.splice(
                layers.findIndex((layer) => layer.id === id),
                1
            )
        }),
        setPaintProperty: vi.fn(),
        setFilter: vi.fn()
    }
    return { map: fake as unknown as MapLibreMap, fake }
}

const setupContent = (overrides: Partial<MapContent> = {}): MapContent => ({
    field: 'g',
    records: 'tiles/records',
    changed: null,
    changedIds: [],
    hidden: [],
    selected: [],
    ...overrides
})

const layerIds = (layers: FakeLayer[]) => layers.map((layer) => layer.id)
const layerNamed = (layers: FakeLayer[], id: string) => layers.find((layer) => layer.id === id)

describe('drawLayers', () => {
    it('keeps the records changed out of the base layers, except the merged objects', () => {
        const { map, fake } = setupMap()

        drawLayers(map, setupContent({ changedIds: ['a'] }), COLORS)

        expect(layerNamed(fake.layers, 'amer-records-point')?.filter).toEqual([
            'all',
            ['all', POINT_FILTER, ['!', MERGED_FILTER]],
            ['any', MERGED_FILTER, ['!', chosenFilter(['a'])]]
        ])
    })

    it('filters no base layer when no record changed', () => {
        const { map, fake } = setupMap()

        drawLayers(map, setupContent(), COLORS)

        expect(layerNamed(fake.layers, 'amer-records-point')?.filter).toEqual([
            'all',
            POINT_FILTER,
            ['!', MERGED_FILTER]
        ])
    })

    it('gives the selected records their own layers', () => {
        const { map, fake } = setupMap()

        drawLayers(map, setupContent({ selected: ['a', 'b'] }), COLORS)

        expect(layerNamed(fake.layers, 'amer-records-selected-point')?.filter).toEqual([
            'all',
            POINT_FILTER,
            chosenFilter(['a', 'b'])
        ])
        expect(layerNamed(fake.layers, 'amer-records-selected-line')?.filter).toEqual([
            'all',
            EDGE_FILTER,
            chosenFilter(['a', 'b'])
        ])
    })

    it('draws no changed layer without the tiles of the changed records', () => {
        const { map, fake } = setupMap()

        drawLayers(map, setupContent(), COLORS)

        expect(layerIds(fake.layers).filter((id) => id.startsWith('amer-changed'))).toEqual([])
    })

    it('draws the changed records from their own source, when their tiles are given', () => {
        const { map, fake } = setupMap()

        drawLayers(map, setupContent({ changed: 'tiles/changed' }), COLORS)

        expect(layerIds(fake.layers).filter((id) => id.startsWith('amer-changed'))).toEqual([
            'amer-changed-fill',
            'amer-changed-casing',
            'amer-changed-line',
            'amer-changed-point',
            'amer-changed-merged',
            'amer-changed-selected-casing',
            'amer-changed-selected-line',
            'amer-changed-selected-point'
        ])
        expect(layerNamed(fake.layers, 'amer-changed-point')?.source).toBe('amer-changed')
    })

    it('redraws the layers without doubling them', () => {
        const { map, fake } = setupMap()
        drawLayers(map, setupContent(), COLORS)
        const first = layerIds(fake.layers)

        drawLayers(map, setupContent(), COLORS)

        expect(fake.removeLayer).toHaveBeenCalledWith('amer-records-fill')
        expect(layerIds(fake.layers)).toEqual(first)
    })

    it('draws the counts of the merged objects without overlap', () => {
        const { map, fake } = setupMap()

        drawLayers(map, setupContent(), COLORS)

        expect(layerNamed(fake.layers, 'amer-records-count')?.layout?.['text-allow-overlap']).toBe(
            false
        )
    })
})

describe('the hidden records', () => {
    const HIDDEN_RECORDS = ['all', ['all', POINT_FILTER, ['!', MERGED_FILTER]]]

    it('leaves the hidden records out of the base and changed layers, merged objects kept', () => {
        const { map, fake } = setupMap()

        drawLayers(
            map,
            setupContent({ changed: 'tiles/changed', changedIds: ['a'], hidden: ['h'] }),
            COLORS
        )

        expect(layerNamed(fake.layers, 'amer-records-point')?.filter).toEqual([
            ...HIDDEN_RECORDS,
            ['any', MERGED_FILTER, ['!', chosenFilter(['a', 'h'])]]
        ])
        expect(layerNamed(fake.layers, 'amer-changed-point')?.filter).toEqual([
            ...HIDDEN_RECORDS,
            ['any', MERGED_FILTER, ['!', chosenFilter(['h'])]]
        ])
    })

    it('sets the filters of the layers drawn, without removing one nor asking the tiles', () => {
        const setTiles = vi.fn()
        const { map, fake } = setupMap({ 'amer-records': { setTiles } })
        drawLayers(map, setupContent({ changed: 'tiles/changed' }), COLORS)
        fake.removeLayer.mockClear()
        fake.addLayer.mockClear()

        filterLayers(map, setupContent({ changed: 'tiles/changed', hidden: ['h'] }), COLORS)

        expect(fake.setFilter).toHaveBeenCalledWith('amer-records-point', [
            ...HIDDEN_RECORDS,
            ['any', MERGED_FILTER, ['!', chosenFilter(['h'])]]
        ])
        expect(fake.setFilter).toHaveBeenCalledWith('amer-changed-point', [
            ...HIDDEN_RECORDS,
            ['any', MERGED_FILTER, ['!', chosenFilter(['h'])]]
        ])
        expect(fake.removeLayer).not.toHaveBeenCalled()
        expect(fake.addLayer).not.toHaveBeenCalled()
        expect(setTiles).not.toHaveBeenCalled()
    })

    it('filters no layer that is not drawn', () => {
        const { map, fake } = setupMap()

        filterLayers(map, setupContent({ hidden: ['h'] }), COLORS)

        expect(fake.setFilter).not.toHaveBeenCalled()
    })
})

describe('loadTiles', () => {
    it('adds the source of the records with their tiles', () => {
        const { map, fake } = setupMap()

        loadTiles(map, setupContent())

        expect(fake.addSource).toHaveBeenCalledTimes(1)
        expect(fake.addSource).toHaveBeenCalledWith('amer-records', {
            type: 'vector',
            tiles: ['tiles/records'],
            maxzoom: 22
        })
    })

    it('adds the source of the changed records when their tiles are given', () => {
        const { map, fake } = setupMap()

        loadTiles(map, setupContent({ changed: 'tiles/changed' }))

        expect(fake.addSource).toHaveBeenCalledWith('amer-changed', {
            type: 'vector',
            tiles: ['tiles/changed'],
            maxzoom: 22
        })
    })

    it('gives new tiles to an existing source rather than adding a second one', () => {
        const setTiles = vi.fn()
        const { map, fake } = setupMap({ 'amer-records': { setTiles } })

        loadTiles(map, setupContent({ records: 'tiles/new' }))

        expect(setTiles).toHaveBeenCalledWith(['tiles/new'])
        expect(fake.addSource).not.toHaveBeenCalled()
    })
})
