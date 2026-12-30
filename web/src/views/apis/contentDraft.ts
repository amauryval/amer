// What a version serves, as it is edited: every field of its tables, served or not.
import type { FieldType, Schema, Shape } from '@/api/schema'
import {
    OPERATIONS,
    type Api,
    type Operation,
    type VersionContent,
    type VersionTable
} from '@/api/apis'
import { t } from '@/i18n/text'

export interface ServedFieldDraft {
    // The real name.
    field: string
    type: FieldType
    shape?: Shape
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
    allows: Operation[]
    fields: ServedFieldDraft[]
}

export interface ContentDraft {
    // The name of the API, typed while it is new.
    api: string
    // '' for the current version of a named API, or a new one.
    version: string
    isNew: boolean
    on: boolean
    deprecated: boolean
    tables: ServedTableDraft[]
}

// A version of an API as it is in place.
export interface Saved extends VersionContent {
    last_used_at: string | null
}

export const savedOf = (api: Api, version: string): Saved | undefined => {
    if (!version) {
        const { tables, current_used_at: last_used_at } = api
        return { on: true, deprecated: false, tables, last_used_at }
    }
    const found = api.versions.find((one) => one.name === version)
    if (!found) return undefined
    const { on, tables, last_used_at, deprecated_at } = found
    return { on, deprecated: !!deprecated_at, tables, last_used_at }
}

// Without `served`, a table added: all its fields under their own names, read alone.
export const tableDraft = (
    schema: Schema,
    table: string,
    served?: VersionTable
): ServedTableDraft => ({
    table,
    name: served?.name ?? table,
    closed: !schema.tables[table]?.api,
    allows: served ? OPERATIONS.filter((one) => served.allows.includes(one)) : ['read'],
    // A column of another kind is no part of the API.
    fields: (schema.tables[table]?.fields ?? [])
        .filter(({ type }) => type !== '')
        .map(({ name: field, type, shape, required, default: fallback }) => {
            const given = served?.fields.find((one) => one.field === field)
            return {
                field,
                type,
                shape,
                needed: !!required && fallback === undefined,
                served: !served || !!given,
                name: given?.name ?? field
            }
        })
})

export const contentDraft = (
    schema: Schema,
    api: string,
    version: string,
    { on, deprecated, tables }: VersionContent
): ContentDraft => ({
    api,
    version,
    isNew: false,
    on,
    deprecated,
    tables: tables.map((served) => tableDraft(schema, served.table, served))
})

export const newDraft = (): ContentDraft => ({
    api: '',
    version: '',
    isNew: true,
    on: true,
    deprecated: false,
    tables: []
})

export const contentOf = ({ on, deprecated, tables }: ContentDraft): VersionContent => ({
    on,
    deprecated,
    tables: tables.map(({ name, table, allows, fields }) => ({
        name,
        table,
        allows,
        fields: fields
            .filter((one) => one.served)
            .map((one) => ({ name: one.name, field: one.field }))
    }))
})

export const fingerprint = (draft: ContentDraft): string =>
    JSON.stringify([draft.api, contentOf(draft)])

// The tables whose operations are no longer those in place, by their real names.
export const changedAllows = (before: VersionTable[], after: VersionTable[]) =>
    Object.fromEntries(
        after
            .filter(({ table, allows }) => {
                const was = before.find((one) => one.table === table)?.allows ?? []
                return was.length !== allows.length || allows.some((one) => !was.includes(one))
            })
            .map(({ table, allows }) => [table, allows])
    )

const tableLosses = (before: VersionTable, after: VersionTable | undefined): string[] => {
    if (!after) return [t('apis.lostTable', { name: before.name })]
    const renamed =
        after.name === before.name
            ? []
            : [t('apis.renamedTable', { from: before.name, to: after.name })]
    const fields = before.fields.flatMap(({ name, field }) => {
        const now = after.fields.find((one) => one.field === field)
        const table = before.name
        if (!now) return [t('apis.lostField', { name, table })]
        if (now.name === name) return []
        return [t('apis.renamedField', { from: name, to: now.name, table })]
    })
    const operations = before.allows
        .filter((one) => !after.allows.includes(one))
        .map((one) =>
            t('apis.lostOperation', { operation: t(`apis.operation.${one}`), table: before.name })
        )
    return [...renamed, ...operations, ...fields]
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
