export type ExportFormat = 'csv' | 'geojson' | 'parquet'

export interface ExportQuery<N extends Table<V>, V extends View = VisitorView> extends Pick<
    Query<N, never, V>,
    'filter' | 'search' | 'searchIn' | 'sort' | 'signal'
> {
    format: ExportFormat
    fields?: (keyof V['tables'][N] & string)[]
    /** The geometry a GeoJSON draws, when the table has several. */
    geometry?: keyof V['tables'][N] & string
    /** The EPSG code of the geometries. */
    srid?: number
    /** CSV: leaves the texts a spreadsheet would run as they are. */
    raw?: boolean
    /** CSV: `semicolon` for a spreadsheet that writes a decimal with a comma. */
    separator?: 'comma' | 'semicolon'
}

function exportParams(query: {
    format: string
    filter?: object
    fields?: string[]
    geometry?: string
    srid?: number
    raw?: boolean
    separator?: string
}): [string, string][] {
    const params = [...listParams(query), ...emptied(query.filter)]
    params.push(['format', query.format])
    if (query.fields !== undefined) params.push(['fields', query.fields.join(',')])
    if (query.geometry !== undefined) params.push(['geometry', query.geometry])
    if (query.srid !== undefined) params.push(['srid', String(query.srid)])
    if (query.raw !== undefined) params.push(['raw', String(query.raw)])
    if (query.separator !== undefined) params.push(['separator', query.separator])
    return params
}
