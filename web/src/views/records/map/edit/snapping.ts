// Snapping: distances are those of the screen, positions those of the field.
import { edgesOf, verticesOf, type Edge, type Geometry, type Position } from './shapes'

export type Pixel = [number, number]

// Null for what cannot be converted.
export interface Screen {
    pixel: (position: Position) => Pixel | null
    position: (pixel: Pixel) => Position | null
}

export const SNAP_TOLERANCE = 10

export interface Snap {
    position: Position
    // The edge it lies on, when it is no vertex.
    edge?: [Position, Position]
}

export const distance = (a: Pixel, b: Pixel) => Math.hypot(a[0] - b[0], a[1] - b[1])

type Box = [number, number, number, number]

// The rectangle of the field around the pointer, so that only what is near is converted.
const boxAt = ([x, y]: Pixel, screen: Screen): Box => {
    const xs: number[] = []
    const ys: number[] = []
    for (const dx of [-SNAP_TOLERANCE, SNAP_TOLERANCE]) {
        for (const dy of [-SNAP_TOLERANCE, SNAP_TOLERANCE]) {
            const corner = screen.position([x + dx, y + dy])
            if (!corner) return [-Infinity, -Infinity, Infinity, Infinity]
            xs.push(corner[0] ?? 0)
            ys.push(corner[1] ?? 0)
        }
    }
    return [Math.min(...xs), Math.min(...ys), Math.max(...xs), Math.max(...ys)]
}

const boxOf = (positions: Position[]): Box => {
    const box: Box = [Infinity, Infinity, -Infinity, -Infinity]
    for (const [x = 0, y = 0] of positions) {
        box[0] = Math.min(box[0], x)
        box[1] = Math.min(box[1], y)
        box[2] = Math.max(box[2], x)
        box[3] = Math.max(box[3], y)
    }
    return box
}

const touch = (a: Box, b: Box) => a[2] >= b[0] && a[0] <= b[2] && a[3] >= b[1] && a[1] <= b[3]

interface Targets {
    box: Box
    vertices: Position[]
    edges: Edge['ends'][]
}

// Read once by geometry, which is never changed in place: the pointer asks at every move.
const known = new WeakMap<Geometry, Targets>()

const targetsOf = (geometry: Geometry): Targets => {
    const kept = known.get(geometry)
    if (kept) return kept
    const vertices = verticesOf(geometry)
    const edges = edgesOf(geometry).map(({ ends }) => ends)
    const targets = { box: boxOf(vertices), vertices, edges }
    known.set(geometry, targets)
    return targets
}

const along = (pointer: Pixel, a: Pixel, b: Pixel) => {
    const [dx, dy] = [b[0] - a[0], b[1] - a[1]]
    const length = dx * dx + dy * dy
    if (length === 0) return 0
    return Math.min(1, Math.max(0, ((pointer[0] - a[0]) * dx + (pointer[1] - a[1]) * dy) / length))
}

const onEdge = (pointer: Pixel, [a, b]: [Position, Position], screen: Screen) => {
    const [from, to] = [screen.pixel(a), screen.pixel(b)]
    if (!from || !to) return null
    const t = along(pointer, from, to)
    const gap = distance(pointer, [
        from[0] + t * (to[0] - from[0]),
        from[1] + t * (to[1] - from[1])
    ])
    const [ax = 0, ay = 0] = a
    const [bx = 0, by = 0] = b
    if (t === 0 || t === 1) return { gap, snap: { position: t === 0 ? [ax, ay] : [bx, by] } }
    const position = [ax + t * (bx - ax), ay + t * (by - ay)]
    return { gap, snap: { position, edge: [a, b] satisfies [Position, Position] } }
}

// A vertex wins over an edge; `vertices` are those of what is being drawn or changed.
export const snapAt = (
    pointer: Pixel,
    neighbours: Geometry[],
    vertices: Position[],
    screen: Screen
): Snap | null => {
    const box = boxAt(pointer, screen)
    const near = neighbours.map(targetsOf).filter((one) => touch(one.box, box))
    let best: Snap | null = null
    let closest = SNAP_TOLERANCE
    for (const vertex of [...vertices, ...near.flatMap((one) => one.vertices)]) {
        if (!touch(boxOf([vertex]), box)) continue
        const pixel = screen.pixel(vertex)
        if (!pixel || distance(pointer, pixel) > closest) continue
        closest = distance(pointer, pixel)
        best = { position: vertex.slice(0, 2) }
    }
    if (best) return best
    for (const ends of near.flatMap((one) => one.edges)) {
        if (!touch(boxOf(ends), box)) continue
        const found = onEdge(pointer, ends, screen)
        if (!found || found.gap > closest) continue
        closest = found.gap
        best = found.snap
    }
    return best
}
