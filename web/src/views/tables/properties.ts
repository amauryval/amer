// Which properties a field of a type takes (internal/schema).
import { FIELD_TYPES, holdsFiles, isList, type FieldType } from '@/api/schema'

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
    | 'accept'

const TAKEN_BY: Record<Property, (type: FieldType) => boolean> = {
    required: (type) => !isList(type),
    unique: (type) => !isList(type),
    // The engine refuses a new default on a relation, and a file field takes none.
    default: (type) => type !== 'relation' && type !== 'relations' && !holdsFiles(type),
    pattern: (type) => type === 'text',
    min: (type) => type === 'text' || type === 'integer' || type === 'decimal',
    max: (type) => type === 'text' || type === 'integer' || type === 'decimal',
    values: (type) => type === 'text' || type === 'integer',
    table: (type) => type === 'relation' || type === 'relations',
    on_delete: (type) => type === 'relation' || type === 'relations',
    accept: holdsFiles
}

export const takes = (type: FieldType, property: Property): boolean => TAKEN_BY[property](type)

export const isProperty = (name: string): name is Property => Object.hasOwn(TAKEN_BY, name)

// The types a field may take, foreign keys apart: a saved one stays of files or out of them.
export const reachableTypes = (saved: FieldType | undefined) =>
    FIELD_TYPES.filter(
        (type) =>
            !takes(type, 'table') && (saved === undefined || holdsFiles(type) === holdsFiles(saved))
    )
