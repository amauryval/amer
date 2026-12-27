// What a record and its values read as.
import { idOf, type Included, type RecordData } from '@/api/records'
import type { FieldDefinition, Schema, TableDefinition } from '@/api/schema'
import { formatDate } from '@/i18n/formats'
import { t } from '@/i18n/text'
import { draftValue, type DraftValue } from './recordValues'

// A column of another kind is not in the API.
export const servedFields = (table: TableDefinition | undefined): FieldDefinition[] =>
    table?.fields.filter((field) => field.type !== '') ?? []

export const relationNames = (table: TableDefinition | undefined): string[] =>
    servedFields(table)
        .filter((field) => field.type === 'relation' || field.type === 'relations')
        .map((field) => field.name)

export const labelField = (table: TableDefinition | undefined): string | undefined =>
    table?.fields.find((field) => field.type === 'text')?.name

export const labelOf = (table: TableDefinition | undefined, record: RecordData): string => {
    const name = labelField(table)
    const label = name === undefined ? undefined : record[name]
    return typeof label === 'string' && label !== '' ? label : idOf(record)
}

export const relationLabel = (
    schema: Schema,
    table: string,
    id: string,
    included: Included
): string => {
    const record = included[table]?.[id]
    return record ? labelOf(schema.tables[table], record) : id
}

// A value as typed or read, in words; '' when empty.
export const readableText = (
    schema: Schema,
    field: FieldDefinition,
    value: DraftValue,
    included: Included
): string => {
    const texts = Array.isArray(value) ? value : [value]
    if (field.type === 'relation' || field.type === 'relations') {
        return texts
            .filter((id) => id !== '')
            .map((id) => relationLabel(schema, field.table ?? '', id, included))
            .join(', ')
    }
    const text = texts.join(', ')
    if (text === '') return ''
    if (field.type === 'boolean') return t(text === 'true' ? 'value.yes' : 'value.no')
    if (field.type === 'instant') return formatDate(text)
    return field.type === 'date' ? formatDate(text, 'dayUtc') : text
}

export const cellText = (
    schema: Schema,
    field: FieldDefinition,
    record: RecordData,
    included: Included
): string => readableText(schema, field, draftValue(field, record[field.name]), included)
