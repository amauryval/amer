// The layers of the geometries, over the tiles of what is shown and over those of the records just
// changed, which are read alone so that they are never late.
import type {
    CircleLayerSpecification,
    ExpressionSpecification,
    FillLayerSpecification,
    FilterSpecification,
    LineLayerSpecification,
    Map as MapLibreMap,
    SymbolLayerSpecification,
    VectorTileSource
} from 'maplibre-gl'
import type { MapColors } from './mapColors'
import { BY_ID, type Naming } from './picking'

export const RECORDS = 'amer-records'
export const CHANGED = 'amer-changed'
export const MAX_ZOOM = 22

export interface MapContent {
    field: string
    records: string
    // The tiles of the records changed a moment ago, and their ids.
    changed: string | null
    changedIds: string[]
    // Drawn by something else: left out of every tile.
    hidden: string[]
    selected: string[]
    // By id unless said otherwise.
    naming?: Naming
}

type Layer =
    | FillLayerSpecification
    | LineLayerSpecification
    | CircleLayerSpecification
    | SymbolLayerSpecification

const ofType = (type: string): ExpressionSpecification => ['==', ['geometry-type'], type]
const AREA = ofType('Polygon')
const LINE = ofType('LineString')
const POINT = ofType('Point')
const MERGED: ExpressionSpecification = ['has', 'count']
const ALONE: ExpressionSpecification = ['!', MERGED]
const MERGED_POINT: ExpressionSpecification = ['all', POINT, MERGED]
const EDGE: ExpressionSpecification = ['any', LINE, AREA]
// Merged areas have no outline: side by side, they read as one.
const OUTLINED: ExpressionSpecification = ['any', LINE, ['all', AREA, ALONE]]

// Thin from afar, so that areas show by their fill rather than as a mass of outlines.
const widening = (near: number, farArea: number, farLine: number): ExpressionSpecification => [
    'interpolate',
    ['linear'],
    ['zoom'],
    7,
    ['case', AREA, farArea, farLine],
    12,
    near
]

const oneOf = (ids: string[], { property, type } = BY_ID): ExpressionSpecification => {
    const name: ExpressionSpecification = ['get', property]
    return ['in', type === 'number' ? ['to-string', name] : name, ['literal', ids]]
}

// A merged object stands for several records: it stays, though one of them changed.
const filtered = (
    base: ExpressionSpecification,
    source: string,
    { changedIds, hidden }: Pick<MapContent, 'changedIds' | 'hidden'>
): FilterSpecification => {
    const left = source === RECORDS ? [...changedIds, ...hidden] : hidden
    return left.length > 0 ? ['all', base, ['any', MERGED, ['!', oneOf(left)]]] : base
}

// What of the content says how the layers look.
type Drawn = Pick<MapContent, 'field' | 'changedIds' | 'hidden' | 'selected' | 'naming'>

const layersOf = (source: string, content: Drawn, colors: MapColors): Layer[] => {
    const common = { source, 'source-layer': content.field }
    const layer = (name: string) => ({ ...common, id: `${source}-${name}` })
    const only = (base: ExpressionSpecification) => filtered(base, source, content)
    const chosen = (base: ExpressionSpecification): FilterSpecification => [
        'all',
        base,
        oneOf(content.selected, content.naming)
    ]
    const line = (
        name: string,
        color: string,
        width: number | ExpressionSpecification,
        filter: FilterSpecification
    ) =>
        ({
            ...layer(name),
            type: 'line',
            filter,
            layout: { 'line-join': 'round', 'line-cap': 'round' },
            paint: { 'line-color': color, 'line-width': width }
        }) satisfies LineLayerSpecification
    const circle = (
        name: string,
        color: string,
        casing: string,
        radius: number,
        filter: FilterSpecification
    ) =>
        ({
            ...layer(name),
            type: 'circle',
            filter,
            paint: {
                'circle-color': color,
                'circle-radius': radius,
                'circle-stroke-color': casing,
                'circle-stroke-width': 2
            }
        }) satisfies CircleLayerSpecification
    return [
        {
            ...layer('fill'),
            type: 'fill',
            filter: only(AREA),
            paint: { 'fill-color': colors.stroke, 'fill-opacity': 0.25 }
        },
        line('casing', colors.casing, widening(5, 0, 2), only(OUTLINED)),
        line('line', colors.stroke, widening(2.5, 0.5, 1), only(OUTLINED)),
        circle('point', colors.stroke, colors.casing, 5, only(['all', POINT, ALONE])),
        circle('merged', colors.stroke, colors.casing, 6, only(MERGED_POINT)),
        line('selected-casing', colors.selectedCasing, 7, chosen(EDGE)),
        line('selected-line', colors.selected, 4, chosen(EDGE)),
        circle('selected-point', colors.selected, colors.selectedCasing, 7, chosen(POINT))
    ]
}

