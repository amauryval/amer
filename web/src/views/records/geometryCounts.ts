// What a geometry is made of, counted.
import { formOf, membersOf, type Geometry, type Kind } from './map/edit/shapes'

export interface Counts {
    vertices: number
    // Of a multiple form of several parts, else 0.
    parts: number
    holes: number
    // The points, lines and polygons of a collection.
    objects: Record<Kind, number> | null
}

export const countsOf = (geometry: Geometry): Counts => {
    const forms = membersOf(geometry).map(formOf)
    const collection = geometry.type === 'GeometryCollection'
    const [only] = forms
    const counts: Counts = {
        vertices: 0,
        parts: !collection && only && only.parts.length > 1 ? only.parts.length : 0,
        holes: 0,
        objects: collection ? { point: 0, line: 0, polygon: 0 } : null
    }
    for (const { kind, parts } of forms) {
        if (counts.objects) counts.objects[kind] += parts.length
        for (const rings of parts) {
            counts.vertices += rings.reduce((sum, ring) => sum + ring.length, 0)
            if (kind === 'polygon') counts.holes += rings.length - 1
        }
    }
    return counts
}
