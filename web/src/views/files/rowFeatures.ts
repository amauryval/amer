// The geometries of the rows of a page, in the degrees of the map; each bears the rank of its row.
import type { RecordData } from '@/api/records'
import { degrees } from '@/views/records/map/edit/editLayers'
import { geometryFrom, membersOf, type Single } from '@/views/records/map/edit/shapes'
import type { Projection } from '@/views/records/map/projecting'
import { valueOf } from './dataColumns'

export interface RowFeature {
    type: 'Feature'
    geometry: Single
    properties: { id: string }
}

export type Bounds = [number, number, number, number]

export const rowFeatures = (
    items: RecordData[],
    name: string,
    projection: Projection
): RowFeature[] =>
    items.flatMap((record, rank) => {
        const geometry = geometryFrom(valueOf(record, name))
        if (!geometry) return []
        return membersOf(geometry).flatMap((member): RowFeature[] => {
            const converted = degrees(member, projection)
            const properties = { id: String(rank) }
            return converted ? [{ type: 'Feature', geometry: converted, properties }] : []
        })
    })

const positionsOf = (coordinates: unknown): [number, number][] => {
    if (!Array.isArray(coordinates)) return []
    const [x, y]: unknown[] = coordinates
    if (typeof x === 'number' && typeof y === 'number') return [[x, y]]
    return coordinates.flatMap(positionsOf)
}

// West, south, east, north; null without a position.
export const boundsOf = (features: RowFeature[]): Bounds | null =>
    features
        .flatMap(({ geometry }) => positionsOf(geometry.coordinates))
        .reduce<Bounds | null>(
            (bounds, [x, y]) =>
                bounds
                    ? [
                          Math.min(bounds[0], x),
                          Math.min(bounds[1], y),
                          Math.max(bounds[2], x),
                          Math.max(bounds[3], y)
                      ]
                    : [x, y, x, y],
            null
        )
