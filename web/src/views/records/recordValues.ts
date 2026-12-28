// The values of a record as typed in its form, and what of them is sent.
import type { Problem } from '@/api/problems'
import type { RecordData } from '@/api/records'
import { isList, type FieldDefinition } from '@/api/schema'
import { parseValue, toText, type Parsed } from '@/components/fieldValues'
import { localText, utcText } from './instantText'

// A list of relations or files is a list of ids, anything else the text of its input.
export type DraftValue = string | string[]
export type FormDraft = Record<string, DraftValue>

export interface Placed {
    fields: Record<string, Problem[]>
    other: Problem[]
}

export const draftValue = (field: FieldDefinition, value: unknown): DraftValue => {
    if (isList(field.type)) {
        return Array.isArray(value) ? value.filter((id) => typeof id === 'string') : []
    }
    if (field.type === 'instant' && typeof value === 'string') return localText(value)
    return toText(field.type, value)
}

export const draftOf = (fields: FieldDefinition[], record: RecordData | null): FormDraft =>
    Object.fromEntries(fields.map((field) => [field.name, draftValue(field, record?.[field.name])]))

export const sameValue = (a: DraftValue | undefined, b: DraftValue | undefined) =>
    JSON.stringify(a) === JSON.stringify(b)

const sent = (field: FieldDefinition, value: DraftValue): Parsed => {
    if (Array.isArray(value)) return { ok: true, value }
    if (field.type !== 'instant' || value === '') return parseValue(field.type, value)
    const instant = utcText(value)
    return instant === null ? { ok: false } : { ok: true, value: instant }
}

// The fields whose text changed, and those of them that cannot be read.
export const changesOf = (fields: FieldDefinition[], original: FormDraft, draft: FormDraft) => {
    const values: RecordData = {}
    const problems: Problem[] = []
    for (const field of fields) {
        const value = draft[field.name]
        if (value === undefined || sameValue(value, original[field.name])) continue
        const parsed = sent(field, value)
        if (parsed.ok) values[field.name] = parsed.value
        else problems.push({ path: field.name, code: 'type', params: { type: field.type } })
    }
    return { values, problems }
}

// The record in place, with what was typed over it.
export const rebase = (original: FormDraft, draft: FormDraft, inPlace: FormDraft): FormDraft =>
    Object.fromEntries(
        Object.entries(inPlace).map(([name, value]) => {
            const typed = draft[name]
            return [name, typed === undefined || sameValue(typed, original[name]) ? value : typed]
        })
    )

// Among the fields typed or changed meanwhile, those where what is in place is not what is typed.
export const differences = (
    fields: FieldDefinition[],
    original: FormDraft,
    draft: FormDraft,
    inPlace: FormDraft
) =>
    fields.filter(({ name }) => {
        const touched =
            !sameValue(draft[name], original[name]) || !sameValue(inPlace[name], original[name])
        return touched && !sameValue(inPlace[name], draft[name])
    })

export const noProblems = (): Placed => ({ fields: {}, other: [] })

export const placeProblems = (fields: FieldDefinition[], problems: Problem[]): Placed => {
    const placed = noProblems()
    for (const problem of problems) {
        const [name = ''] = problem.path.split('.')
        if (fields.some((field) => field.name === name)) {
            placed.fields[name] = [...(placed.fields[name] ?? []), problem]
        } else placed.other.push(problem)
    }
    return placed
}
