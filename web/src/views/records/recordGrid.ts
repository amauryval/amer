// The columns and the rows of the grid, from a page of records.
import type { LocationQuery, RouteLocationRaw } from 'vue-router'
import { idOf, type Included, type RecordData } from '@/api/records'
import type { FieldDefinition, FieldType, Schema, Shape, TableDefinition } from '@/api/schema'
import { isChoiceList } from '@/components/fieldKinds'
import type { DataColumn, Sorted } from '@/components/table/types'
import { t } from '@/i18n/text'
import { isSortable, sortKeys } from './recordAddress'
import { cellOf, CREATED_AT, gridFields, isNumeric, type Cell } from './recordCells'
import { labelField, labelOf } from './recordText'

export interface RecordColumn extends DataColumn {
    type: FieldType
    choices?: boolean
    shape?: Shape
    // The title is a name the machine reads.
    ident: boolean
}

export interface Row {
    id: string
    label: string
    // The label is the id, no field naming the record.
    unnamed: boolean
    to: RouteLocationRaw
    cells: Record<string, Cell>
}

const SIZES: Record<FieldType, number> = {
    text: 220,
    integer: 120,
    decimal: 120,
    boolean: 120,
    date: 130,
    instant: 170,
    json: 220,
    geometry: 180,
    relation: 170,
    relations: 240,
    file: 180,
    files: 200,
    '': 160
}

const LABEL_SIZE = 190

const columnOf = (field: FieldDefinition): RecordColumn => ({
    id: field.name,
    label: field === CREATED_AT ? t('records.createdAt') : field.name,
    size: SIZES[field.type],
    type: field.type,
    choices: isChoiceList(field),
    shape: field.shape,
    ident: field !== CREATED_AT,
    numeric: isNumeric(field),
    sortable: isSortable(field)
})

const sortedBy = (table: TableDefinition | undefined, query: LocationQuery): Sorted | undefined => {
    const [key] = sortKeys(query, table)
    if (key === undefined) return undefined
    return key.startsWith('-')
        ? { id: key.slice(1), direction: 'descending' }
        : { id: key, direction: 'ascending' }
}

// The first column names the record: by its field, or by its id when it has none.
export const gridColumns = (table: TableDefinition | undefined, query: LocationQuery) => {
    const ordered = gridFields(table)
    const named = labelField(table) !== undefined
    const fields = named ? ordered.slice(1) : ordered
    const unnamed: RecordColumn = {
        id: 'id',
        label: t('records.id'),
        size: LABEL_SIZE,
        type: 'text',
        ident: false
    }
    const [first] = ordered
    const label = named && first ? { ...columnOf(first), size: LABEL_SIZE } : unnamed
    return { columns: [label, ...fields.map(columnOf)], fields, sorted: sortedBy(table, query) }
}

export const gridRow = (
    schema: Schema,
    table: string,
    fields: FieldDefinition[],
    record: RecordData,
    included: Included,
    to: (id: string) => RouteLocationRaw
): Row => {
    const id = idOf(record)
    const label = labelOf(schema.tables[table], record)
    return {
        id,
        label,
        unnamed: label === id,
        to: to(id),
        cells: Object.fromEntries(
            fields.map((field) => [field.name, cellOf(schema, field, record, included)])
        )
    }
}
