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

export const readProblems = (params: Record<string, unknown>): Problem[] =>
    Array.isArray(params.problems) ? params.problems.flatMap(readProblem) : []
