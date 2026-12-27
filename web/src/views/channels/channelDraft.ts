// What is served of a table, as it is typed, and the rules it gives.
import type { Problem } from '@/api/problems'
import type {
    FieldDefinition,
    FieldType,
    PublicDefinition,
    TableDefinition,
    TableDescription
} from '@/api/schema'
import { parseValue, toText } from '@/components/fieldValues'

export interface FilterRow {
    key: number
    field: string
    text: string
    // The value read, sent back as it was while its text is left.
    saved?: { field: string; value: unknown }
}

export interface ChannelDraft {
    name: string
    table: TableDescription
    api: boolean
    publicRead: boolean
    fields: string[]
    where: FilterRow[]
}

// The types the engine filters and sorts on by equality.
const COMPARABLE: readonly FieldType[] = [
    'text',
    'integer',
    'decimal',
    'boolean',
    'date',
    'instant',
    'relation'
]

// The columns of every record a definition may name public; the id always goes out.
const SYSTEM_FIELDS = ['created_at', 'updated_at', '_version']

export const publicChoices = (table: TableDefinition): string[] => [
    ...table.fields.filter((field) => field.type !== '').map((field) => field.name),
    ...SYSTEM_FIELDS
]

export const filterableFields = (table: TableDefinition): FieldDefinition[] =>
    table.fields.filter((field) => COMPARABLE.includes(field.type))

export const sortableField = (table: TableDefinition): string | undefined => {
    const comparable = [...filterableFields(table).map((field) => field.name), ...SYSTEM_FIELDS]
    return table.public?.fields.find((name) => comparable.includes(name))
}

export const typeOf = (table: TableDefinition, name: string): FieldType =>
    table.fields.find((field) => field.name === name)?.type ?? 'text'

let lastKey = 0
export const filterRow = (field: string): FilterRow => ({ key: ++lastKey, field, text: '' })

export const channelDraft = (name: string, table: TableDescription): ChannelDraft => ({
    name,
    table,
    api: table.api,
    publicRead: table.public !== null,
    fields: [...(table.public?.fields ?? [])],
    where: Object.entries(table.public?.where ?? {}).map(([field, value]) => ({
        ...filterRow(field),
        text: toText(typeOf(table, field), value),
        saved: { field, value }
    }))
})

export interface BuiltRules {
    rules: PublicDefinition
    problems: Problem[]
}

const rowValue = (table: TableDefinition, row: FilterRow) => {
    const type = typeOf(table, row.field)
    const { saved } = row
    if (saved?.field === row.field && row.text === toText(type, saved.value)) {
        return { value: saved.value }
    }
    const parsed = parseValue(type, row.text)
    if (!parsed.ok) return { code: 'type', params: { type } }
    return parsed.value === null ? { code: 'required', params: {} } : { value: parsed.value }
}

export const publicRules = ({ table, fields, where }: ChannelDraft): BuiltRules => {
    const before = table.public?.fields ?? []
    const added = publicChoices(table).filter((name) => !before.includes(name))
    const problems: Problem[] = []
    const values = where.flatMap((row) => {
        const built = rowValue(table, row)
        if ('value' in built) return [[row.field, built.value] as const]
        problems.push({ path: `public.where.${row.field}`, ...built })
        return []
    })
    return {
        rules: {
            fields: [...before, ...added].filter((name) => fields.includes(name)),
            where: Object.fromEntries(values)
        },
        problems
    }
}

export const channelDefinition = (draft: ChannelDraft) => {
    const built = draft.publicRead ? publicRules(draft) : null
    const { fields, indexes } = draft.table
    const definition: TableDefinition = {
        fields,
        indexes,
        api: draft.api,
        public: built?.rules ?? null
    }
    return { definition, problems: built?.problems ?? [] }
}

export const channelFingerprint = (draft: ChannelDraft): string => {
    const { definition, problems } = channelDefinition(draft)
    return JSON.stringify([draft.name, definition.api, definition.public, problems.length])
}

export interface ChannelPlaced {
    fields: Map<string, Problem[]>
    where: Map<string, Problem[]>
    other: Problem[]
}

export const nothingPlaced = (): ChannelPlaced => ({
    fields: new Map(),
    where: new Map(),
    other: []
})

const add = (map: Map<string, Problem[]>, name: string, problem: Problem) =>
    map.set(name, [...(map.get(name) ?? []), problem])

export const placeProblems = (problems: Problem[], draft: ChannelDraft): ChannelPlaced => {
    const placed = nothingPlaced()
    const choices = publicChoices(draft.table)
    for (const problem of problems) {
        const [, part, name = ''] = /^public\.(fields|where)\.(.+)$/.exec(problem.path) ?? []
        // Shown beside its cause: its message is not the one telling to change the filter first.
        if (part === 'where' && draft.where.some((row) => row.field === name)) {
            add(placed.where, name, { ...problem, path: '' })
        } else if (part === 'fields' && choices.includes(name)) {
            add(placed.fields, name, problem)
        } else placed.other.push(problem)
    }
    return placed
}
