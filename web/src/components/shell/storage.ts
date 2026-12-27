// The choices kept on the device. A browser may refuse the storage: a choice then lasts the visit.
export const readStored = (key: string): string | null => {
    try {
        return localStorage.getItem(key)
    } catch {
        return null
    }
}

export const writeStored = (key: string, value: string) => {
    try {
        localStorage.setItem(key, value)
    } catch {
        return
    }
}
