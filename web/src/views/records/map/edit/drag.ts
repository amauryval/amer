// A vertex being dragged, or one added on an edge, with what the records around share with it.
import { insertVertex } from './edits'
import {
    edgesOf,
    ringsOf,
    samePosition,
    vertexAt,
    verticesOf,
    type Geometry,
    type Position,
    type VertexRef
} from './shapes'
import { distance, type Pixel, type Screen, type Snap } from './snapping'
import {
    insertedOn,
    insertedWithin,
    linkedAt,
    merged,
    movedAll,
    movedTo,
    refsAt,
    type Link,
    type Neighbour
} from './topology'

export interface Handle {
    ref: VertexRef
    // The edge a vertex is added on; absent for a vertex in place.
    edge?: [Position, Position]
    at: Position
}

export interface Drag {
    // One, or all those of the geometry at this place with topological editing.
    refs: VertexRef[]
    geometry: Geometry
    links: Link[]
    // The other vertices of the geometry, which it snaps to.
    own: Position[]
}

// `neighbours` is null without topological editing: the vertex moves alone.
export const startDrag = (
    geometry: Geometry,
    { ref, edge, at }: Handle,
    neighbours: Neighbour[] | null
): Drag => {
    if (!neighbours) {
        const held = edge ? insertVertex(geometry, ref, at) : geometry
        return { refs: [ref], geometry: held, links: [], own: verticesOf(held, ref) }
    }
    const { geometry: held, refs } = edge
        ? insertedWithin(geometry, edge, at)
        : { geometry, refs: refsAt(geometry, vertexAt(geometry, ref) ?? at) }
    const links = edge ? insertedOn(neighbours, edge, at) : linkedAt(neighbours, at)
    const own = verticesOf(held).filter((vertex) => !samePosition(vertex, at))
    return { refs, geometry: held, links, own }
}

export const draggedTo = ({ refs, geometry, links }: Drag, position: Position) => ({
    geometry: movedAll(geometry, refs, position),
    changed: movedTo(links, position)
})

// The neighbours taking a vertex where one was put on their edge.
export const putOnEdges = (neighbours: Neighbour[], snaps: Snap[]): Neighbour[] => {
    let changed: Neighbour[] = []
    for (const { position, edge } of snaps) {
        if (!edge) continue
        const links = insertedOn(merged(neighbours, changed), edge, position)
        changed = merged(
            changed,
            links.map(({ neighbour }) => neighbour)
        )
    }
    return changed
}

const middle = ([ax = 0, ay = 0]: Position, [bx = 0, by = 0]: Position): Position => [
    (ax + bx) / 2,
    (ay + by) / 2
]

export const vertexHandles = (geometry: Geometry): Handle[] =>
    ringsOf(geometry).flatMap(({ member, part, ring, positions }) =>
        positions.map((at, index) => ({ ref: { member, part, ring, index }, at }))
    )

export const middleHandles = (geometry: Geometry): Handle[] =>
    edgesOf(geometry).map(({ ref, ends }) => ({ ref, edge: ends, at: middle(...ends) }))

const nearest = (pixel: Pixel, handles: Handle[], screen: Screen, tolerance: number) => {
    let found: Handle | null = null
    let closest = tolerance
    for (const handle of handles) {
        const at = screen.pixel(handle.at)
        if (!at || distance(pixel, at) > closest) continue
        closest = distance(pixel, at)
        found = handle
    }
    return found
}

// A vertex wins over a place to add one.
export const handleAt = (
    geometry: Geometry,
    pixel: Pixel,
    screen: Screen,
    tolerance: number
): Handle | null =>
    nearest(pixel, vertexHandles(geometry), screen, tolerance) ??
    nearest(pixel, middleHandles(geometry), screen, tolerance)
