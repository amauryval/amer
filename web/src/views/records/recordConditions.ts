// The conditions the records are filtered by: their fields, operators and values.
import type { FieldDefinition, FieldType, TableDefinition } from '@/api/schema'
import { parseValue } from '@/components/fieldValues'
import type { MessageKey } from '@/i18n/keys'
import { t } from '@/i18n/text'
import { localText, utcText } from './instantText'
import { servedFields } from './recordText'

export type Operator =
    | 'contains'
    | 'eq'
    | 'ne'
    | 'gt'
    | 'gte'
    | 'lt'
    | 'lte'
    | 'has'
    | 'empty'
    | 'filled'

export interface Condition {
    key: number
    field: string
    operator: Operator
    // What its input holds.
    text: string
    // What the address holds, null while the condition asks nothing.
    applied: string | null
    // Its text, or the value read from the address, cannot be read.
    wrong: boolean
}

// What the address says of the operators taking no value.
const EMPTINESS = { empty: 'true', filled: 'false' } as const

const NUMBERS: Operator[] = ['eq', 'ne', 'gt', 'gte', 'lt', 'lte', 'empty', 'filled']

// The first is the default; a list of files cannot be filtered on.
const OPERATORS: Record<FieldType, Operator[]> = {
    text: ['contains', 'eq', 'ne', 'empty', 'filled'],
    integer: NUMBERS,
    decimal: NUMBERS,
    boolean: ['eq', 'empty', 'filled'],
    date: ['gte', 'lt', 'eq', 'empty', 'filled'],
    instant: ['gte', 'lt', 'empty', 'filled'],
    json: ['empty', 'filled'],
    geometry: ['empty', 'filled'],
    relation: ['eq', 'ne', 'empty', 'filled'],
    relations: ['has'],
    file: ['empty', 'filled'],
    files: [],
    '': []
}

export const allowedValues = (field: FieldDefinition): unknown[] =>
    field.type === 'text' || field.type === 'integer' ? (field.values ?? []) : []

export const isValueless = (operator: Operator): operator is 'empty' | 'filled' =>
    operator === 'empty' || operator === 'filled'

export const operatorsOf = (field: FieldDefinition): Operator[] => {
    const offered: Operator[] =
        allowedValues(field).length > 0 ? ['eq', 'ne', 'empty', 'filled'] : OPERATORS[field.type]
    // A required field is never empty.
    return field.required ? offered.filter((operator) => !isValueless(operator)) : offered
}

const SYSTEM: (FieldDefinition & { titleKey: MessageKey })[] = [
    { name: 'created_at', type: 'instant', required: true, titleKey: 'records.createdAt' },
    { name: 'updated_at', type: 'instant', required: true, titleKey: 'records.updatedAt' },
    { name: 'id', type: 'text', required: true, titleKey: 'records.id' }
]

export const conditionFields = (table: TableDefinition | undefined): FieldDefinition[] =>
    [...servedFields(table), ...SYSTEM].filter((field) => operatorsOf(field).length > 0)

// Known by identity: a column of a file may bear the name of a system field.
export const fieldTitle = (field: FieldDefinition): string => {
    const system = SYSTEM.find((one) => one === field)
    return system ? t(system.titleKey) : field.name
}

export const operatorText = (field: FieldDefinition, operator: Operator): string => {
    const dated = field.type === 'date' || field.type === 'instant'
    if (dated && operator === 'gte') return t('filters.operators.from')
    if (dated && operator === 'lt') return t('filters.operators.before')
    return t(`filters.operators.${operator}`)
}

export const emptinessValue = (operator: Operator): string | null =>
    isValueless(operator) ? EMPTINESS[operator] : null

const DAY = /^\d{4}-\d{2}-\d{2}$/
const INSTANT = /^\d{4}-\d{2}-\d{2}(T\d{2}:\d{2}:\d{2}(\.\d+)?(Z|[+-]\d{2}:\d{2}))?$/

// Whether a value of the address is one of the field.
export const isReadable = ({ type }: FieldDefinition, value: string): boolean => {
    if (type === 'integer' || type === 'decimal') {
        return value === value.trim() && parseValue(type, value).ok
    }
    if (type === 'boolean') return parseValue(type, value).ok
    if (type === 'date') return DAY.test(value) && !Number.isNaN(Date.parse(value))
    if (type === 'instant') return INSTANT.test(value) && !Number.isNaN(Date.parse(value))
    return true
}

export const textOf = ({ type }: FieldDefinition, value: string): string =>
    type === 'instant' ? localText(value) : value

export type Encoded = { ok: true; value: string | null } | { ok: false }

// What the address holds for a text typed; the digits of a number are kept as typed.
export const encode = (field: FieldDefinition, text: string): Encoded => {
    if (text === '') return { ok: true, value: null }
    const numeric = field.type === 'integer' || field.type === 'decimal'
    let value: string | null = text
    if (numeric) value = text.trim().replace(/^\+/, '')
    if (field.type === 'instant') value = utcText(text)
    return value && isReadable(field, value) ? { ok: true, value } : { ok: false }
}

let lastKey = 0

export const newCondition = (
    field: FieldDefinition,
    operator: Operator = operatorsOf(field)[0] ?? 'eq'
): Condition => ({
    key: ++lastKey,
    field: field.name,
    operator,
    text: '',
    applied: emptinessValue(operator),
    wrong: false
})
