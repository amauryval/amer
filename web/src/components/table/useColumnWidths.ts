// The widths the user gave the columns, kept on the device under the key of the table.
import { useStoredMap } from './storedMap'

export const MIN_WIDTH = 60

const isWidth = (value: unknown): value is number =>
    typeof value === 'number' && Number.isFinite(value) && value >= MIN_WIDTH

export function useColumnWidths(key: string) {
    const stored = useStoredMap(key, isWidth)

    return {
        widthOf: (id: string, size: number) => stored.get(id) ?? size,
        resize: (id: string, width: number) =>
            stored.set(id, Math.max(MIN_WIDTH, Math.round(width))),
        reset: stored.remove,
        resetAll: stored.clear
    }
}
