// The problems of a refused request, where they are shown.
import type { Failure } from '@/api/http'
import { problemsOf, type Problem } from '@/api/problems'
import { formatNumber } from '@/i18n/formats'
import { problemTexts, t } from '@/i18n/text'
import type { ColumnDraft } from './copyDraft'

export interface Placed {
    name: string[]
    // By column of the file, then by property of its field.
    columns: Map<string, Partial<Record<string, string[]>>>
    other: string[]
}

const FIELD_PATH = /^fields\.(\d+)(?:\.(\w+))?$/

const otherText = (problem: Problem): string => {
    const { path, code, params } = problem
    if (path === 'rows' && code === 'max' && typeof params.max === 'number') {
        return t('tableCopy.tooManyRows', { max: formatNumber(params.max) })
    }
    return problemTexts(problem).join(' ')
}

// `taken` are the columns of the request, whose ranks the paths name.
export const placeProblems = (failure: Failure | null, taken: ColumnDraft[]): Placed => {
    const placed: Placed = { name: [], columns: new Map(), other: [] }
    for (const problem of failure ? problemsOf(failure) : []) {
        const [, rank, property = 'name'] = FIELD_PATH.exec(problem.path) ?? []
        const line = rank === undefined ? undefined : taken[Number(rank)]
        if (line) {
            const of = placed.columns.get(line.column.name) ?? {}
            of[property] = [...(of[property] ?? []), ...problemTexts(problem)]
            placed.columns.set(line.column.name, of)
        } else if (problem.path === 'name') {
            placed.name.push(...problemTexts(problem))
        } else {
            placed.other.push(otherText(problem))
        }
    }
    return placed
}