// A font the glyphs of the background hold; without glyphs, the browser draws the digits.
const fontOf = (map: MapLibreMap): string[] | undefined => {
    for (const layer of map.getStyle().layers) {
        if (layer.type !== 'symbol') continue
        const font: unknown = layer.layout?.['text-font']
        if (Array.isArray(font) && font.every((name) => typeof name === 'string')) return font
    }
}

const countLayer = (map: MapLibreMap, content: MapContent, colors: MapColors): Layer => {
    const font = fontOf(map)
    return {
        id: `${RECORDS}-count`,
        source: RECORDS,
        'source-layer': content.field,
        type: 'symbol',
        filter: MERGED_POINT,
        layout: {
            'text-field': ['to-string', ['get', 'count']],
            'text-size': 11,
            // Beside the circle, on whichever side is free; where counts collide, the biggest stay.
            'text-variable-anchor': ['bottom-left', 'top-left', 'bottom-right', 'top-right'],
            'text-radial-offset': 0.6,
            'text-allow-overlap': false,
            'symbol-sort-key': ['-', 0, ['get', 'count']],
            ...(font && { 'text-font': font })
        },
        paint: {
            'text-color': colors.stroke,
            'text-halo-color': colors.casing,
            'text-halo-width': 2
        }
    }
}

export const geometryLayerIds = (map: MapLibreMap): string[] =>
    map
        .getStyle()
        .layers.map((layer) => layer.id)
        .filter((id) => id.startsWith(RECORDS) || id.startsWith(CHANGED))

const isVectorSource = (source: unknown): source is VectorTileSource =>
    typeof source === 'object' && source !== null && 'setTiles' in source

const setSource = (map: MapLibreMap, id: string, tiles: string | null) => {
    const source = map.getSource(id)
    if (tiles === null) return
    if (!source) map.addSource(id, { type: 'vector', tiles: [tiles], maxzoom: MAX_ZOOM })
    else if (isVectorSource(source)) source.setTiles([tiles])
}

const removeLayers = (map: MapLibreMap) =>
    geometryLayerIds(map).forEach((id) => map.removeLayer(id))

// Draws again the layers: their filters and colours, over sources left as they are.
export const drawLayers = (map: MapLibreMap, content: MapContent, colors: MapColors) => {
    removeLayers(map)
    const layers = [
        ...layersOf(RECORDS, content, colors),
        countLayer(map, content, colors),
        ...(content.changed === null ? [] : layersOf(CHANGED, content, colors))
    ]
    layers.forEach((layer) => map.addLayer(layer))
    if (map.getLayer('amer-plain')) {
        map.setPaintProperty('amer-plain', 'background-color', colors.plain)
    }
}

// Shows other records, without drawing the layers again nor asking the tiles.
export const filterLayers = (map: MapLibreMap, content: MapContent, colors: MapColors) => {
    for (const source of [RECORDS, CHANGED]) {
        for (const layer of layersOf(source, content, colors)) {
            if (map.getLayer(layer.id)) map.setFilter(layer.id, layer.filter)
        }
    }
}

// Also asks the tiles again when their address is the same.
export const loadTiles = (map: MapLibreMap, content: MapContent) => {
    setSource(map, RECORDS, content.records)
    setSource(map, CHANGED, content.changed)
}
