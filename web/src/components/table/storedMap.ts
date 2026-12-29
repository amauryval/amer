// What a table keeps on the device, by column; anything unreadable is left out.
import { shallowRef } from 'vue'
import { isObject } from '@/api/json'
import { readStored, writeStored } from '@/components/shell/storage'

const parsed = (text: string | null): unknown => {
    if (text === null) return null
    try {
        return JSON.parse(text)
    } catch {
        return null
    }
}

export function useStoredMap<T>(key: string, holds: (value: unknown) => value is T) {
    const read = parsed(readStored(key))
    const entries = shallowRef(new Map<string, T>())
    for (const [id, value] of Object.entries(isObject(read) ? read : {})) {
        if (holds(value)) entries.value.set(id, value)
    }

    const save = (next: Map<string, T>) => {
        entries.value = next
        writeStored(key, JSON.stringify(Object.fromEntries(next)))
    }

    const get = (id: string) => entries.value.get(id)
    const set = (id: string, value: T) => save(new Map(entries.value).set(id, value))
    const remove = (id: string) =>
        save(new Map([...entries.value].filter(([other]) => other !== id)))
    const clear = () => save(new Map())

    return { get, set, remove, clear }
}
