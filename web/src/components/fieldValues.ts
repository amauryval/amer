// A value of a field, as the text typed in its input.
import { exactNumber, parseExactJson } from '@/api/json'
import type { FieldType } from '@/api/schema'

export type Parsed = { ok: true; value: unknown } | { ok: false }

// The types the engine filters and sorts on by equality.
export const COMPARABLE: readonly FieldType[] = [
    'text',
    'integer',
    'decimal',
    'boolean',
    'date',
    'instant',
    'relation'
]

const INVALID: Parsed = { ok: false }
const INTEGER = /^-?\d+$/
const DECIMAL = /^-?(\d+(\.\d*)?|\.\d+)([eE][+-]?\d+)?$/

// Typed and shown as JSON.
const isStructured = (type: FieldType): boolean => type === 'json' || type === 'geometry'

export const toText = (type: FieldType, value: unknown): string => {
    if (value === undefined || value === null) return ''
    return isStructured(type) || typeof value === 'object' ? JSON.stringify(value) : String(value)
}

const parseNumber = (text: string, form: RegExp): Parsed => {
    const trimmed = text.trim().replace(/^\+/, '')
    if (!form.test(trimmed) || !Number.isFinite(Number(trimmed))) return INVALID
    return { ok: true, value: exactNumber(trimmed) }
}

const parseJson = (text: string): Parsed => {
    try {
        return { ok: true, value: parseExactJson(text) }
    } catch {
        return INVALID
    }
}

export const parseValue = (type: FieldType, text: string): Parsed => {
    if (text === '') return { ok: true, value: null }
    if (type === 'integer') return parseNumber(text, INTEGER)
    if (type === 'decimal') return parseNumber(text, DECIMAL)
    if (isStructured(type)) return parseJson(text)
    if (type === 'boolean') {
        return text === 'true' || text === 'false' ? { ok: true, value: text === 'true' } : INVALID
    }
    return { ok: true, value: text }
}
