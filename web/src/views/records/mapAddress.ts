// What the address says of the view of the records: the list or the map, the field shown, the place.
import type { LocationQuery, LocationQueryRaw } from 'vue-router'
import type { TableDefinition } from '@/api/schema'
import { servedFields } from './recordText'

export type View = 'list' | 'map'

export interface Place {
    zoom: number
    latitude: number
    longitude: number
}

export const geometryFields = (table: TableDefinition | undefined) =>
    servedFields(table).filter((field) => field.type === 'geometry')

export const viewOf = (query: LocationQuery, table: TableDefinition | undefined): View =>
    query.view === 'map' && geometryFields(table).length > 0 ? 'map' : 'list'

export const mapFieldOf = (query: LocationQuery, table: TableDefinition | undefined) => {
    const fields = geometryFields(table)
    return fields.find((field) => field.name === query.field) ?? fields[0]
}

// `zoom/latitude/longitude`.
export const placeOf = (query: LocationQuery): Place | null => {
    if (typeof query.at !== 'string') return null
    const parts = query.at.split('/')
    if (parts.length !== 3 || parts.includes('')) return null
    const [zoom = NaN, latitude = NaN, longitude = NaN] = parts.map(Number)
    const read = Math.abs(latitude) <= 90 && Math.abs(longitude) <= 180 && zoom >= 0 && zoom <= 24
    return read ? { zoom, latitude, longitude } : null
}

export const placeText = ({ zoom, latitude, longitude }: Place) =>
    `${zoom.toFixed(2)}/${latitude.toFixed(6)}/${longitude.toFixed(6)}`

export const withPlace = (
    query: LocationQuery,
    { zoom, latitude, longitude }: Place
): LocationQueryRaw => ({
    ...query,
    at: placeText({ zoom, latitude, longitude })
})

export const withView = (query: LocationQuery, view: View): LocationQueryRaw => {
    const { view: _former, ...others } = query
    return view === 'map' ? { ...others, view } : others
}

// Another field may be elsewhere: the map goes to its records.
export const withField = (query: LocationQuery, field: string): LocationQueryRaw => {
    const { at: _former, ...others } = query
    return { ...others, field }
}

export const mapParams = (query: LocationQuery): LocationQueryRaw =>
    Object.fromEntries(
        Object.entries(query).filter(([name]) => ['view', 'field', 'at'].includes(name))
    )
