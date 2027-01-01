// Every address a version of an API answers to, those it allows alone.
import type { Operation, VersionTable } from '@/api/apis'
import { holdsFiles, type Schema } from '@/api/schema'

// What a list gives besides the records: the files, their address in it, and the records linked.
export interface Included {
    action: 'apis.doListFiles' | 'apis.doListLinked' | 'apis.doListAll'
    // The names the version gives the fields.
    names: string[]
}

export interface Addressed {
    table: string
    name: string
    allows: readonly Operation[]
    include?: Included
    // The names the version gives the geometry fields, their tiles being read as the list is.
    geometries: string[]
}

const geometriesOf = (schema: Schema, { table, fields }: VersionTable): string[] =>
    (schema.tables[table]?.fields ?? []).flatMap((field) => {
        const name = fields.find((one) => one.field === field.name)?.name
        return name && field.type === 'geometry' ? [name] : []
    })

// `readable` holds the real names of the tables the same version can read.
const includedOf = (
    schema: Schema,
    { table, fields }: VersionTable,
    readable: Set<string>
): Included | undefined => {
    const found = (schema.tables[table]?.fields ?? []).flatMap((field) => {
        const name = fields.find((one) => one.field === field.name)?.name
        const files = holdsFiles(field.type)
        const linked =
            (field.type === 'relation' || field.type === 'relations') &&
            readable.has(field.table ?? '')
        return name && (files || linked) ? [{ name, files }] : []
    })
    if (found.length === 0) return undefined
    const files = found.some((one) => one.files)
    const linked = found.some((one) => !one.files)
    const action =
        files && linked ? 'apis.doListAll' : files ? 'apis.doListFiles' : 'apis.doListLinked'
    return { action, names: found.map((one) => one.name) }
}

// The tables of a version that answer: one whose API is off answers as absent.
export const addressed = (schema: Schema, tables: VersionTable[]): Addressed[] => {
    const served = tables.filter(({ table }) => schema.tables[table]?.api)
    const readable = new Set(
        served.filter(({ allows }) => allows.includes('read')).map(({ table }) => table)
    )
    return served.map((one) => ({
        table: one.table,
        name: one.name,
        allows: one.allows,
        include: readable.has(one.table) ? includedOf(schema, one, readable) : undefined,
        geometries: geometriesOf(schema, one)
    }))
}

export const METHODS = { read: 'GET', create: 'POST', update: 'PATCH', delete: 'DELETE' } as const

const CALLS = [
    { operation: 'read', record: false },
    { operation: 'read', record: true },
    { operation: 'create', record: false },
    { operation: 'update', record: true },
    { operation: 'delete', record: true }
] as const

export interface Line {
    // One control per operation. The list also controls all other GET calls.
    control?: Operation
    method: (typeof METHODS)[Operation]
    action?: Included['action'] | 'apis.doTiles'
    address: string
}

// `root` is the address of the version, the prefix included.
export const tableLines = (
    root: string,
    { name, allows, include, geometries }: Addressed,
    editable = false
): Line[] => {
    const table = `${root}/table/${encodeURIComponent(name)}`
    const lines: Line[] = CALLS.flatMap(({ operation, record }) => {
        const control = operation === 'read' && record ? undefined : operation
        if (!allows.includes(operation) && !(editable && control)) return []
        return [
            {
                control,
                method: METHODS[operation],
                address: record ? `${table}/{id}` : table
            }
        ]
    })
    // Right after the list, the first line of a table that is read.
    if (include && allows.includes('read')) {
        const names = include.names.map(encodeURIComponent).join(',')
        const address = `${table}?include=${names}`
        lines.splice(1, 0, { method: METHODS.read, action: include.action, address })
    }
    if (allows.includes('read')) {
        for (const field of geometries) {
            const address = `${table}/tiles/${encodeURIComponent(field)}`
            lines.push({ method: METHODS.read, action: 'apis.doTiles', address })
        }
    }
    return lines
}

export const writes = (tables: Addressed[]): boolean =>
    tables.some(({ allows }) => allows.some((one) => one !== 'read'))

export const followable = (tables: Addressed[]): boolean =>
    tables.some(({ allows }) => allows.includes('read'))

export const batchAddress = (root: string) => `${root}/batch`

export const openapiAddress = (root: string) => `${root}/openapi.json`
