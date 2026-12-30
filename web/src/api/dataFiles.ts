// A CSV or a Parquet the engine keeps, read as a table (spec/engine-files.md §8.7).
import { fileUrlOf, type AmerFile } from './files'
import { getJson } from './http'
import { listQuery, readQuery, type ListParams, type RecordData } from './records'
import type { FieldType } from './schema'

export const CSV_TYPE = 'text/csv'
export const PARQUET_TYPE = 'application/vnd.apache.parquet'

// The types a column of a CSV may be given.
export const CORRECTED_TYPES = ['text', 'integer', 'decimal', 'boolean', 'date', 'instant'] as const

export type CorrectedType = (typeof CORRECTED_TYPES)[number]

export interface FileColumn {
    name: string
    type: FieldType
    found: FieldType
    // Of a geometry, null without an EPSG code.
    srid?: number | null
    // The values a type tried would give empty.
    refused?: number
}

export interface FileColumns {
    columns: FileColumn[]
    rows: number
}

export interface RowPage {
    items: RecordData[]
    next: string | null
}

export const isDataFile = ({ type, digest }: Pick<AmerFile, 'type' | 'digest'>): boolean =>
    digest !== null && (type === CSV_TYPE || type === PARQUET_TYPE)

// What a file to send may be named: its type is only told by the server.
export const DATA_EXTENSIONS = ['.csv', '.parquet', '.geoparquet']

export const hasDataName = (name: string): boolean =>
    DATA_EXTENSIONS.some((extension) => name.toLowerCase().endsWith(extension))

export const getColumns = (
    id: string,
    tried: Record<string, CorrectedType> = {},
    signal?: AbortSignal
): Promise<FileColumns> => {
    const query = new URLSearchParams({ as: 'admin' })
    for (const [name, type] of Object.entries(tried)) query.set(`types[${name}]`, type)
    return getJson(`${fileUrlOf(id)}/columns?${query}`, signal)
}

export const listRows = (id: string, params: ListParams, signal?: AbortSignal): Promise<RowPage> =>
    getJson(`${fileUrlOf(id)}/rows?${listQuery(params)}`, signal)

// A row by its rank in the file, from 1.
export const getRow = (id: string, rank: number, signal?: AbortSignal): Promise<RecordData> =>
    getJson(`${fileUrlOf(id)}/rows/${rank}?${readQuery()}`, signal)

export const fileTilesUrl = (id: string, column: string) =>
    `${fileUrlOf(id)}/tiles/${encodeURIComponent(column)}`
