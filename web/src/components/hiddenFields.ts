import type { TableDescription, TableDefinition } from '@/api/schema'

export interface Revocation {
    role: string
    removed: boolean
}

// The rights of the roles the API gives now and would not give any more.
export const revokedRights = (
    before: TableDescription | undefined,
    after: TableDefinition | null
): Revocation[] => {
    if (!before?.api) return []
    const kept = Object.entries(after?.api ? after.roles : {})
    return Object.entries(before.roles).flatMap(([role, right]) => {
        const [, now] = kept.find(([name]) => name.toLowerCase() === role.toLowerCase()) ?? []
        if (now === right || now === 'write') return []
        return [{ role, removed: now === undefined }]
    })
}

// The public fields the API gives now and would not give any more.
export const hiddenFields = (
    before: TableDescription | undefined,
    after: TableDefinition | null,
    renamed: string[] = []
): string[] => {
    if (!before?.api || !before.public) return []
    const kept = after?.api ? (after.public?.fields ?? []) : []
    return before.public.fields.filter((field) => renamed.includes(field) || !kept.includes(field))
}
