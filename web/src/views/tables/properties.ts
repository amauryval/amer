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
    | 'shape'
    | 'srid'

const TAKEN_BY: Record<Property, (type: FieldType) => boolean> = {
    required: (type) => !isList(type),
    unique: (type) => !isList(type) && type !== 'geometry',
    // The engine refuses a new default on a relation, and a file or a geometry takes none.
    default: (type) =>
        type !== 'relation' && type !== 'relations' && type !== 'geometry' && !holdsFiles(type),
    pattern: (type) => type === 'text',
    min: (type) => type === 'text' || type === 'integer' || type === 'decimal',
    max: (type) => type === 'text' || type === 'integer' || type === 'decimal',
    values: (type) => type === 'text' || type === 'integer',
    table: (type) => type === 'relation' || type === 'relations',
    on_delete: (type) => type === 'relation' || type === 'relations',
    accept: holdsFiles,
    shape: (type) => type === 'geometry',
    srid: (type) => type === 'geometry'
}

export const takes = (type: FieldType, property: Property): boolean => TAKEN_BY[property](type)

export const isProperty = (name: string): name is Property => Object.hasOwn(TAKEN_BY, name)

// Only a structured value converts to a geometry, and back.
const converts = (from: FieldType, to: FieldType): boolean =>
    from === to ||
    !((from === 'geometry' && to !== 'json') || (to === 'geometry' && from !== 'json'))

// The types a field may take, foreign keys apart: a saved one stays of files or out of them.
export const reachableTypes = (saved: FieldType | undefined) =>
    FIELD_TYPES.filter(
        (type) =>
            !takes(type, 'table') &&
            (saved === undefined ||
                (holdsFiles(type) === holdsFiles(saved) && converts(saved, type)))
    )
