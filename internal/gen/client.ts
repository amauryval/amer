type Scalar = string | number | boolean

export type Emptiness = { null?: boolean }

export type Equatable<V> = V | { eq?: V; ne?: V; in?: V[]; null?: boolean }

type Comparisons<V> = {
    eq?: V
    ne?: V
    lt?: V
    lte?: V
    gt?: V
    gte?: V
    in?: V[]
    null?: boolean
}

export type Ordered<V> = V | Comparisons<V>

export type Textual<V> = V | (Comparisons<V> & { contains?: string })

export type Holds = { has?: string | string[] }

export type Located = Emptiness & { bbox?: [number, number, number, number] }

export interface View {
    tables: object
    filters: object
    relations: object
}

export interface VisitorView {
    tables: Tables
    filters: Filters
    relations: Relations
}

export interface UserView {
    tables: UserTables
    filters: UserFilters
    relations: UserRelations
}

export type Table<V extends View = VisitorView> = keyof V['tables'] &
    keyof V['filters'] &
    keyof V['relations'] &
    string

export type Relation<N extends Table<V>, V extends View = VisitorView> = keyof V['relations'][N] &
    string

type Sortable<F> = {
    [K in keyof F]-?: [Extract<F[K], Scalar>] extends [never] ? never : K
}[keyof F] &
    string

// A text alone takes a part of itself; the identifier is one no search reads.
type Containing<T> = T extends object ? ('contains' extends keyof T ? T : never) : never

export type TextField<N extends Table<V>, V extends View = VisitorView> = Exclude<
    {
        [K in keyof V['filters'][N]]-?: [Containing<V['filters'][N][K]>] extends [never] ? never : K
    }[keyof V['filters'][N]] &
        string,
    'id'
>

export type Order<N extends Table<V>, V extends View = VisitorView> =
    | Sortable<V['filters'][N]>
    | `-${Sortable<V['filters'][N]>}`

export type Included<N extends Table<V>, I extends Relation<N, V>, V extends View = VisitorView> = {
    [T in V['relations'][N][I] & (Table<V> | keyof Files)]?: Record<
        string,
        T extends keyof Files ? Files[T] : V['tables'][T & Table<V>]
    >
}

export interface Query<N extends Table<V>, I extends Relation<N, V>, V extends View = VisitorView> {
    filter?: Partial<V['filters'][N]>
    search?: string
    searchIn?: TextField<N, V> | TextField<N, V>[]
    sort?: Order<N, V> | Order<N, V>[]
    limit?: number
    cursor?: string
    include?: I[]
    signal?: AbortSignal
}

// A geometry alone is read by rectangle.
type Placed<T> = T extends object ? ('bbox' extends keyof T ? T : never) : never

export type GeometryField<N extends Table<V>, V extends View = VisitorView> = {
    [K in keyof V['filters'][N]]-?: [Placed<V['filters'][N][K]>] extends [never] ? never : K
}[keyof V['filters'][N]] &
    string

export interface TilesQuery<N extends Table<V>, V extends View = VisitorView> extends Pick<
    Query<N, never, V>,
    'filter' | 'search' | 'searchIn'
> {
    /** What the objects of a tile carry beside their identifier. */
    fields?: (keyof V['tables'][N] & string)[]
}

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

export interface Page<N extends Table<V>, I extends Relation<N, V>, V extends View = VisitorView> {
    items: V['tables'][N][]
    next: string | null
    included?: Included<N, I, V>
}

export interface Item<N extends Table<V>, I extends Relation<N, V>, V extends View = VisitorView> {
    item: V['tables'][N]
    included?: Included<N, I, V>
}

export class AmerError extends Error {
    readonly status: number
    readonly code: string
    readonly params: Record<string, unknown>
    readonly write?: number

    constructor(
        status: number,
        code: string,
        params: Record<string, unknown> = {},
        write?: number
    ) {
        super(`${status} ${code}`)
        this.name = 'AmerError'
        this.status = status
        this.code = code
        this.params = params
        this.write = write
    }
}

type Condition = Scalar | Record<string, Scalar | Scalar[] | undefined>

type Conditions = Record<string, Condition | undefined>

function filterParams(filter: Conditions): [string, string][] {
    const params: [string, string][] = []
    for (const [field, condition] of Object.entries(filter)) {
        if (condition === undefined) continue
        const asked = typeof condition === 'object' ? condition : { eq: condition }
        for (const [operator, value] of Object.entries(asked)) {
            if (value === undefined) continue
            const name = operator === 'eq' ? `filter[${field}]` : `filter[${field}][${operator}]`
            // A rectangle is one value, its numbers separated by commas.
            const values = operator === 'bbox' ? [String(value)] : ([] as Scalar[]).concat(value)
            for (const one of values) params.push([name, String(one)])
        }
    }
    return params
}

// One among none matches nothing, which no parameter can say.
function matchesNothing(filter: Conditions): boolean {
    return Object.values(filter).some(
        (condition) =>
            typeof condition === 'object' &&
            Array.isArray(condition.in) &&
            condition.in.length === 0
    )
}

