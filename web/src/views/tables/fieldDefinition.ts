// The definition a field typed gives. A property left as it was read is sent back as it was,
// an SQL default included; a text that is no value of the type stays, with its problem.
import type { Problem } from '@/api/problems'
import type { FieldDefinition, FieldType } from '@/api/schema'
import { parseValue, toText } from '@/components/fieldValues'
import { valuesToText, type FieldDraft, type TableDraft } from './draft'
import { takes } from './properties'

interface Built {
    definition: FieldDefinition
    problems: Problem[]
}

const typeProblem = (built: Built, property: string, type: FieldType) => {
    const path = `fields.${built.definition.name}.${property}`
    built.problems.push({ path, code: 'type', params: { type } })
}

const unchangedType = (field: FieldDraft) =>
    field.original?.type === field.type ? field.original : null

const addDefault = (built: Built, field: FieldDraft) => {
    const original = unchangedType(field)
    const untouched =
        original?.default !== undefined &&
        field.defaultText === toText(field.type, original.default)
    if (untouched) {
        built.definition.default = original.default
        return
    }
    if (!takes(field.type, 'default') || field.defaultText === '') return
    const parsed = parseValue(field.type, field.defaultText)
    if (!parsed.ok) typeProblem(built, 'default', field.type)
    built.definition.default = parsed.ok ? parsed.value : field.defaultText
}

const addBound = (built: Built, field: FieldDraft, bound: 'min' | 'max') => {
    const text = bound === 'min' ? field.minText : field.maxText
    if (!takes(field.type, bound) || text === '') return
    const parsed = parseValue('decimal', text)
    if (parsed.ok) built.definition[bound] = parsed.value
    else typeProblem(built, bound, field.type === 'decimal' ? 'decimal' : 'integer')
}

const addValues = (built: Built, field: FieldDraft) => {
    if (!takes(field.type, 'values')) return
    const original = unchangedType(field)
    if (original?.values && field.valuesText === valuesToText(field.type, original.values)) {
        built.definition.values = original.values
        return
    }
    const lines = field.valuesText.split('\n').filter((line) => line !== '')
    if (lines.length === 0) return
    built.definition.values = lines.map((line) => {
        const parsed = parseValue(field.type, line)
        if (parsed.ok) return parsed.value
        typeProblem(built, 'values', field.type)
        return line
    })
}

// The fields of a copy keep those they were read from, and have no former name in the new table.
export const fieldDefinition = (field: FieldDraft, table: TableDraft): Built => {
    const { original, name, type } = field
    // A column of another kind is left as it is.
    if (type === '' && original) return { definition: original, problems: [] }
    const built: Built = { definition: { name, type }, problems: [] }
    const { definition } = built
    if (table.was !== '' && original && original.name !== name) definition.was = original.name
    if (field.required && takes(type, 'required')) definition.required = true
    if (field.unique && takes(type, 'unique')) definition.unique = true
    addDefault(built, field)
    if (field.pattern && takes(type, 'pattern')) definition.pattern = field.pattern
    addBound(built, field, 'min')
    addBound(built, field, 'max')
    addValues(built, field)
    if (takes(type, 'table')) {
        definition.table = field.own ? table.name : field.table
        definition.on_delete = field.onDelete
    }
    if (takes(type, 'accept') && field.accept) definition.accept = field.accept
    return built
}
