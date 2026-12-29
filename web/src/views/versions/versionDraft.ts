// A version as it is edited: every field of its tables, served or not.
import type { FieldType, Schema } from '@/api/schema'
import type { ApiVersion, VersionContent, VersionTable } from '@/api/versions'
import { t } from '@/i18n/text'

export interface ServedFieldDraft {
    // The real name.
    field: string
    type: FieldType
    // Required and without a default: a create needs it.
    needed: boolean
    served: boolean
    // The name the version gives it.
    name: string
}

export interface ServedTableDraft {
    table: string
    name: string
    // Its API is off: it answers as absent.
    closed: boolean
    fields: ServedFieldDraft[]
}

export interface VersionDraft {
    name: string
    on: boolean
    deprecated: boolean
    tables: ServedTableDraft[]
}

// Without `served`, a table added: all its fields, under their own names.
export const tableDraft = (
    schema: Schema,
    table: string,
    served?: VersionTable
): ServedTableDraft => ({
    table,
    name: served?.name ?? table,
    closed: !schema.tables[table]?.api,
    // A column of another kind is no part of the API.
    fields: (schema.tables[table]?.fields ?? [])
        .filter(({ type }) => type !== '')
        .map(({ name: field, type, required, default: fallback }) => {
            const given = served?.fields.find((one) => one.field === field)
            return {
                field,
                type,
                needed: !!required && fallback === undefined,
                served: !served || !!given,
                name: given?.name ?? field
            }
        })
})

export const versionDraft = (schema: Schema, version: ApiVersion): VersionDraft => ({
    name: version.name,
    on: version.on,
    deprecated: !!version.deprecated_at,
    tables: version.tables.map((served) => tableDraft(schema, served.table, served))
})

export const contentOf = ({ on, deprecated, tables }: VersionDraft): VersionContent => ({
    on,
    deprecated,
    tables: tables.map(({ name, table, fields }) => ({
        name,
        table,
        fields: fields
            .filter((one) => one.served)
            .map((one) => ({ name: one.name, field: one.field }))
    }))
})

export const fingerprint = (draft: VersionDraft): string => JSON.stringify(contentOf(draft))

const tableLosses = (before: VersionTable, after: VersionTable | undefined): string[] => {
    if (!after) return [t('versions.lostTable', { name: before.name })]
    const renamed =
        after.name === before.name
            ? []
            : [t('versions.renamedTable', { from: before.name, to: after.name })]
    const fields = before.fields.flatMap(({ name, field }) => {
        const now = after.fields.find((one) => one.field === field)
        const table = before.name
        if (!now) return [t('versions.lostField', { name, table })]
        if (now.name === name) return []
        return [t('versions.renamedField', { from: name, to: now.name, table })]
    })
    return [...renamed, ...fields]
}

// What a reader of the version loses: nothing when things are only added.
export const lossesOf = (
    before: Pick<VersionContent, 'tables'>,
    after: Pick<VersionContent, 'tables'>
): string[] =>
    before.tables.flatMap((table) =>
        tableLosses(
            table,
            after.tables.find((one) => one.table === table.table)
        )
    )