async function failure(response: Response): Promise<AmerError> {
    const body: unknown = await response.json().catch(() => null)
    const problem = (typeof body === 'object' && body !== null ? body : {}) as {
        code?: unknown
        params?: Record<string, unknown>
        write?: unknown
    }
    if (typeof problem.code !== 'string') return new AmerError(response.status, 'internal')
    const write = typeof problem.write === 'number' ? problem.write : undefined
    return new AmerError(response.status, problem.code, problem.params, write)
}

export interface ClientOptions {
    base?: string
    fetch?: typeof fetch
}

function listParams(query: {
    filter?: object
    search?: string
    searchIn?: string | string[]
    sort?: string | string[]
}): [string, string][] {
    const params = filterParams((query.filter ?? {}) as Conditions)
    const sort = ([] as string[]).concat(query.sort ?? [])
    if (sort.length > 0) params.push(['sort', sort.join(',')])
    if (query.search !== undefined) params.push(['search', query.search])
    const searchIn = ([] as string[]).concat(query.searchIn ?? [])
    if (searchIn.length > 0) params.push(['search_in', searchIn.join(',')])
    return params
}

// A list matching nothing, as a condition the server knows: no record is without an identifier.
function emptied(filter: object = {}): [string, string][] {
    return matchesNothing(filter as Conditions) ? [['filter[id][null]', 'true']] : []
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

type Send = (path: string, init: RequestInit) => Promise<Response>

function sender(options: ClientOptions): Send {
    const base = options.base ?? ''
    const transport: typeof fetch = options.fetch ?? ((input, init) => fetch(input, init))
    return async (path, init) => {
        const response = await transport(base + path, init)
        if (!response.ok) throw await failure(response)
        return response
    }
}

function json(method: string, body: unknown): RequestInit {
    return {
        method,
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(body)
    }
}

function tablePath(table: string, id?: string): string {
    const path = `/api/table/${encodeURIComponent(table)}`
    return id === undefined ? path : `${path}/${encodeURIComponent(id)}`
}

// The address of tiles as a map takes it, whole, its {z}, {x} and {y} left to the map.
function tilesAddress(address: string, params: [string, string][]): string {
    const whole = new URL(address, globalThis.location?.href).href
    return `${whole}/{z}/{x}/{y}?${new URLSearchParams(params).toString()}`
}

function reader<V extends View>(send: Send, as: 'visitor' | 'user', base: string) {
    async function read<T>(
        path: string,
        params: [string, string][],
        include: string[] = [],
        signal?: AbortSignal
    ): Promise<T> {
        const search = new URLSearchParams([['as', as], ...params])
        if (include.length > 0) search.set('include', include.join(','))
        const response = await send(`${path}?${search.toString()}`, { signal })
        return (await response.json()) as T
    }

    return {
        async list<N extends Table<V>, I extends Relation<N, V> = never>(
            table: N,
            query: Query<N, I, V> = {}
        ): Promise<Page<N, I, V>> {
            const filter = (query.filter ?? {}) as object as Conditions
            if (matchesNothing(filter)) return { items: [], next: null }
            const params = listParams(query)
            if (query.limit !== undefined) params.push(['limit', String(query.limit)])
            if (query.cursor !== undefined) params.push(['cursor', query.cursor])
            return read<Page<N, I, V>>(tablePath(table), params, query.include, query.signal)
        },

        get<N extends Table<V>, I extends Relation<N, V> = never>(
            table: N,
            id: string,
            query: { include?: I[]; signal?: AbortSignal } = {}
        ): Promise<Item<N, I, V>> {
            return read<Item<N, I, V>>(tablePath(table, id), [], query.include, query.signal)
        },

        /** The address of the vector tiles of a geometry field, for a map; their layer is named after it. */
        tilesUrl<N extends Table<V>>(
            table: N,
            field: GeometryField<N, V>,
            query: TilesQuery<N, V> = {}
        ): string {
            const params: [string, string][] = [
                ['as', as],
                ...listParams(query),
                ...emptied(query.filter)
            ]
            if (query.fields !== undefined) params.push(['fields', query.fields.join(',')])
            return tilesAddress(
                `${base}${tablePath(table)}/tiles/${encodeURIComponent(field)}`,
                params
            )
        },

        /** The whole table in one file, its body still to be read. */
        export<N extends Table<V>>(table: N, query: ExportQuery<N, V>): Promise<Response> {
            const search = new URLSearchParams([['as', as], ...exportParams(query)])
            return send(`${tablePath(table)}/export?${search.toString()}`, {
                signal: query.signal
            })
        }
    }
}

function caller<F extends string>(send: Send) {
    return (name: F, init: { body?: unknown; signal?: AbortSignal } = {}): Promise<Response> => {
        const request = init.body === undefined ? { method: 'POST' } : json('POST', init.body)
        return send(`/api/rpc/${encodeURIComponent(name)}`, {
            ...request,
            signal: init.signal
        })
    }
}

export function createClient(options: ClientOptions = {}) {
    const send = sender(options)
    return {
        ...reader<VisitorView>(send, 'visitor', options.base ?? ''),
        ...fileAddresses(options.base ?? ''),
        ...dataFileReader(send, 'visitor', options.base ?? ''),
        call: caller<PublicFunction>(send),
        follow: follower<LiveTable, PublicChannel>(options.base ?? '', '?as=visitor')
    }
}
