// The tree of the APIs, built from what the server answers: the APIs, their versions, the tables
// each serves, those served nowhere, and what asks for attention.
import { MAIN_API, type Api, type Operation, type VersionTable } from '@/api/apis'
import type { Schema } from '@/api/schema'
import { accessOfTable, type Access } from '@/components/access'
import { usedRecently } from './apiTexts'

export const WARNINGS = ['deprecatedUsed', 'neverUsed', 'unreadable'] as const

export type Warning = (typeof WARNINGS)[number]

export interface TreeTable {
    id: string
    // The real name, and the one served.
    table: string
    name: string
    allows: readonly Operation[]
    access: Access
    apiOff: boolean
    warnings: Warning[]
}

export interface TreeVersion {
    id: string
    name: string
    current: boolean
    on: boolean
    deprecated: boolean
    lastUsedAt: string | null
    tables: TreeTable[]
    warnings: Warning[]
}

export interface TreeApi {
    id: string
    name: string
    lastUsedAt: string | null
    versions: TreeVersion[]
    warnings: Warning[]
}

export interface UnservedTable {
    id: string
    table: string
    access: Access
    apiOff: boolean
}

// What is counted at the top: `first` is the node it leads to, `open` those to unfold to show it.
export interface Attention {
    warning: Warning
    count: number
    first: string
    open: string[]
}

export interface ApiTree {
    apis: TreeApi[]
    unserved: UnservedTable[]
    attention: Attention[]
}

// A version that does not allow reading a table is one nobody reads it through.
const servedOf = (schema: Schema, parent: string, served: VersionTable): TreeTable => {
    const found = schema.tables[served.table]
    const reads = served.allows.includes('read')
    const access = found && reads ? accessOfTable(found) : 'closed'
    return {
        id: `${parent}/${served.name}`,
        table: served.table,
        name: served.name,
        allows: served.allows,
        access,
        apiOff: !found?.api,
        // One that only takes records, as a form does, is not meant to be read.
        warnings: reads && access === 'closed' ? ['unreadable'] : []
    }
}

const latest = (uses: (string | null)[]): string | null =>
    uses.reduce<string | null>(
        (found, use) => (use && (!found || Date.parse(use) > Date.parse(found)) ? use : found),
        null
    )

// The current one first, then the former ones, the latest first.
const contentsOf = (api: Api) => [
    {
        name: api.current,
        current: true,
        on: true,
        deprecated: false,
        lastUsedAt: api.current_used_at,
        tables: api.tables
    },
    ...[...api.versions].reverse().map((version) => ({
        name: version.name,
        current: false,
        on: version.on,
        deprecated: version.deprecated_at !== null,
        lastUsedAt: version.last_used_at,
        tables: version.tables
    }))
]

const apiOf = (schema: Schema, api: Api, now: number): TreeApi => {
    const contents = contentsOf(api)
    const lastUsedAt = latest(contents.map((one) => one.lastUsedAt))
    // A named API never used says it once, for all its versions.
    const unused = api.name !== MAIN_API && !lastUsedAt
    const versions = contents.map((content): TreeVersion => {
        const id = `version:${api.name}/${content.name}`
        const warnings: Warning[] = []
        if (content.deprecated && usedRecently(content.lastUsedAt, now))
            warnings.push('deprecatedUsed')
        // The main API is also called without a version, which is counted as no use of the current one.
        const uncounted = api.name === MAIN_API && content.current
        if (!unused && !uncounted && !content.lastUsedAt) warnings.push('neverUsed')
        const tables = content.tables.map((one) => servedOf(schema, id, one))
        return { ...content, id, tables, warnings }
    })
    return {
        id: `api:${api.name}`,
        name: api.name,
        lastUsedAt,
        versions,
        warnings: unused ? ['neverUsed'] : []
    }
}

const unservedOf = (schema: Schema, apis: Api[]): UnservedTable[] => {
    const served = new Set(
        apis.flatMap((api) => contentsOf(api).flatMap((one) => one.tables.map((t) => t.table)))
    )
    return Object.entries(schema.tables)
        .filter(([name]) => !served.has(name))
        .sort(([a], [b]) => a.localeCompare(b))
        .map(([name, found]) => ({
            id: `unserved:${name}`,
            table: name,
            access: accessOfTable(found),
            apiOff: !found.api
        }))
}

interface Flagged {
    warning: Warning
    // What is counted once, however many times it is said.
    counted: string
    node: string
    open: string[]
}

// In the order of the tree.
const flaggedOf = (apis: TreeApi[]): Flagged[] =>
    apis.flatMap((api) => [
        ...api.warnings.map((warning) => ({ warning, counted: api.id, node: api.id, open: [] })),
        ...api.versions.flatMap((version) => [
            ...version.warnings.map((warning) => ({
                warning,
                counted: version.id,
                node: version.id,
                open: [api.id]
            })),
            ...version.tables.flatMap((table) =>
                table.warnings.map((warning) => ({
                    warning,
                    counted: table.table,
                    node: table.id,
                    open: [api.id, version.id]
                }))
            )
        ])
    ])

const attentionOf = (apis: TreeApi[]): Attention[] => {
    const flagged = flaggedOf(apis)
    return WARNINGS.flatMap((warning) => {
        const found = flagged.filter((one) => one.warning === warning)
        const [first] = found
        if (!first) return []
        const count = new Set(found.map((one) => one.counted)).size
        return [{ warning, count, first: first.node, open: first.open }]
    })
}

// `apis` come the main one first, as the server lists them.
export const buildApiTree = (schema: Schema, apis: Api[], now = Date.now()): ApiTree => {
    const built = apis.map((api) => apiOf(schema, api, now))
    return { apis: built, unserved: unservedOf(schema, apis), attention: attentionOf(built) }
}
