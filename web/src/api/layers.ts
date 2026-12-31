// The other geographic formats a table is made of, which serve the import alone
// (spec/engine-files.md §8.9).
import { fileUrlOf } from './files'
import { getJson } from './http'
import type { FieldType } from './schema'

export const LAYER_EXTENSIONS = ['.geojson', '.json', '.gpkg', '.kml', '.zip']

export const GEOJSON_EXTENSIONS = ['.geojson', '.json']
// A GeoJSON is read whole, in memory.
export const GEOJSON_MAX_BYTES = 200 * 1024 * 1024

export const KML_FORMAT = 'kml'

export interface LayerColumn {
    name: string
    type: FieldType
}

export interface FileLayer {
    name: string
    rows: number
    columns: LayerColumn[]
    // Null without an EPSG code.
    srid?: number | null
}

export interface FileLayers {
    format: string
    layers: FileLayer[]
}

export const getLayers = (id: string, signal?: AbortSignal): Promise<FileLayers> =>
    getJson(`${fileUrlOf(id)}/layers`, signal)
