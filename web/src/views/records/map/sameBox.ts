// The rectangle of a geometry, in its own projection, which finds the records at the same place.
import { isObject } from '@/api/json'

// Relative to the coordinate, degrees and metres alike.
const HAIR = 1e-9

const positionsOf = (value: unknown): [number, number][] => {
    if (!Array.isArray(value)) return []
    const [x, y]: unknown[] = value
    if (typeof x === 'number' && typeof y === 'number') return [[x, y]]
    return value.flatMap(positionsOf)
}

const geometryPositions = (geometry: unknown): [number, number][] => {
    if (!isObject(geometry)) return []
    const { coordinates, geometries } = geometry
    if (Array.isArray(geometries)) return geometries.flatMap(geometryPositions)
    return positionsOf(coordinates)
}

const widened = (value: number, towards: 1 | -1) =>
    value + towards * HAIR * Math.max(Math.abs(value), 1)

// `xmin,ymin,xmax,ymax`, as the bbox filter reads it; null without a position.
export const boxOf = (geometry: unknown): string | null => {
    const positions = geometryPositions(geometry)
    if (positions.length === 0) return null
    let [west, south] = [Infinity, Infinity]
    let [east, north] = [-Infinity, -Infinity]
    for (const [x, y] of positions) {
        west = Math.min(west, x)
        south = Math.min(south, y)
        east = Math.max(east, x)
        north = Math.max(north, y)
    }
    return [widened(west, -1), widened(south, -1), widened(east, 1), widened(north, 1)].join()
}
