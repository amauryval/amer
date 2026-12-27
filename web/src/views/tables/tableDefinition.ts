// The definition a table typed gives, its indexes and rules following the fields.
import type { Problem } from '@/api/problems'
import type { PublicDefinition, TableDefinition } from '@/api/schema'
import { NAME_PATTERN } from '@/i18n/text'
import type { TableDraft } from './draft'
import { fieldDefinition } from './fieldDefinition'

export interface BuiltTable {
    definition: TableDefinition
    problems: Problem[]
}

// The new name of each field of before that is still there.
const newNames = (draft: TableDraft) =>
    new Map(draft.fields.flatMap((f) => (f.original ? [[f.original.name, f.name]] : [])))

// A field deleted leaves the public fields, and never the publication filter by itself.
const publicDefinition = (draft: TableDraft, problems: Problem[]): PublicDefinition | null => {
    if (!draft.public) return null
    const names = newNames(draft)
    const fields = draft.public.fields.flatMap((name) => {
        if (!draft.formerNames.includes(name)) return [name]
        const renamed = names.get(name)
        return renamed === undefined ? [] : [renamed]
    })
    const where = Object.entries(draft.public.where).map(([name, value]) => {
        // Another field renamed to a deleted one's name would take its filter unnoticed.
        const deleted = draft.formerNames.includes(name) && !names.has(name)
        if (deleted && draft.fields.some((f) => f.original && f.name === name)) {
            problems.push({ path: `public.where.${name}`, code: 'unknown', params: {} })
        }
        return [names.get(name) ?? name, value]
    })
    return { fields, where: Object.fromEntries(where) }
}

export const tableDefinition = (draft: TableDraft): BuiltTable => {
    const built = draft.fields.map((field) => fieldDefinition(field, draft))
    const problems = built.flatMap((field) => field.problems)
    const nameOf = (column: number | string) =>
        typeof column === 'string'
            ? column
            : (draft.fields.find((field) => field.key === column)?.name ?? '')
    return {
        definition: {
            fields: built.map((field) => field.definition),
            indexes: draft.indexes.map(({ columns, unique }) => ({
                fields: columns.map(nameOf),
                ...(unique && { unique })
            })),
            api: draft.api,
            public: publicDefinition(draft, problems),
            roles: draft.roles,
            realtime: draft.realtime
        },
        problems
    }
}

// What two drafts must share for nothing to have changed.
export const fingerprint = (draft: TableDraft): string => {
    const { definition, problems } = tableDefinition(draft)
    return JSON.stringify([draft.name, definition, problems.length])
}

// A table is not created nor renamed under a name that would change another one, or no address.
export const nameProblems = (name: string, taken: string[]): Problem[] => {
    const problem = (code: string): Problem[] => [{ path: 'name', code, params: {} }]
    if (name === '') return problem('required')
    if (name === '.' || name === '..') {
        return [{ path: 'name', code: 'pattern', params: { pattern: NAME_PATTERN } }]
    }
    const lower = name.toLowerCase()
    return taken.some((other) => other.toLowerCase() === lower) ? problem('unique') : []
}
