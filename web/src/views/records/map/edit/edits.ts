// The changes of a geometry. One that cannot be made gives back the geometry it was given.
import {
    formOf,
    membersOf,
    MIN_VERTICES,
    singleFrom,
    type Form,
    type Geometry,
    type Position,
    type VertexRef
} from './shapes'

export type Tool = 'Point' | 'LineString' | 'Polygon' | 'Hole'

const without = <T>(list: T[], index: number) => list.filter((_, i) => i !== index)

// The geometry with one of its members changed.
const updateMember = (geometry: Geometry, member: number, edit: (form: Form) => Form): Geometry => {
    if (geometry.type !== 'GeometryCollection') return singleFrom(edit(formOf(geometry)))
    const geometries = geometry.geometries.map((one, i) =>
        i === member ? singleFrom(edit(formOf(one))) : one
    )
    return { type: 'GeometryCollection', geometries }
}

const updateRing = (
    geometry: Geometry,
    { member, part, ring }: VertexRef,
    edit: (positions: Position[]) => Position[]
) =>
    updateMember(geometry, member, (form) => ({
        ...form,
        parts: form.parts.map((rings, p) =>
            rings.map((positions, r) => (p === part && r === ring ? edit(positions) : positions))
        )
    }))

// Its altitude stays with the vertex.
export const moveVertex = (geometry: Geometry, ref: VertexRef, [x = 0, y = 0]: Position) =>
    updateRing(geometry, ref, (positions) =>
        positions.map((current, i) => (i === ref.index ? [x, y, ...current.slice(2)] : current))
    )

export const insertVertex = (geometry: Geometry, ref: VertexRef, [x = 0, y = 0]: Position) =>
    updateRing(geometry, ref, (positions) => [
        ...positions.slice(0, ref.index),
        [x, y],
        ...positions.slice(ref.index)
    ])

const memberForm = (geometry: Geometry, member: number) => {
    const one = membersOf(geometry)[member]
    return one ? formOf(one) : null
}

// A hole, a part when others remain, or the member when others remain: what is left last is only
// removed by clearing the value.
export const removePart = (geometry: Geometry, { member, part, ring }: VertexRef): Geometry => {
    const form = memberForm(geometry, member)
    if (!form) return geometry
    if (ring > 0 || form.parts.length > 1) {
        return updateMember(geometry, member, ({ parts, ...others }) => ({
            ...others,
            parts:
                ring > 0
                    ? parts.map((rings, p) => (p === part ? without(rings, ring) : rings))
                    : without(parts, part)
        }))
    }
    if (geometry.type !== 'GeometryCollection' || geometry.geometries.length < 2) return geometry
    return { type: 'GeometryCollection', geometries: without(geometry.geometries, member) }
}

// The vertex alone, never the part it holds up.
export const dropVertex = (geometry: Geometry, ref: VertexRef): Geometry => {
    const form = memberForm(geometry, ref.member)
    const count = form?.parts[ref.part]?.[ref.ring]?.length ?? 0
    if (!form || count <= MIN_VERTICES[form.kind]) return geometry
    return updateRing(geometry, ref, (positions) => without(positions, ref.index))
}

export const removeVertex = (geometry: Geometry, ref: VertexRef): Geometry => {
    const dropped = dropVertex(geometry, ref)
    return dropped === geometry ? removePart(geometry, ref) : dropped
}

const isInside = ([x = 0, y = 0]: Position, ring: Position[]) => {
    let inside = false
    ring.forEach(([ax = 0, ay = 0], i) => {
        const [bx = 0, by = 0] = ring.at(i - 1) ?? []
        if (ay > y !== by > y && x < ((bx - ax) * (y - ay)) / (by - ay) + ax) inside = !inside
    })
    return inside
}

// The hole goes to the polygon under its first vertex, whichever member holds it.
const withHole = (geometry: Geometry, hole: Position[]): Geometry | null => {
    const [first = []] = hole
    for (const member of membersOf(geometry).keys()) {
        const form = memberForm(geometry, member)
        if (form?.kind !== 'polygon') continue
        const found = form.parts.findIndex(([outer = []]) => isInside(first, outer))
        if (found < 0) continue
        return updateMember(geometry, member, ({ parts, ...others }) => ({
            ...others,
            parts: parts.map((rings, i) => (i === found ? [...rings, hole] : rings))
        }))
    }
    return null
}

const KINDS = { Point: 'point', LineString: 'line', Polygon: 'polygon' } as const

// What a drawing adds: a first geometry, a member of a collection, another part, or a hole; null
// when it adds nothing.
export const addDrawn = (
    geometry: Geometry | null,
    tool: Tool,
    positions: Position[],
    collection: boolean
): Geometry | null => {
    if (tool === 'Hole') {
        if (!geometry || positions.length < MIN_VERTICES.polygon) return null
        return withHole(geometry, positions)
    }
    const kind = KINDS[tool]
    if (positions.length < MIN_VERTICES[kind]) return null
    const drawn = singleFrom({ kind, multi: false, parts: [[positions]] })
    if (collection) {
        const members = geometry ? membersOf(geometry) : []
        return { type: 'GeometryCollection', geometries: [...members, drawn] }
    }
    if (!geometry || geometry.type === 'GeometryCollection') return drawn
    const form = formOf(geometry)
    return singleFrom({ kind, multi: true, parts: [...form.parts, [positions]] })
}

// Twice the signed area, from the first vertex so that large coordinates lose nothing.
const area = (ring: Position[]) => {
    const [[x = 0, y = 0] = []] = ring
    return ring.reduce((sum, [ax = 0, ay = 0], i) => {
        const [bx = 0, by = 0] = ring[(i + 1) % ring.length] ?? []
        return sum + (ax - x) * (by - y) - (bx - x) * (ay - y)
    }, 0)
}

const turned = (ring: Position[], counterclockwise: boolean) => {
    const signed = area(ring)
    if (signed === 0 || signed > 0 === counterclockwise) return ring
    const [first = [], ...others] = ring
    return [first, ...[...others].reverse()]
}

const polygonsOf = (geometry: Geometry) =>
    membersOf(geometry).flatMap((_, member) => {
        const form = memberForm(geometry, member)
        return form?.kind === 'polygon' ? form.parts : []
    })

// The polygons that changed turn as GeoJSON asks; the others are left as they came.
export const turnChanged = (before: Geometry | null, after: Geometry): Geometry => {
    const known = new Set((before ? polygonsOf(before) : []).map((part) => JSON.stringify(part)))
    return membersOf(after).reduce((current, _, member) => {
        const form = memberForm(current, member)
        if (form?.kind !== 'polygon') return current
        return updateMember(current, member, ({ parts, ...others }) => ({
            ...others,
            parts: parts.map((rings) =>
                known.has(JSON.stringify(rings))
                    ? rings
                    : rings.map((ring, i) => turned(ring, i === 0))
            )
        }))
    }, after)
}
