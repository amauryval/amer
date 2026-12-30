// The map of a geometry field: its tiles, and where its records are.
import { addressOf } from './address'
import { getJson } from './http'
import { filterQuery, readQuery, tableUrl, type Filter } from './records'

export interface Extent {
    // West, south, east, north, in degrees of WGS 84.
    bounds: [number, number, number, number] | null
    count: number
}

const tilesUrl = (table: string, field: string) =>
    `${tableUrl(table)}/tiles/${encodeURIComponent(field)}`

const asked = (filters: Filter[]) => `?${filterQuery(filters, readQuery())}`

// Absolute, as MapLibre asks; written by hand, a URL would encode the braces. The description
// gives the whole address too, for the other programs.
export const tileTemplate = (table: string, field: string, filters: Filter[]) =>
    `${window.location.origin}${addressOf(tilesUrl(table, field))}/{z}/{x}/{y}${asked(filters)}`

// Of the TileJSON describing the tiles, what a map is framed with; `bounds` is left out of it
// without any.
export const getExtent = async (
    table: string,
    field: string,
    filters: Filter[],
    signal?: AbortSignal
): Promise<Extent> => {
    const { bounds, count }: Partial<Extent> & Pick<Extent, 'count'> = await getJson(
        `${tilesUrl(table, field)}${asked(filters)}`,
        signal
    )
    return { bounds: bounds ?? null, count }
}
