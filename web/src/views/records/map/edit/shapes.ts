// A geometry as GeoJSON writes it, read, and seen as members made of parts and rings.
import { isObject, parseExactJson } from '@/api/json'
import { GEOJSON_TYPES, type Shape } from '@/api/schema'

// x and y in the coordinates of the field, then an altitude kept as it is.
export type Position = number[]

export type Single =
    | { type: 'Point'; coordinates: Position }
    | { type: 'MultiPoint' | 'LineString'; coordinates: Position[] }
    | { type: 'MultiLineString' | 'Polygon'; coordinates: Position[][] }
    | { type: 'MultiPolygon'; coordinates: Position[][][] }

export interface Collection {
    type: 'GeometryCollection'
    geometries: Single[]
}

export type Geometry = Single | Collection

export type Read =
    | { kind: 'empty' }
    | { kind: 'invalid' }
    | { kind: 'geometry'; geometry: Geometry }

export type Kind = 'point' | 'line' | 'polygon'

// A part is a point, a line, or a polygon: its outer ring, then its holes. No ring repeats its
// first position.
export interface Form {
    kind: Kind
    multi: boolean
    parts: Position[][][]
}

// `member` is the rank in a collection, 0 outside one.
export interface VertexRef {
    member: number
    part: number
    ring: number
    index: number
}

export const MIN_VERTICES: Record<Kind, number> = { point: 1, line: 2, polygon: 3 }

export const samePosition = (a: Position | undefined, b: Position | undefined) =>
    !!a && !!b && a[0] === b[0] && a[1] === b[1]

const isPosition = (value: unknown): value is Position =>
    Array.isArray(value) &&
    (value.length === 2 || value.length === 3) &&
    value.every((number) => Number.isFinite(number))

const listOf = <T>(value: unknown, is: (item: unknown) => item is T): value is T[] =>
    Array.isArray(value) && value.length > 0 && value.every(is)

const isPoints = (value: unknown): value is Position[] => listOf(value, isPosition)
const isLine = (value: unknown): value is Position[] => isPoints(value) && value.length > 1
const isRing = (value: unknown): value is Position[] =>
    isPoints(value) && value.length > 3 && samePosition(value[0], value.at(-1))
const isLines = (value: unknown): value is Position[][] => listOf(value, isLine)
const isRings = (value: unknown): value is Position[][] => listOf(value, isRing)
const isPolygons = (value: unknown): value is Position[][][] => listOf(value, isRings)

const singleOf = ({ type, coordinates }: Record<string, unknown>): Single | null => {
    switch (type) {
        case 'Point':
            return isPosition(coordinates) ? { type, coordinates } : null
        case 'MultiPoint':
            return isPoints(coordinates) ? { type, coordinates } : null
        case 'LineString':
            return isLine(coordinates) ? { type, coordinates } : null
        case 'MultiLineString':
            return isLines(coordinates) ? { type, coordinates } : null
        case 'Polygon':
            return isRings(coordinates) ? { type, coordinates } : null
        case 'MultiPolygon':
            return isPolygons(coordinates) ? { type, coordinates } : null
        default:
            return null
    }
}

export const geometryFrom = (value: unknown): Geometry | null => {
    if (!isObject(value)) return null
    if (value.type !== 'GeometryCollection') return singleOf(value)
    if (!Array.isArray(value.geometries)) return null
    const geometries: Single[] = []
    for (const member of value.geometries) {
        const read = isObject(member) ? singleOf(member) : null
        if (!read) return null
        geometries.push(read)
    }
    return { type: 'GeometryCollection', geometries }
}

const readJson = (text: string): unknown => {
    try {
        return parseExactJson(text)
    } catch {
        return null
    }
}

// What the text of a field of one shape holds.
export const readGeometry = (text: string, shape: Shape): Read => {
    if (text.trim() === '') return { kind: 'empty' }
    const geometry = geometryFrom(readJson(text))
    if (!geometry || !GEOJSON_TYPES[shape].includes(geometry.type)) return { kind: 'invalid' }
    return { kind: 'geometry', geometry }
}

// The geometries of a collection, or the geometry alone.
export const membersOf = (geometry: Geometry): Single[] =>
    geometry.type === 'GeometryCollection' ? geometry.geometries : [geometry]

const open = (ring: Position[]) => ring.slice(0, -1)

const close = (ring: Position[]) => {
    const [first] = ring
    return first ? [...ring, first] : ring
}

export const formOf = (geometry: Single): Form => {
    const { type, coordinates } = geometry
    switch (type) {
        case 'Point':
            return { kind: 'point', multi: false, parts: [[[coordinates]]] }
        case 'MultiPoint':
            return { kind: 'point', multi: true, parts: coordinates.map((one) => [[one]]) }
        case 'LineString':
            return { kind: 'line', multi: false, parts: [[coordinates]] }
        case 'MultiLineString':
            return { kind: 'line', multi: true, parts: coordinates.map((line) => [line]) }
        case 'Polygon':
            return { kind: 'polygon', multi: false, parts: [coordinates.map(open)] }
        case 'MultiPolygon':
            return {
                kind: 'polygon',
                multi: true,
                parts: coordinates.map((rings) => rings.map(open))
            }
    }
}

// A form holds at least one part.
export const singleFrom = ({ kind, multi, parts }: Form): Single => {
    const lines = parts.map((rings) => rings[0] ?? [])
    const points = lines.map((line) => line[0] ?? [])
    if (kind === 'point') {
        return multi
            ? { type: 'MultiPoint', coordinates: points }
            : { type: 'Point', coordinates: points[0] ?? [] }
    }
    if (kind === 'line') {
        return multi
            ? { type: 'MultiLineString', coordinates: lines }
            : { type: 'LineString', coordinates: lines[0] ?? [] }
    }
    const polygons = parts.map((rings) => rings.map(close))
    return multi
        ? { type: 'MultiPolygon', coordinates: polygons }
        : { type: 'Polygon', coordinates: polygons[0] ?? [] }
}

export interface Ring {
    member: number
    part: number
    ring: number
    kind: Kind
    positions: Position[]
}

export const ringsOf = (geometry: Geometry): Ring[] =>
    membersOf(geometry).flatMap((one, member) => {
        const { kind, parts } = formOf(one)
        return parts.flatMap((rings, part) =>
            rings.map((positions, ring) => ({ member, part, ring, kind, positions }))
        )
    })

export const vertexAt = (geometry: Geometry, { member, part, ring, index }: VertexRef) => {
    const found = ringsOf(geometry).find(
        (one) => one.member === member && one.part === part && one.ring === ring
    )
    return found?.positions[(index + found.positions.length) % found.positions.length]
}

export interface Edge {
    // Where a vertex added on it would stand.
    ref: VertexRef
    ends: [Position, Position]
}

export const edgesOf = (geometry: Geometry): Edge[] =>
    ringsOf(geometry).flatMap(({ member, part, ring, kind, positions }) => {
        if (kind === 'point') return []
        const count = kind === 'polygon' ? positions.length : positions.length - 1
        return positions.slice(0, count).map((start, i) => ({
            ref: { member, part, ring, index: i + 1 },
            ends: [start, positions[(i + 1) % positions.length] ?? start]
        }))
    })

// Every vertex but `except`.
export const verticesOf = (geometry: Geometry, except: VertexRef | null = null): Position[] =>
    ringsOf(geometry).flatMap(({ member, part, ring, positions }) =>
        positions.filter(
            (_, index) =>
                !except ||
                except.member !== member ||
                except.part !== part ||
                except.ring !== ring ||
                except.index !== index
        )
    )
