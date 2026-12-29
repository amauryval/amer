// The problems of the server, placed by the real names: `table`, `table.field`, or '' for the rest.
import type { Problem } from '@/api/problems'
import type { VersionTable } from '@/api/versions'

export type PlacedProblems = Partial<Record<string, Problem[]>>

const PATH = /^tables\.(\d+)(?:\.fields\.(\d+))?\.(?:name|table|field)$/

// `sent` is what the paths count in.
const placeOf = ({ path }: Problem, sent: VersionTable[]): string => {
    const [, at, of] = PATH.exec(path) ?? []
    const table = sent[Number(at)]
    if (!table) return ''
    if (of === undefined) return table.table
    const field = table.fields[Number(of)]
    return field ? `${table.table}.${field.field}` : ''
}

export const placeProblems = (problems: Problem[], sent: VersionTable[]): PlacedProblems => {
    const placed: PlacedProblems = {}
    for (const problem of problems) {
        const place = placeOf(problem, sent)
        placed[place] = [...(placed[place] ?? []), problem]
    }
    return placed
}
