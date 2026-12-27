// The foreign keys of a table as it is read.
import type { FieldDefinition, TableDefinition } from '@/api/schema'

// The table a field references, '' when it is no foreign key.
export const targetOf = ({ type, table }: FieldDefinition): string =>
    type === 'relation' || type === 'relations' ? (table ?? '') : ''

export const referencedTables = ({ fields }: TableDefinition): string[] =>
    [...new Set(fields.map(targetOf).filter(Boolean))].sort()
