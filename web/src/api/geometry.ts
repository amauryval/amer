// What the server computes of a geometry.
import { sendJson } from './http'

// Metres, square metres and degrees of WGS 84; null when the geometry has nothing of the kind.
export interface Measures {
    length: number | null
    area: number | null
    perimeter: number | null
    // Longitude then latitude, of a lone point.
    position: [number, number] | null
}

export const measureGeometry = (
    srid: number,
    geometry: unknown,
    signal?: AbortSignal
): Promise<Measures> => sendJson('POST', '/api/geometry/measure', { srid, geometry }, signal)
