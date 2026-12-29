import type { Failure } from './http'
import { isObject } from './json'

export interface Problem {
    path: string
    code: string
    params: Record<string, unknown>
}

const readProblem = (value: unknown): Problem[] => {
    if (!isObject(value)) return []
    const { path, code, params } = value
    if (typeof path !== 'string' || typeof code !== 'string') return []
    return [{ path, code, params: isObject(params) ? params : {} }]
}

export const readProblems = (problems: unknown): Problem[] =>
    Array.isArray(problems) ? problems.flatMap(readProblem) : []

// Only a refusal `invalid` names its problems.
export const problemsOf = ({ code, params }: Failure): Problem[] =>
    code === 'invalid' ? readProblems(params.problems) : []
