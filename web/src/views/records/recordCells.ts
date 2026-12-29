// The columns of the grid and, by its kind, what each of their cells shows.
import { FILES_TABLE, readFile, type AmerFile } from '@/api/files'
import type { Included, RecordData } from '@/api/records'
import type { FieldDefinition, Schema, TableDefinition } from '@/api/schema'
import { formatNumber } from '@/i18n/formats'
import { fileLabel, labelField, readableText, relationLabel, servedFields } from './recordText'
import { draftValue } from './recordValues'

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

const DIGITS = /^(-?)(\d+)(?:\.(\d+))?$/

// The digits as they are, never rounded, with the separators of the catalog's numbers.
export const exactText = (text: string): string => {
    const [, sign, whole, decimals] = DIGITS.exec(text) ?? []
    if (whole === undefined) return text
    const group = formatNumber(1000).charAt(1)
    const comma = formatNumber(0.5, 'decimal').charAt(1)
    const grouped = whole.replace(/\B(?=(\d{3})+$)/g, group)
    return `${sign}${grouped}${decimals === undefined ? '' : `${comma}${decimals}`}`
}

const heldFile = (id: string, included: Included): HeldFile => {
    const record = included[FILES_TABLE]?.[id]
    return { id, name: fileLabel(id, included), file: record ? readFile(record) : null }
}

export const cellOf = (
    schema: Schema,
    field: FieldDefinition,
    record: RecordData,
    included: Included
): Cell => {
    const value = draftValue(field, record[field.name])
    const texts = [value].flat().filter((text) => text !== '')
    const [first] = texts
    if (first === undefined) return { kind: 'empty' }
    const { type } = field
    if (type === 'boolean') return { kind: 'boolean', value: first === 'true' }
    if (type === 'relation' || type === 'relations') {
        const target = field.table ?? ''
        const names = texts.map((id) => relationLabel(schema, target, id, included))
        return { kind: 'relation', names }
    }
    if (type === 'file' || type === 'files') {
        return { kind: 'files', files: texts.map((id) => heldFile(id, included)) }
    }
    if (isNumeric(field)) return { kind: 'number', text: exactText(first) }
    if (type === 'date' || type === 'instant') {
        return { kind: 'date', text: readableText(schema, field, value, included) }
    }
    if (type === 'json') return { kind: 'json', text: first }
    return { kind: field.values ? 'choice' : 'text', text: first }
}
