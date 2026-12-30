// What a click on the map points at, from the objects of the tiles under it.
export type Position = [number, number]

export interface Hit {
    id: string
    // Records merged into the object, 1 when it is alone.
    count: number
    at: Position
}

export type Picked =
    | { kind: 'zoom'; at: Position; zoom: number }
    | { kind: 'stacked'; id: string; count: number }
    | { kind: 'records'; ids: string[] }

const ZOOM_STEP = 3

interface Feature {
    properties: Record<string, unknown>
    geometry: { type: string; coordinates?: unknown }
}

const positionOf = ({ type, coordinates }: Feature['geometry'], clicked: Position): Position => {
    if (type !== 'Point' || !Array.isArray(coordinates)) return clicked
    const [x, y]: unknown[] = coordinates
    return typeof x === 'number' && typeof y === 'number' ? [x, y] : clicked
}

export const hitsOf = (features: Feature[], clicked: Position): Hit[] =>
    features.flatMap(({ properties: { id, count }, geometry }) =>
        typeof id === 'string'
            ? [
                  {
                      id,
                      count: typeof count === 'number' ? count : 1,
                      at: positionOf(geometry, clicked)
                  }
              ]
            : []
    )

// A merged object is zoomed in on until the greatest zoom, where its records are at one place.
export const pickOf = (hits: Hit[], zoom: number, maxZoom: number): Picked | null => {
    const [merged] = hits.filter(({ count }) => count > 1).sort((a, b) => b.count - a.count)
    if (merged) {
        const { id, count, at } = merged
        if (zoom >= maxZoom - 0.5) return { kind: 'stacked', id, count }
        return { kind: 'zoom', at, zoom: Math.min(zoom + ZOOM_STEP, maxZoom) }
    }
    const ids = [...new Set(hits.map(({ id }) => id))]
    return ids.length > 0 ? { kind: 'records', ids } : null
}
