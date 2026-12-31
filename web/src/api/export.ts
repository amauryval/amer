// The address of a whole table in one file.
import { filterQuery, readQuery, tableUrl, type Filter } from './records'

export type ExportFormat = 'csv' | 'geojson' | 'parquet'

export interface ExportAsked {
    format: ExportFormat
    // All of them without any.
    fields?: string[]
    // The geometry of a GeoJSON, when the table has several.
    geometry?: string
    // The EPSG code asked; without it a GeoJSON is in WGS 84, the others as the fields are.
    srid?: string
    // A CSV for a program: no apostrophe before what a spreadsheet would run.
    raw?: boolean
    // A CSV for a spreadsheet in French: semicolons, and decimals with a comma.
    semicolon?: boolean
    sort?: string
    filters?: Filter[]
}

export const exportUrl = (table: string, asked: ExportAsked) => {
    const { format, fields, geometry, srid, raw, semicolon, sort, filters = [] } = asked
    const query = readQuery()
    query.set('format', format)
    if (fields) query.set('fields', fields.join(','))
    if (geometry) query.set('geometry', geometry)
    if (srid) query.set('srid', srid)
    if (raw) query.set('raw', 'true')
    if (semicolon) query.set('separator', 'semicolon')
    if (sort) query.set('sort', sort)
    return `${tableUrl(table)}/export?${filterQuery(filters, query)}`
}
