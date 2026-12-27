import type { TableDescription, TableDefinition } from '@/api/schema'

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
