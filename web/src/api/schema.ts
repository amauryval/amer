import { getJson, sendJson } from './http'
import { readProblems, type Problem } from './problems'

export const FIELD_TYPES = [
    'text',
    'integer',
    'decimal',
    'boolean',
    'date',
    'instant',
    'json',
    'geometry',
    'relation',
    'relations',
    'file',
    'files'
] as const

// '' is a column of another kind, shown and left as it is.
export type FieldType = (typeof FIELD_TYPES)[number] | ''

// A list holds several ids, in order.
export const isList = (type: FieldType): boolean => type === 'relations' || type === 'files'

export const holdsFiles = (type: FieldType): boolean => type === 'file' || type === 'files'

// What a geometry holds, under the names of GeoJSON.
export const SHAPES = ['point', 'linestring', 'polygon', 'geometrycollection'] as const

export type Shape = (typeof SHAPES)[number]

// The GeoJSON types each shape takes: the simple one, then the multiple one when there is one.
export const GEOJSON_TYPES: Record<Shape, readonly string[]> = {
    point: ['Point', 'MultiPoint'],
    linestring: ['LineString', 'MultiLineString'],
    polygon: ['Polygon', 'MultiPolygon'],
    geometrycollection: ['GeometryCollection']
}

export const ON_DELETE_CHOICES = ['refuse', 'cascade', 'empty'] as const

export type OnDelete = (typeof ON_DELETE_CHOICES)[number]

export interface FieldDefinition {
    name: string
    was?: string
    type: FieldType
    required?: boolean
    unique?: boolean
    default?: unknown
    pattern?: string
    min?: unknown
    max?: unknown
    values?: unknown[]
    table?: string
    on_delete?: OnDelete
    // The kinds of files a file field takes; any content and no link without it.
    accept?: string[]
    shape?: Shape
    // The EPSG code of the coordinates of a geometry.
    srid?: number
}

export interface IndexDefinition {
    fields: string[]
    unique?: boolean
}

export interface PublicDefinition {
    fields: string[]
    where: Record<string, unknown>
}

export type RoleRight = 'read' | 'write'

export interface TableDefinition {
    fields: FieldDefinition[]
    indexes: IndexDefinition[]
    api: boolean
    public: PublicDefinition | null
    roles: Record<string, RoleRight>
    realtime: boolean
}

export interface TableDescription extends TableDefinition {
    records: number
    component: string
}

export interface FunctionAccess {
    public: boolean
    users: boolean
    roles: string[]
}

export interface FunctionDescription extends FunctionAccess {
    description?: string
    method?: string
    path?: string
    missing?: boolean
}

export interface Schema {
    version: number
    tables: Record<string, TableDescription>
    functions: Record<string, FunctionDescription>
}

export interface SchemaPlan {
    changes: boolean
    lost: Record<string, number>
    problems: Problem[]
}

const tableUrl = (name: string) => `/api/schema/tables/${encodeURIComponent(name)}`

// `was` is the former name of a table renamed.
const tableBody = (
    version: number,
    { fields, indexes, api, public: rules, roles, realtime }: TableDefinition,
    was?: string
) => ({
    version,
    ...(was && { was }),
    fields,
    indexes,
    api,
    public: rules,
    roles,
    realtime
})

const planned = (plan: SchemaPlan): SchemaPlan => ({
    ...plan,
    problems: readProblems(plan.problems)
})

export const getSchema = (signal?: AbortSignal): Promise<Schema> => getJson('/api/schema', signal)

export const planTable = async (
    name: string,
    version: number,
    definition: TableDefinition,
    was?: string
) =>
    planned(
        await sendJson<SchemaPlan>(
            'PUT',
            `${tableUrl(name)}?dry_run=true`,
            tableBody(version, definition, was)
        )
    )

export const saveTable = (
    name: string,
    version: number,
    definition: TableDefinition,
    was?: string
) => sendJson<{ version: number }>('PUT', tableUrl(name), tableBody(version, definition, was))

export const planDrop = async (name: string, version: number) =>
    planned(
        await sendJson<SchemaPlan>('DELETE', `${tableUrl(name)}?version=${version}&dry_run=true`)
    )

export const dropTable = (name: string, version: number) =>
    sendJson<{ version: number }>('DELETE', `${tableUrl(name)}?version=${version}`)

// A visitor's first page, as GET /api/table/{table} answers it.
export interface VisitorPage {
    items: unknown[]
    next: string | null
}

export const previewVisitor = (name: string, rules: PublicDefinition) =>
    sendJson<VisitorPage>('POST', `${tableUrl(name)}/visitor`, { public: rules })

const functionUrl = (name: string) => `/api/schema/functions/${encodeURIComponent(name)}`

export const planFunction = async (name: string, version: number, access: FunctionAccess) =>
    planned(
        await sendJson<SchemaPlan>('PUT', `${functionUrl(name)}?dry_run=true`, {
            version,
            ...access
        })
    )

export const saveFunction = (name: string, version: number, access: FunctionAccess) =>
    sendJson<{ version: number }>('PUT', functionUrl(name), { version, ...access })
