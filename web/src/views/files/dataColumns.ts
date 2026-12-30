// The columns of a data file as typed fields, and its rows as those of the grid.
import type { FileColumn } from '@/api/dataFiles'
import type { RecordData } from '@/api/records'
import type { FieldDefinition, TableDefinition } from '@/api/schema'
import { t } from '@/i18n/text'
import { isSortable } from '@/views/records/recordAddress'
import { isNumeric, plainCell, type Cell } from '@/views/records/recordCells'
import { operatorsOf } from '@/views/records/recordConditions'
import { SIZES, type RecordColumn } from '@/views/records/recordGrid'
import { draftValue } from '@/views/records/recordValues'

// A row has no id: its rank in the page is its key.
export interface DataRow {
    id: string
    cells: Record<string, Cell>
}

export const fieldsOf = (columns: FileColumn[]): FieldDefinition[] =>
    columns.map(({ name, type, srid }) => ({
        name,
        type,
        ...(typeof srid === 'number' && { srid })
    }))

// What the pieces shared with a table read of it.
export const definitionOf = (fields: FieldDefinition[]): TableDefinition => ({
    fields,
    indexes: [],
    api: false,
    public: null,
    roles: {},
    realtime: false
})

// A bracket cannot be written in the parameter of a filter.
export const filterFields = (fields: FieldDefinition[]): FieldDefinition[] =>
    fields.filter((field) => !/[[\]]/.test(field.name) && operatorsOf(field).length > 0)

// A sort lists its columns between commas, the descending ones after a dash: a name it cannot write
// is not sorted on.
export const sortNames = (fields: FieldDefinition[]): string[] =>
    fields
        .filter(isSortable)
        .map(({ name }) => name)
        .filter((name) => name !== '' && !name.includes(',') && !name.startsWith('-'))

export const titleOf = (name: string) => name || t('data.unnamed')

export const dataColumns = (fields: FieldDefinition[]): RecordColumn[] => {
    const sortable = sortNames(fields)
    return fields.map((field) => ({
        id: field.name,
        label: titleOf(field.name),
        size: SIZES[field.type],
        type: field.type,
        ident: field.name !== '',
        numeric: isNumeric(field),
        sortable: sortable.includes(field.name)
    }))
}

// Own properties alone: a column may be named `constructor` or `__proto__`.
export const valueOf = (record: RecordData, name: string): unknown =>
    Object.hasOwn(record, name) ? record[name] : undefined

export const dataRows = (fields: FieldDefinition[], items: RecordData[]): DataRow[] =>
    items.map((record, rank) => ({
        id: String(rank),
        cells: Object.fromEntries(
            fields.map((field) => [
                field.name,
                plainCell(field, draftValue(field, valueOf(record, field.name)))
            ])
        )
    }))
