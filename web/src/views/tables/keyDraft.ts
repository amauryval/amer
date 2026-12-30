// The foreign keys of a table as typed: their name, and the field that holds them.
import { isLink, newLink, removeField, type FieldDraft, type TableDraft } from './draft'
import { freeName } from './freeName'

// The choice of the table itself, which no table can be named.
export const OWN_TABLE = '(self)'

export const targetName = (draft: TableDraft, link: FieldDraft): string =>
    link.own ? draft.name : link.table

// The type the field has in place, none for a field or a table not created yet.
const savedType = (draft: TableDraft, field: FieldDraft) =>
    draft.was ? field.original?.type : undefined

export const isSavedKey = (draft: TableDraft, field: FieldDraft): boolean => {
    const type = savedType(draft, field)
    return type === 'relation' || type === 'relations'
}

// No other type in place becomes a list.
export const canBeMany = (draft: TableDraft, field: FieldDraft): boolean =>
    savedType(draft, field) === undefined || isSavedKey(draft, field)

// A field the table in place does not have: its records have no value of it yet.
export const isAdded = (draft: TableDraft, field: FieldDraft): boolean =>
    draft.was !== '' && !field.original

export const canBePlain = (draft: TableDraft, field: FieldDraft): boolean =>
    field.plainBefore !== null || savedType(draft, field) === 'relation'

export const isConverted = (draft: TableDraft, field: FieldDraft): boolean =>
    field.plainBefore !== null && !isSavedKey(draft, field)

const proposal = (draft: TableDraft, link: FieldDraft): string => {
    const target = targetName(draft, link)
    if (!target) return ''
    const base = `${target}${link.type === 'relations' ? '_ids' : '_id'}`
    const others = draft.fields.filter((field) => field.key !== link.key)
    return freeName(
        base,
        others.map((field) => field.name)
    )
}

// A new key is named after its table until another name is typed; a saved name is kept.
export const followName = (draft: TableDraft, link: FieldDraft) => {
    if (link.original || (link.name !== '' && link.name !== link.proposed)) return
    link.proposed = proposal(draft, link)
    link.name = link.proposed
}

export const linkTo = (draft: TableDraft, link: FieldDraft, choice: string) => {
    link.own = choice === OWN_TABLE
    link.table = link.own ? '' : choice
    followName(draft, link)
}

export const countKey = (draft: TableDraft, link: FieldDraft, many: boolean) => {
    link.type = many ? 'relations' : 'relation'
    followName(draft, link)
}

export const renameTable = (draft: TableDraft, name: string) => {
    draft.name = name
    for (const field of draft.fields) {
        if (isLink(field) && field.own) followName(draft, field)
    }
}

export const asKey = (field: FieldDraft) => {
    const { type, choices, required, unique, name } = field
    // A field not named yet is nothing to keep.
    field.plainBefore = name === '' ? null : { type, choices, required, unique }
    field.type = 'relation'
    field.choices = null
}

// A saved key keeps its id as a text; a field made a key here is what it was again.
export const asPlain = (field: FieldDraft) => {
    Object.assign(field, field.plainBefore ?? { type: 'text' })
    field.plainBefore = null
}

// The fields of the table a key can be made of, the one holding it included.
export const holders = (draft: TableDraft, link: FieldDraft): FieldDraft[] =>
    draft.fields.filter(
        (field) =>
            (field.key === link.key && field.plainBefore !== null) ||
            (!isLink(field) &&
                !['', 'file', 'files', 'geometry'].includes(field.type) &&
                field.original?.type !== 'geometry' &&
                field.name !== '')
    )

// Moves a key being set to another field, a new one for null, and answers the key of that field.
export const holdKey = (draft: TableDraft, link: FieldDraft, holder: number | null): number => {
    const next = holder === null ? newLink() : draft.fields.find((field) => field.key === holder)
    if (!next || next.key === link.key) return link.key
    const { type, table, own, onDelete, required, unique } = link
    if (holder !== null) asKey(next)
    Object.assign(next, {
        table,
        own,
        onDelete,
        type: canBeMany(draft, next) ? type : 'relation',
        required: next.required || required,
        unique: next.unique || unique
    })
    const position = draft.fields.findIndex((field) => field.key === link.key)
    if (link.plainBefore) asPlain(link)
    else removeField(draft, link.key)
    if (holder === null) {
        followName(draft, next)
        draft.fields.splice(position, 0, next)
    }
    return next.key
}
