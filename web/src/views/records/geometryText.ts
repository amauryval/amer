// A geometry in words: the short text of a list, and the form its input expects.
import { GEOJSON_TYPES, type FieldDefinition, type Shape } from '@/api/schema'
import { t } from '@/i18n/text'
import { writeWkt } from './wkt'

// The GeoJSON asked for: no text of the catalog, which reads braces as parameters.
const FORMS: Record<Shape, string> = {
    point: '{"type":"Point","coordinates":[x,y]}',
    linestring: '{"type":"LineString","coordinates":[[x1,y1],[x2,y2]]}',
    polygon: '{"type":"Polygon","coordinates":[[[x1,y1],[x2,y2],[x3,y3],[x1,y1]]]}',
    geometrycollection:
        '{"type":"GeometryCollection","geometries":[{"type":"Point","coordinates":[x,y]}]}'
}

// More than a cell shows, even of a wide column.
const MOST = 200

// The start of its WKT; a text that is no geometry is shown as it is.
export const geometryText = (text: string): string => {
    const wkt = writeWkt(text)
    if (wkt === null) return text
    return wkt.length > MOST ? `${wkt.slice(0, MOST)}…` : wkt
}

export const geometryHint = ({ shape = 'point', srid = 4326 }: FieldDefinition): string => {
    const single = FORMS[shape]
    const multiple = GEOJSON_TYPES[shape][1]
    if (!multiple) return t('geometry.expectedAlone', { single, srid })
    return t('geometry.expected', { single, multiple, srid })
}
