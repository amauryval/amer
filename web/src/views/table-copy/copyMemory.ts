// The copy asked from the page of a file, kept while the tab lives: the run of the job does not name
// the table.
import { isObject } from '@/api/json'

export interface AskedCopy {
    table: string
    runId: string | number | null
}

// `copied` names the file, and its layer when one was chosen.
const keyOf = (copied: string) => `amer.tableCopy.${copied}`

export const readCopy = (copied: string): AskedCopy | null => {
    try {
        const kept: unknown = JSON.parse(sessionStorage.getItem(keyOf(copied)) ?? 'null')
        if (!isObject(kept) || typeof kept.table !== 'string') return null
        const { runId } = kept
        const known = typeof runId === 'string' || typeof runId === 'number'
        return { table: kept.table, runId: known ? runId : null }
    } catch {
        return null
    }
}

export const keepCopy = (copied: string, copy: AskedCopy | null) => {
    try {
        if (copy) sessionStorage.setItem(keyOf(copied), JSON.stringify(copy))
        else sessionStorage.removeItem(keyOf(copied))
    } catch {
        return
    }
}
