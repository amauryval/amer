import { addressOf } from './address'
import { getJson, sendJson } from './http'

export type RecordData = Record<string, unknown>

// The records pointed at, by table then id.
export type Included = Record<string, Record<string, RecordData>>

export interface RecordPage {
    items: RecordData[]
    next: string | null
    included?: Included
}

export interface RecordAnswer {
    item: RecordData
    included?: Included
}

export type FilterOperator =
    | 'contains'
    | 'ne'
    | 'gt'
    | 'gte'
    | 'lt'
    | 'lte'
    | 'has'
    | 'null'
    | 'in'
    | 'bbox'

export interface Filter {
    field: string
    // Equality without one.
    operator?: FilterOperator
    value: string
}

export interface ListParams {
    limit: number
    include?: string[]
    cursor?: string
    sort?: string
    filters?: Filter[]
}

export const filterParam = ({ field, operator }: Pick<Filter, 'field' | 'operator'>) =>
    `filter[${field}]${operator ? `[${operator}]` : ''}`

export const idOf = (record: RecordData): string => (typeof record.id === 'string' ? record.id : '')

export const versionOf = (record: RecordData | null): number =>
    typeof record?._version === 'number' ? record._version : 0

export const tableUrl = (table: string) => `/api/table/${encodeURIComponent(table)}`

export const tableAddress = (table: string) => addressOf(tableUrl(table))

const recordUrl = (table: string, id: string) => `${tableUrl(table)}/${encodeURIComponent(id)}`

// Outside what the main API allows its readers, for a write as for a read.
const asAdmin = (url: string) => `${url}?as=admin`

// The administration reads as such, so that it learns that its session ended.
export const readQuery = (include: string[] = []) => {
    const query = new URLSearchParams({ as: 'admin' })
    if (include.length > 0) query.set('include', include.join(','))
    return query
}

export const filterQuery = (filters: Filter[], query = new URLSearchParams()) => {
    for (const filter of filters) query.append(filterParam(filter), filter.value)
    return query
}

export const listQuery = ({ limit, include, cursor, sort, filters = [] }: ListParams) => {
    const query = readQuery(include)
    query.set('limit', String(limit))
    if (cursor) query.set('cursor', cursor)
    if (sort) query.set('sort', sort)
    return filterQuery(filters, query)
}

export const listRecords = (
    table: string,
    params: ListParams,
    signal?: AbortSignal
): Promise<RecordPage> => getJson(`${tableUrl(table)}?${listQuery(params)}`, signal)

export const readRecord = (
    table: string,
    id: string,
    include: string[],
    signal?: AbortSignal
): Promise<RecordAnswer> => getJson(`${recordUrl(table, id)}?${readQuery(include)}`, signal)

export const createRecord = (table: string, values: RecordData) =>
    sendJson<RecordAnswer>('POST', asAdmin(tableUrl(table)), values)

export const updateRecord = (table: string, id: string, version: number, values: RecordData) =>
    sendJson<RecordAnswer>('PATCH', asAdmin(recordUrl(table, id)), { ...values, _version: version })

export const removeRecord = (table: string, id: string, version: number) =>
    sendJson('DELETE', `${asAdmin(recordUrl(table, id))}&_version=${version}`)

export type Write =
    | { op: 'create'; table: string; values: RecordData }
    | { op: 'update'; table: string; id: string; _version: number; values: RecordData }

// All made or none, answered in the order asked.
export const writeBatch = (writes: Write[]) =>
    sendJson<{ items: RecordData[] }>('POST', asAdmin('/api/batch'), { writes })
