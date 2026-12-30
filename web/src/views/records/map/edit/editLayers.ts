// What the editor draws, over the tiles: its geometry, the records around it changes, the shape
// being drawn and the handles, converted to degrees here alone.
import type {
    ExpressionSpecification,
    GeoJSONSource,
    LayerSpecification,
    Map as MapLibreMap
} from 'maplibre-gl'
import type { MapColors } from '../mapColors'
import type { Projection } from '../projecting'
import { middleHandles, vertexHandles } from './drag'
import { formOf, singleFrom, membersOf, type Position, type Single } from './shapes'
import type { GeometryEditor } from './useGeometryEditor'

// The sources of Amer are told apart from those of the background by this prefix.
export const EDIT_SOURCE = 'amer-edit'

type View = GeometryEditor['view']['value']

type Role = 'shape' | 'neighbour' | 'sketch' | 'vertex' | 'middle' | 'shared' | 'selected' | 'snap'

interface Feature {
    type: 'Feature'
    geometry: Single
    properties: { role: Role }
}

export const degrees = (single: Single, projection: Projection): Single | null => {
    let lost = false
    const convert = (position: Position): Position => {
        const [lng, lat] = projection.toMap(position)
        lost ||= !Number.isFinite(lng) || !(Math.abs(lat) <= 90)
        return [lng, lat]
    }
    const form = formOf(single)
    const parts = form.parts.map((rings) => rings.map((ring) => ring.map(convert)))
    return lost ? null : singleFrom({ ...form, parts })
}

const sketched = ({ tool, points, pointer }: View): Single | null => {
    const all = pointer ? [...points, pointer] : points
    const ring = tool === 'Polygon' || tool === 'Hole'
    if (ring && all.length > 2) return singleFrom({ kind: 'polygon', multi: false, parts: [[all]] })
    return all.length > 1 ? singleFrom({ kind: 'line', multi: false, parts: [[all]] }) : null
}

const point = (coordinates: Position): Single => ({ type: 'Point', coordinates })

const shown = (view: View): [Single, Role][] => {
    const { geometry, changed, tool, points, shared, selected, snapped } = view
    const list: [Single, Role][] = changed.flatMap((one) =>
        membersOf(one.geometry).map((single): [Single, Role] => [single, 'neighbour'])
    )
    if (geometry) list.push(...membersOf(geometry).map((one): [Single, Role] => [one, 'shape']))
    if (tool) {
        const preview = sketched(view)
        if (preview) list.push([preview, 'sketch'])
        list.push(...points.map((at): [Single, Role] => [point(at), 'vertex']))
    } else if (geometry) {
        list.push(...middleHandles(geometry).map(({ at }): [Single, Role] => [point(at), 'middle']))
        list.push(...vertexHandles(geometry).map(({ at }): [Single, Role] => [point(at), 'vertex']))
    }
    if (!tool) list.push(...shared.map((at): [Single, Role] => [point(at), 'shared']))
    if (selected) list.push([point(selected), 'selected'])
    if (snapped) list.push([point(snapped.position), 'snap'])
    return list
}

export const paintEditor = (map: MapLibreMap, view: View, projection: Projection) => {
    const features = shown(view).flatMap(([single, role]): Feature[] => {
        const geometry = degrees(single, projection)
        return geometry ? [{ type: 'Feature', geometry, properties: { role } }] : []
    })
    map.getSource<GeoJSONSource>(EDIT_SOURCE)?.setData({ type: 'FeatureCollection', features })
}

const role = (...names: Role[]): ExpressionSpecification => [
    'in',
    ['get', 'role'],
    ['literal', names]
]

const typed = (type: string, ...names: Role[]): ExpressionSpecification => [
    'all',
    role(...names),
    ['==', ['geometry-type'], type]
]

const layers = (colors: MapColors): LayerSpecification[] => {
    const common = { source: EDIT_SOURCE }
    const area = typed('Polygon', 'shape', 'neighbour', 'sketch')
    const line = (name: string, color: string, width: number, names: Role[], dashed = false) =>
        ({
            ...common,
            id: `${EDIT_SOURCE}-${name}`,
            type: 'line',
            filter: role(...names),
            paint: {
                'line-color': color,
                'line-width': width,
                ...(dashed && { 'line-dasharray': [2, 1.5] })
            }
        }) satisfies LayerSpecification
    const circle = (name: string, filter: ExpressionSpecification, radius: number, fill: string) =>
        ({
            ...common,
            id: `${EDIT_SOURCE}-${name}`,
            type: 'circle',
            filter,
            paint: {
                'circle-color': fill,
                'circle-radius': radius,
                'circle-stroke-color': colors.selectedCasing,
                'circle-stroke-width': 2
            }
        }) satisfies LayerSpecification
    return [
        {
            ...common,
            id: `${EDIT_SOURCE}-fill`,
            type: 'fill',
            filter: area,
            paint: { 'fill-color': colors.selected, 'fill-opacity': 0.2 }
        },
        line('casing', colors.selectedCasing, 6, ['shape']),
        line('line', colors.selected, 3, ['shape']),
        line('neighbour', colors.stroke, 3, ['neighbour'], true),
        line('sketch', colors.selectedCasing, 2, ['sketch'], true),
        circle('point', typed('Point', 'shape'), 7, colors.selected),
        circle('near', typed('Point', 'neighbour'), 6, colors.stroke),
        circle('middle', role('middle'), 3.5, colors.casing),
        circle('vertex', role('vertex'), 5.5, colors.casing),
        circle('shared', role('shared'), 7, colors.stroke),
        circle('selected', role('selected'), 9, colors.selected),
        {
            ...common,
            id: `${EDIT_SOURCE}-snap`,
            type: 'circle',
            filter: role('snap'),
            paint: {
                'circle-opacity': 0,
                'circle-radius': 11,
                'circle-stroke-color': colors.selectedCasing,
                'circle-stroke-width': 2
            }
        }
    ]
}

// Also draws them again, over every other layer, in the colours of the theme.
export const addEditLayers = (map: MapLibreMap, colors: MapColors) => {
    const wanted = layers(colors)
    for (const { id } of wanted) if (map.getLayer(id)) map.removeLayer(id)
    if (!map.getSource(EDIT_SOURCE)) {
        map.addSource(EDIT_SOURCE, {
            type: 'geojson',
            data: { type: 'FeatureCollection', features: [] }
        })
    }
    wanted.forEach((layer) => map.addLayer(layer))
}
