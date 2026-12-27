// JSON as Amer reads and writes it: an integer a number cannot hold exactly is kept as it was
// written, and written back the same.

interface RawJson {
    readonly rawJSON: string
}

declare global {
    interface JSON {
        rawJSON?(text: string): RawJson
    }
}

const WHOLE = /^-?\d+$/

export const isObject = (value: unknown): value is Record<string, unknown> =>
    typeof value === 'object' && value !== null && !Array.isArray(value)

// The number a text writes, exact whatever its size.
export const exactNumber = (source: string): unknown => {
    const value = Number(source)
    if (!WHOLE.test(source) || Number.isSafeInteger(value)) return value
    return JSON.rawJSON?.(source) ?? value
}

const revive = (_key: string, value: unknown, context?: { source: string }) =>
    typeof value === 'number' && context ? exactNumber(context.source) : value

export const parseExactJson = (text: string) => JSON.parse(text, revive)
