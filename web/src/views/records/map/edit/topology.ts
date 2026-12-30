// Topological editing: what the records around share with a vertex or an edge changes with it.
import { dropVertex, insertVertex, moveVertex } from './edits'
import {
    edgesOf,
    ringsOf,
    samePosition,
    type Geometry,
    type Position,
    type VertexRef
} from './shapes'

export interface Neighbour {
    id: string
    version: number
    geometry: Geometry
}

export interface Link {
    neighbour: Neighbour
    refs: VertexRef[]
}

// Those changed take the place of those they were.
export const merged = <T extends { id: string }>(current: T[], changed: T[]): T[] => {
    const ids = new Set(changed.map(({ id }) => id))
    return [...current.filter(({ id }) => !ids.has(id)), ...changed]
}

export const refsAt = (geometry: Geometry, position: Position): VertexRef[] =>
    ringsOf(geometry).flatMap(({ member, part, ring, positions }) =>
        positions.flatMap((current, index) =>
            samePosition(current, position) ? [{ member, part, ring, index }] : []
        )
    )

export const linkedAt = (neighbours: Neighbour[], position: Position): Link[] =>
    neighbours
        .map((neighbour) => ({ neighbour, refs: refsAt(neighbour.geometry, position) }))
        .filter(({ refs }) => refs.length > 0)

const sameRing = (a: VertexRef, b: VertexRef) =>
    a.member === b.member && a.part === b.part && a.ring === b.ring

// The last first, so that the refs before stay right.
const backwards = (a: VertexRef, b: VertexRef) =>
    b.member - a.member || b.part - a.part || b.ring - a.ring || b.index - a.index

type Ends = [Position, Position]

// A vertex added at `position` on every edge `ends` of a geometry, whichever way it runs.
export const insertedWithin = (geometry: Geometry, [a, b]: Ends, position: Position) => {
    const refs = edgesOf(geometry)
        .filter(
            ({ ends: [p, q] }) =>
                (samePosition(p, a) && samePosition(q, b)) ||
                (samePosition(p, b) && samePosition(q, a))
        )
        .map(({ ref }) => ref)
    const inserted = [...refs]
        .sort(backwards)
        .reduce((current, ref) => insertVertex(current, ref, position), geometry)
    const shifted = refs.map((ref) => ({
        ...ref,
        index:
            ref.index +
            refs.filter((other) => sameRing(other, ref) && other.index < ref.index).length
    }))
    return { geometry: inserted, refs: shifted }
}

// The same in each neighbour that has the edge.
export const insertedOn = (neighbours: Neighbour[], ends: Ends, position: Position): Link[] =>
    neighbours.flatMap((neighbour) => {
        const { geometry, refs } = insertedWithin(neighbour.geometry, ends, position)
        return refs.length > 0 ? [{ neighbour: { ...neighbour, geometry }, refs }] : []
    })

export const movedAll = (geometry: Geometry, refs: VertexRef[], position: Position): Geometry =>
    refs.reduce((current, ref) => moveVertex(current, ref, position), geometry)

export const movedTo = (links: Link[], position: Position): Neighbour[] =>
    links.map(({ neighbour, refs }) => ({
        ...neighbour,
        geometry: movedAll(neighbour.geometry, refs, position)
    }))

// The vertex removed wherever enough others remain.
export const droppedAt = (geometry: Geometry, position: Position): Geometry =>
    refsAt(geometry, position).sort(backwards).reduce(dropVertex, geometry)

// Only the neighbours a vertex could be removed from.
export const removedAt = (neighbours: Neighbour[], position: Position): Neighbour[] =>
    neighbours.flatMap((neighbour) => {
        const geometry = droppedAt(neighbour.geometry, position)
        return geometry === neighbour.geometry ? [] : [{ ...neighbour, geometry }]
    })

const keyOf = ([x, y]: Position) => `${x} ${y}`

// The vertices of a geometry that a neighbour has too.
export const sharedVertices = (geometry: Geometry, neighbours: Neighbour[]): Position[] => {
    const held = (one: Geometry) => ringsOf(one).flatMap(({ positions }) => positions)
    const own = new Map(held(geometry).map((vertex) => [keyOf(vertex), vertex]))
    const theirs = neighbours.flatMap((one) => held(one.geometry))
    const keys = new Set(theirs.map(keyOf).filter((key) => own.has(key)))
    return [...own].flatMap(([key, vertex]) => (keys.has(key) ? [vertex] : []))
}
