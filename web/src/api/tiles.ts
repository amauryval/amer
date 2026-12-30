// The map of a geometry field: its tiles, and where its records are.
import { addressOf } from './address'
import { getJson } from './http'
import { filterQuery, tableUrl, type Filter } from './records'

export interface Extent {
    // West, south, east, north, in degrees of WGS 84.
    bounds: [number, number, number, number] | null
    count: number
}

const tilesUrl = (table: string, field: string) =>
    `${tableUrl(table)}/tiles/${encodeURIComponent(field)}`

const asked = (filters: Filter[]) => {
    const query = filterQuery(filters).toString()
    return query && `?${query}`
}

// Absolute, as MapLibre asks; written by hand, a URL would encode the braces.
export const tileTemplate = (table: string, field: string, filters: Filter[]) =>
    `${window.location.origin}${addressOf(tilesUrl(table, field))}/{z}/{x}/{y}${asked(filters)}`

export const getExtent = (
    table: string,
    field: string,
    filters: Filter[],
    signal?: AbortSignal
): Promise<Extent> => getJson(`${tilesUrl(table, field)}${asked(filters)}`, signal)
