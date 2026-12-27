type Scalar = string | number | boolean

export type Emptiness = { null?: boolean }

export type Equatable<V> = V | { eq?: V; ne?: V; in?: V[]; null?: boolean }

export type Ordered<V> =
    | V
    | {
          eq?: V
          ne?: V
          lt?: V
          lte?: V
          gt?: V
          gte?: V
          in?: V[]
          null?: boolean
      }

export type Holds = { has?: string | string[] }

export type Table = keyof Tables & keyof Filters & keyof Relations & string

export type Relation<N extends Table> = keyof Relations[N] & string

type Sortable<N extends Table> = {
    [K in keyof Filters[N]]-?: [Extract<Filters[N][K], Scalar>] extends [never] ? never : K
}[keyof Filters[N]] &
    string

export type Order<N extends Table> = Sortable<N> | `-${Sortable<N>}`

export type Included<N extends Table, I extends Relation<N>> = {
    [T in Relations[N][I] & Table]?: Record<string, Tables[T]>
}

export interface Query<N extends Table, I extends Relation<N>> {
    filter?: Partial<Filters[N]>
    sort?: Order<N> | Order<N>[]
    limit?: number
    cursor?: string
    include?: I[]
    signal?: AbortSignal
}

export interface Page<N extends Table, I extends Relation<N>> {
    items: Tables[N][]
    next: string | null
    included?: Included<N, I>
}

export interface Item<N extends Table, I extends Relation<N>> {
    item: Tables[N]
    included?: Included<N, I>
}

export class AmerError extends Error {
    readonly status: number
    readonly code: string
    readonly params: Record<string, unknown>

    constructor(status: number, code: string, params: Record<string, unknown> = {}) {
        super(`${status} ${code}`)
        this.name = 'AmerError'
        this.status = status
        this.code = code
        this.params = params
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
            for (const one of ([] as Scalar[]).concat(value)) params.push([name, String(one)])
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
    }
    if (typeof problem.code !== 'string') return new AmerError(response.status, 'internal')
    return new AmerError(response.status, problem.code, problem.params)
}

export function createClient(options: { base?: string; fetch?: typeof fetch } = {}) {
    const base = options.base ?? ''
    const transport: typeof fetch = options.fetch ?? ((input, init) => fetch(input, init))

    async function send(path: string, init: RequestInit): Promise<Response> {
        const response = await transport(base + path, init)
        if (!response.ok) throw await failure(response)
        return response
    }

    async function read<T>(
        path: string,
        params: [string, string][],
        include: string[] = [],
        signal?: AbortSignal
    ): Promise<T> {
        const search = new URLSearchParams([['as', 'visitor'], ...params])
        if (include.length > 0) search.set('include', include.join(','))
        const response = await send(`${path}?${search.toString()}`, { signal })
        return (await response.json()) as T
    }

    return {
        async list<N extends Table, I extends Relation<N> = never>(
            table: N,
            query: Query<N, I> = {}
        ): Promise<Page<N, I>> {
            const filter = (query.filter ?? {}) as object as Conditions
            if (matchesNothing(filter)) return { items: [], next: null }
            const params = filterParams(filter)
            const sort = ([] as string[]).concat(query.sort ?? [])
            if (sort.length > 0) params.push(['sort', sort.join(',')])
            if (query.limit !== undefined) params.push(['limit', String(query.limit)])
            if (query.cursor !== undefined) params.push(['cursor', query.cursor])
            const path = `/api/t/${encodeURIComponent(table)}`
            return read<Page<N, I>>(path, params, query.include, query.signal)
        },

        get<N extends Table, I extends Relation<N> = never>(
            table: N,
            id: string,
            query: { include?: I[]; signal?: AbortSignal } = {}
        ): Promise<Item<N, I>> {
            const path = `/api/t/${encodeURIComponent(table)}/${encodeURIComponent(id)}`
            return read<Item<N, I>>(path, [], query.include, query.signal)
        },

        call(
            name: PublicFunction,
            init: { body?: unknown; signal?: AbortSignal } = {}
        ): Promise<Response> {
            const request: RequestInit = { method: 'POST', signal: init.signal }
            if (init.body !== undefined) {
                request.headers = { 'Content-Type': 'application/json' }
                request.body = JSON.stringify(init.body)
            }
            return send(`/api/rpc/${encodeURIComponent(name)}`, request)
        }
    }
}
