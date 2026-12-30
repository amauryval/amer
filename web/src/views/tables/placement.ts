// Where each problem of a definition is shown: none is left out.
import type { Problem } from '@/api/problems'
import type { TableDraft } from './draft'
import { isProperty, takes, type Property } from './properties'

export type Place = Property | 'row'

export type FieldProblems = Partial<Record<Place, Problem[]>>

export interface Placed {
    name: Problem[]
    fields: Map<number, FieldProblems>
    indexes: Map<number, Problem[]>
    other: Problem[]
}

export const nothingPlaced = (): Placed => ({
    name: [],
    fields: new Map(),
    indexes: new Map(),
    other: []
})

// The place of a path on the field of that name, null when the path is not about it.
const placeOn = ({ path, code }: Problem, name: string): Place | null => {
    // The records a new rule of files or of shape would break are told of the field itself.
    if (path === `fields.${name}` && (code === 'accept' || code === 'shape')) return code
    if ([`fields.${name}`, `public.fields.${name}`, `public.where.${name}`].includes(path)) {
        return 'row'
    }
    if (!path.startsWith(`fields.${name}.`)) return null
    const property = path.slice(`fields.${name}.`.length)
    if (isProperty(property)) return property
    return property === 'type' || property === 'was' ? 'row' : null
}

const placeOnFields = (placed: Placed, draft: TableDraft, problem: Problem): boolean => {
    let found = false
    for (const field of draft.fields) {
        const place = placeOn(problem, field.name)
        if (place === null) continue
        found = true
        // A property the type does not show is told on the field itself.
        const shown = place !== 'row' && takes(field.type, place) ? place : 'row'
        const problems = placed.fields.get(field.key) ?? {}
        problems[shown] = [...(problems[shown] ?? []), problem]
        placed.fields.set(field.key, problems)
    }
    return found
}

const placeOnIndex = (placed: Placed, draft: TableDraft, problem: Problem): boolean => {
    const position = /^indexes\.(\d+)$/.exec(problem.path)?.[1]
    const index = position === undefined ? undefined : draft.indexes[Number(position)]
    if (!index) return false
    placed.indexes.set(index.key, [...(placed.indexes.get(index.key) ?? []), problem])
    return true
}

export const placeProblems = (problems: Problem[], draft: TableDraft): Placed => {
    const placed = nothingPlaced()
    for (const problem of problems) {
        if (problem.path === 'name' || problem.path === 'was') placed.name.push(problem)
        else if (!placeOnFields(placed, draft, problem) && !placeOnIndex(placed, draft, problem)) {
            placed.other.push(problem)
        }
    }
    return placed
}
