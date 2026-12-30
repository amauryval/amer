// A geometry in words: the short text of a list, and the form its input expects.
import { isObject, parseExactJson } from '@/api/json'
import { GEOJSON_TYPES, SHAPES, type FieldDefinition, type Shape } from '@/api/schema'
import { exactText, formatNumber } from '@/i18n/formats'
import { t } from '@/i18n/text'

// The GeoJSON asked for: no text of the catalog, which reads braces as parameters.
const FORMS: Record<Shape, string> = {
    point: '{"type":"Point","coordinates":[x,y]}',
    linestring: '{"type":"LineString","coordinates":[[x1,y1],[x2,y2]]}',
    polygon: '{"type":"Polygon","coordinates":[[[x1,y1],[x2,y2],[x3,y3],[x1,y1]]]}',
    geometrycollection:
        '{"type":"GeometryCollection","geometries":[{"type":"Point","coordinates":[x,y]}]}'
}

// Two numbers, or three with an altitude.
const isPosition = (value: unknown): value is unknown[] =>
    Array.isArray(value) && (value.length === 2 || value.length === 3) && !value.some(Array.isArray)

// The last position of a ring repeats its first: it is no vertex of its own.
const vertices = (value: unknown, closed: boolean): number => {
    if (!Array.isArray(value)) return 0
    if (isPosition(value)) return 1
    if (value.every(isPosition)) return value.length - (closed ? 1 : 0)
    return value.reduce((sum: number, part) => sum + vertices(part, closed), 0)
}

const readJson = (text: string): unknown => {
    try {
        return parseExactJson(text)
    } catch {
        return null
    }
}

// The digits as written: JSON keeps those a number cannot hold.
const coordinate = (value: unknown): string => exactText(JSON.stringify(value))

// A text that is no geometry is shown as it is.
export const geometryText = (text: string): string => {
    const read = readJson(text)
    if (!isObject(read) || typeof read.type !== 'string') return text
    const { type } = read
    const shape = SHAPES.find((one) => GEOJSON_TYPES[one].includes(type))
    if (!shape) return text
    if (shape === 'geometrycollection') {
        const { geometries } = read
        if (!Array.isArray(geometries)) return text
        const { length } = geometries
        return t('geometry.collection', { count: formatNumber(length) }, length)
    }
    const count = vertices(read.coordinates, shape === 'polygon')
    const named = { shape: t(`geometry.shape.${shape}`) }
    if (shape !== 'point' || count !== 1) {
        return t('geometry.vertices', { ...named, count: formatNumber(count) }, count)
    }
    // A multiple form of one point holds it one level down.
    const { coordinates } = read
    const position =
        Array.isArray(coordinates) && !isPosition(coordinates) ? coordinates[0] : coordinates
    const [x, y, z] = isPosition(position) ? position : []
    const at = { ...named, x: coordinate(x), y: coordinate(y) }
    return z === undefined
        ? t('geometry.at', at)
        : t('geometry.atAltitude', { ...at, z: coordinate(z) })
}

export const geometryHint = ({ shape = 'point', srid = 4326 }: FieldDefinition): string => {
    const single = FORMS[shape]
    const multiple = GEOJSON_TYPES[shape][1]
    if (!multiple) return t('geometry.expectedAlone', { single, srid })
    return t('geometry.expected', { single, multiple, srid })
}
