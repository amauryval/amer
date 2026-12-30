// The columns of the grid and, by its kind, what each of their cells shows.
import { FILES_TABLE, readFile, type AmerFile } from '@/api/files'
import type { Included, RecordData } from '@/api/records'
import type { FieldDefinition, Schema, TableDefinition } from '@/api/schema'
import { exactText } from '@/i18n/formats'
import { geometryText } from './geometryText'
import { dateText, fileLabel, labelField, relationLabel, servedFields } from './recordText'
import { draftValue, type DraftValue } from './recordValues'

export interface HeldFile {
    id: string
    name: string
    file: AmerFile | null
}

export type Cell =
    | { kind: 'empty' }
    | { kind: 'boolean'; value: boolean }
    | { kind: 'number' | 'date' | 'text' | 'choice' | 'json'; text: string }
    | { kind: 'relation'; names: string[] }
    | { kind: 'files'; files: HeldFile[] }

export const CREATED_AT: FieldDefinition = { name: 'created_at', type: 'instant' }

// The field that names a record comes first, the date of creation last.
export const gridFields = (table: TableDefinition | undefined): FieldDefinition[] => {
    const fields = servedFields(table)
    const label = labelField(table)
    return [
        ...fields.filter(({ name }) => name === label),
        ...fields.filter(({ name }) => name !== label),
        CREATED_AT
    ]
}

export const isNumeric = ({ type }: FieldDefinition) => type === 'integer' || type === 'decimal'

const heldFile = (id: string, included: Included): HeldFile => {
    const record = included[FILES_TABLE]?.[id]
    return { id, name: fileLabel(id, included), file: record ? readFile(record) : null }
}

const textsOf = (value: DraftValue) => [value].flat().filter((text) => text !== '')

// What a value pointing at nothing shows, of a record or of any typed column.
export const plainCell = (field: FieldDefinition, value: DraftValue): Cell => {
    const [first] = textsOf(value)
    if (first === undefined) return { kind: 'empty' }
    const { type } = field
    if (type === 'boolean') return { kind: 'boolean', value: first === 'true' }
    if (isNumeric(field)) return { kind: 'number', text: exactText(first) }
    if (type === 'date' || type === 'instant') return { kind: 'date', text: dateText(type, first) }
    if (type === 'json') return { kind: 'json', text: first }
    if (type === 'geometry') return { kind: 'text', text: geometryText(first) }
    return { kind: field.values ? 'choice' : 'text', text: first }
}

export const cellOf = (
    schema: Schema,
    field: FieldDefinition,
    record: RecordData,
    included: Included
): Cell => {
    const value = draftValue(field, record[field.name])
    const texts = textsOf(value)
    if (texts.length === 0) return { kind: 'empty' }
    const { type } = field
    if (type === 'relation' || type === 'relations') {
        const target = field.table ?? ''
        const names = texts.map((id) => relationLabel(schema, target, id, included))
        return { kind: 'relation', names }
    }
    if (type === 'file' || type === 'files') {
        return { kind: 'files', files: texts.map((id) => heldFile(id, included)) }
    }
    return plainCell(field, value)
}
