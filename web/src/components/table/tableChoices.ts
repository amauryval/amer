// The columns hidden and the widths given in the records of a table, kept on the device by its name.
import { readStored, removeStored, writeStored } from '@/components/shell/storage'

export const widthsKey = (table: string) => `amer.widths.${table}`
export const columnsKey = (table: string) => `amer.columns.${table}`

const KEYS = [widthsKey, columnsKey]

// A table made later under the same name starts with none.
export const forgetChoices = (table: string) => {
    for (const keyOf of KEYS) removeStored(keyOf(table))
}

export const moveChoices = (from: string, to: string) => {
    forgetChoices(to)
    for (const keyOf of KEYS) {
        const kept = readStored(keyOf(from))
        if (kept !== null) writeStored(keyOf(to), kept)
    }
    forgetChoices(from)
}
