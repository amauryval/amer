import type { Map as MapLibreMap } from 'maplibre-gl'
import { describe, expect, it, vi } from 'vitest'
import { drawLayers, filterLayers, loadTiles, type MapContent } from '../geometryLayers'
import type { MapColors } from '../mapColors'
import { BY_ROW } from '../picking'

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
const rowFilter = (ids: string[]) => ['in', ['to-string', ['get', 'row']], ['literal', ids]]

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
    it('numbers the merged points alone, and gives no outline to merged areas', () => {
        const { map, fake } = setupMap()
        drawLayers(map, setupContent(), COLORS)
        const outlined = [
            'any',
            ['==', ['geometry-type'], 'LineString'],
            ['all', ['==', ['geometry-type'], 'Polygon'], ['!', MERGED_FILTER]]
        ]
        const filterOf = (id: string) => layerNamed(fake.layers, id)?.filter
        expect(filterOf('amer-records-count')).toEqual(['all', POINT_FILTER, MERGED_FILTER])
        expect(filterOf('amer-records-line')).toEqual(outlined)
        expect(filterOf('amer-records-casing')).toEqual(outlined)
        expect(filterOf('amer-records-fill')).toEqual(['==', ['geometry-type'], 'Polygon'])
    })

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

    it.each([
        ['by id', { selected: ['a'] }, chosenFilter(['a'])],
        ['by row', { selected: ['3'], naming: BY_ROW }, rowFilter(['3'])]
    ])('finds the selected points %s', (_, overrides, expected) => {
        const { map, fake } = setupMap()

        drawLayers(map, setupContent(overrides), COLORS)

        expect(layerNamed(fake.layers, 'amer-records-selected-point')?.filter).toEqual([
            'all',
            POINT_FILTER,
            expected
        ])
    })

    it('finds the selected lines by row, as a string', () => {
        const { map, fake } = setupMap()

        drawLayers(map, setupContent({ selected: ['3'], naming: BY_ROW }), COLORS)

        expect(layerNamed(fake.layers, 'amer-records-selected-line')?.filter).toEqual([
            'all',
            EDGE_FILTER,
            rowFilter(['3'])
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
