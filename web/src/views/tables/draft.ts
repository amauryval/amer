// A table as it is typed: rows keep a key of their own, whatever their name.
import type {
    FieldDefinition,
    FieldType,
    OnDelete,
    PublicDefinition,
    RoleRight,
    TableDefinition,
    TableDescription
} from '@/api/schema'
import { toText } from '@/components/fieldValues'
import type { Property } from './properties'

export interface FieldDraft {
    key: number
    original: FieldDefinition | null
    name: string
    type: FieldType
    required: boolean
    unique: boolean
    defaultText: string
    pattern: string
    minText: string
    maxText: string
    valuesText: string
    // A key to its own table, whatever its name: table is then empty.
    own: boolean
    table: string
    onDelete: OnDelete
    // Null: any content and no link.
    accept: string[] | null
}

// A column of an index is the key of a field, or the name of a column every record has.
export interface IndexDraft {
    key: number
    columns: (number | string)[]
    unique: boolean
}

export interface TableDraft {
    name: string
    // The name in place, '' for a new table.
    was: string
    fields: FieldDraft[]
    indexes: IndexDraft[]
    api: boolean
    public: PublicDefinition | null
    roles: Record<string, RoleRight>
    realtime: boolean
    formerNames: string[]
}

let lastKey = 0
const newKey = () => ++lastKey

export const valuesToText = (type: FieldType, values: unknown[] | undefined): string =>
    (values ?? []).map((value) => toText(type, value)).join('\n')

export const newField = (): FieldDraft => ({
    key: newKey(),
    original: null,
    name: '',
    type: 'text',
    required: false,
    unique: false,
    defaultText: '',
    pattern: '',
    minText: '',
    maxText: '',
    valuesText: '',
    own: false,
    table: '',
    onDelete: 'refuse',
    accept: null
})

const fieldDraft = (field: FieldDefinition, tableName: string): FieldDraft => ({
    ...newField(),
    original: field,
    name: field.name,
    type: field.type,
    required: field.required ?? false,
    unique: field.unique ?? false,
    defaultText: toText(field.type, field.default),
    pattern: field.pattern ?? '',
    minText: toText('decimal', field.min),
    maxText: toText('decimal', field.max),
    valuesText: valuesToText(field.type, field.values),
    own: field.table === tableName,
    table: field.table === tableName ? '' : (field.table ?? ''),
    onDelete: field.on_delete ?? 'refuse',
    accept: field.accept ?? null
})

export const newIndex = (): IndexDraft => ({ key: newKey(), columns: [], unique: false })

export const emptyDraft = (): TableDraft => ({
    name: '',
    was: '',
    fields: [],
    indexes: [],
    api: false,
    public: null,
    roles: {},
    realtime: false,
    formerNames: []
})

export const draftOf = (name: string, definition: TableDefinition): TableDraft => {
    const fields = definition.fields.map((field) => fieldDraft(field, name))
    const column = (named: string) => fields.find((field) => field.name === named)?.key ?? named
    return {
        name,
        was: name,
        fields,
        indexes: definition.indexes.map((index) => ({
            key: newKey(),
            columns: index.fields.map(column),
            unique: index.unique ?? false
        })),
        api: definition.api,
        public: definition.public,
        roles: definition.roles,
        realtime: definition.realtime,
        formerNames: definition.fields.map((field) => field.name)
    }
}

// The name of the table without the prefix of its component, then `_copie`, numbered when taken.
const copyName = (name: string, component: string, taken: string[]) => {
    const prefix = `${component}_`
    const own = component && name.startsWith(prefix) ? name.slice(prefix.length) : name
    const used = new Set(taken.map((other) => other.toLowerCase()))
    const base = `${own}_copie`
    let copy = base
    for (let number = 2; used.has(copy.toLowerCase()); number++) copy = `${base}_${number}`
    return copy
}

// A new table filled from one as it is read: not served, and linked to itself where that one was.
export const copyOf = (name: string, table: TableDescription, taken: string[]): TableDraft => {
    return {
        ...draftOf(name, table),
        name: copyName(name, table.component, taken),
        was: '',
        api: false,
        public: null,
        roles: {},
        realtime: false,
        formerNames: []
    }
}

// A field deleted takes with it the indexes naming it.
export const removeField = (draft: TableDraft, key: number) => {
    draft.fields = draft.fields.filter((field) => field.key !== key)
    draft.indexes = draft.indexes.filter((index) => !index.columns.includes(key))
}

export const renamedFrom = (draft: TableDraft): string[] =>
    draft.fields.flatMap(({ original, name }) =>
        original && original.name !== name ? [original.name] : []
    )

const TYPED_AS = {
    required: 'required',
    unique: 'unique',
    default: 'defaultText',
    pattern: 'pattern',
    min: 'minText',
    max: 'maxText',
    values: 'valuesText',
    table: 'table',
    on_delete: 'onDelete',
    accept: 'accept'
} satisfies Record<Property, keyof FieldDraft>

// What is typed of a property.
export const typedProperty = (field: FieldDraft, property: Property) =>
    property === 'table' ? [field.own, field.table] : field[TYPED_AS[property]]

export const isLink = ({ type }: FieldDraft): boolean => type === 'relation' || type === 'relations'

export const newLink = (): FieldDraft => ({ ...newField(), type: 'relation' })

// The choice of the table itself, which no table can be named.
export const OWN_TABLE = '(self)'

// A link takes the name of its table until it is given another one.
export const linkTo = (link: FieldDraft, choice: string, tableName: string) => {
    const own = choice === OWN_TABLE
    const proposed = link.own ? tableName : link.table
    if (link.name === '' || (!link.original && link.name === proposed)) {
        link.name = own ? tableName : choice
    }
    link.own = own
    link.table = own ? '' : choice
}

// A link to the table itself that nobody named follows the name of a new table.
export const renameTable = (draft: TableDraft, name: string) => {
    for (const field of draft.fields) {
        if (isLink(field) && field.own && !field.original && field.name === draft.name) {
            field.name = name
        }
    }
    draft.name = name
}
