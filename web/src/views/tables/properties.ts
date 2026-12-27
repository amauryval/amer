// Which properties a field of a type takes (internal/schema).
import type { FieldType } from '@/api/schema'

export type Property =
    | 'required'
    | 'unique'
    | 'default'
    | 'pattern'
    | 'min'
    | 'max'
    | 'values'
    | 'table'
    | 'on_delete'

const TAKEN_BY: Record<Property, (type: FieldType) => boolean> = {
    required: (type) => type !== 'relations',
    unique: (type) => type !== 'relations',
    // The engine refuses a new default on a relation.
    default: (type) => type !== 'relation' && type !== 'relations',
    pattern: (type) => type === 'text',
    min: (type) => type === 'text' || type === 'integer' || type === 'decimal',
    max: (type) => type === 'text' || type === 'integer' || type === 'decimal',
    values: (type) => type === 'text' || type === 'integer',
    table: (type) => type === 'relation' || type === 'relations',
    on_delete: (type) => type === 'relation' || type === 'relations'
}

export const takes = (type: FieldType, property: Property): boolean => TAKEN_BY[property](type)

export const isProperty = (name: string): name is Property => Object.hasOwn(TAKEN_BY, name)
