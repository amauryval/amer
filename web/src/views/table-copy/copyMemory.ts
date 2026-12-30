// The copy asked from the page of a file, kept while the tab lives: the run of the job does not name
// the table.
import { isObject } from '@/api/json'

export interface AskedCopy {
    table: string
    runId: string | number | null
}

const keyOf = (fileId: string) => `amer.tableCopy.${fileId}`

export const readCopy = (fileId: string): AskedCopy | null => {
    try {
        const kept: unknown = JSON.parse(sessionStorage.getItem(keyOf(fileId)) ?? 'null')
        if (!isObject(kept) || typeof kept.table !== 'string') return null
        const { runId } = kept
        const known = typeof runId === 'string' || typeof runId === 'number'
        return { table: kept.table, runId: known ? runId : null }
    } catch {
        return null
    }
}

export const keepCopy = (fileId: string, copy: AskedCopy | null) => {
    try {
        if (copy) sessionStorage.setItem(keyOf(fileId), JSON.stringify(copy))
        else sessionStorage.removeItem(keyOf(fileId))
    } catch {
        return
    }
}
