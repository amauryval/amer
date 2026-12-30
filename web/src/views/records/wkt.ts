// A geometry as WKT: read into the GeoJSON text that is sent, and written as the server writes it.
// Numbers stay texts from one end to the other, their digits kept.
import type { Problem } from '@/api/problems'
import { isObject } from '@/api/json'

// How many lists hold the positions of each type with coordinates.
const DEPTHS: Record<string, number> = {
    Point: 0,
    MultiPoint: 1,
    LineString: 1,
    MultiLineString: 2,
    Polygon: 2,
    MultiPolygon: 3
}
const COLLECTION = 'GeometryCollection'
const TYPES = [...Object.keys(DEPTHS), COLLECTION]
const WORDS = TYPES.map((type) => type.toUpperCase()).join('|')
// Collections in collections are read down to here.
const MAX_NESTING = 32

const START = new RegExp(
    `^\\s*(?:SRID\\s*=\\s*\\d+\\s*;\\s*)?(?:${WORDS})(?:ZM|Z|M)?(?![a-z])`,
    'i'
)
const SRID = /\s*SRID\s*=\s*(\d+)\s*;/iy
const WORD = /\s*([a-z]+)/iy
const NUMBER = /\s*([+-]?(?:\d+(?:\.\d*)?|\.\d+)(?:e[+-]?\d+)?)(?=[\s,)]|$)/iy
const OPEN = /\s*(\()/y
const CLOSE = /\s*(\))/y
const COMMA = /\s*(,)/y
const END = /\s*($)/y
const TAGGED = new RegExp(`^(${WORDS})(ZM|Z|M)?$`)

export const isWkt = (text: string): boolean => START.test(text)

type Reason = 'syntax' | 'measure' | 'srid'
export type WktRead = { ok: true; text: string } | { ok: false; reason: Reason; given?: number }

class Refusal extends Error {
    readonly reason: Reason
    constructor(reason: Reason) {
        super(reason)
        this.reason = reason
    }
}

const jsonNumber = (source: string): string => {
    if (!Number.isFinite(Number(source))) throw new Refusal('syntax')
    return source
        .replace(/^\+/, '')
        .replace(/^(-?)0+(?=\d)/, '$1')
        .replace(/^(-?)\./, '$10.')
        .replace(/\.(?!\d)/, '')
}

// Reads a text from left to right, one token at a time.
const reader = (text: string) => {
    let at = 0
    const take = (token: RegExp): string | null => {
        token.lastIndex = at
        const found = token.exec(text)
        if (!found) return null
        at = token.lastIndex
        return found[1] ?? ''
    }
    const need = (token: RegExp) => {
        if (take(token) === null) throw new Refusal('syntax')
    }
    const list = (read: () => string): string => {
        need(OPEN)
        const items = [read()]
        while (take(COMMA) !== null) items.push(read())
        need(CLOSE)
        return `[${items.join(',')}]`
    }
    return { take, need, list }
}

type Reader = ReturnType<typeof reader>

const position = (from: Reader, z: boolean): string => {
    const numbers: string[] = []
    for (let found = from.take(NUMBER); found !== null; found = from.take(NUMBER)) {
        numbers.push(jsonNumber(found))
        if (numbers.length > 4) throw new Refusal('syntax')
    }
    if (numbers.length === 4) throw new Refusal('measure')
    if (numbers.length < (z ? 3 : 2)) throw new Refusal('syntax')
    return `[${numbers.join(',')}]`
}

const wrapped = (from: Reader, z: boolean): string => {
    from.need(OPEN)
    const at = position(from, z)
    from.need(CLOSE)
    return at
}

const nested = (from: Reader, depth: number, z: boolean): string =>
    depth === 0 ? position(from, z) : from.list(() => nested(from, depth - 1, z))

const coordinates = (from: Reader, type: string, z: boolean): string => {
    if (type === 'Point') return wrapped(from, z)
    if (type !== 'MultiPoint') return nested(from, DEPTHS[type] ?? 0, z)
    // Each point of several may have parentheses of its own, or none.
    return from.list(() => {
        if (from.take(OPEN) === null) return position(from, z)
        const at = position(from, z)
        from.need(CLOSE)
        return at
    })
}

const tag = (from: Reader) => {
    const word = from.take(WORD)?.toUpperCase() ?? ''
    const [, name, glued] = TAGGED.exec(word) ?? []
    const type = TYPES.find((one) => one.toUpperCase() === name)
    if (!type) throw new Refusal('syntax')
    let next = from.take(WORD)?.toUpperCase()
    let dimensions = glued
    if (!dimensions && (next === 'Z' || next === 'M' || next === 'ZM')) {
        dimensions = next
        next = from.take(WORD)?.toUpperCase()
    }
    if (dimensions?.includes('M')) throw new Refusal('measure')
    if (next !== undefined && next !== 'EMPTY') throw new Refusal('syntax')
    return { type, z: dimensions === 'Z', empty: next === 'EMPTY' }
}

const geometry = (from: Reader, nesting: number): string => {
    const { type, z, empty } = tag(from)
    if (type === COLLECTION) {
        if (nesting >= MAX_NESTING) throw new Refusal('syntax')
        const parts = empty ? '[]' : from.list(() => geometry(from, nesting + 1))
        return `{"type":"${type}","geometries":${parts}}`
    }
    // A single point, line or polygon has no empty form in GeoJSON.
    if (empty && !type.startsWith('Multi')) throw new Refusal('syntax')
    const held = empty ? '[]' : coordinates(from, type, z)
    return `{"type":"${type}","coordinates":${held}}`
}

// The GeoJSON of a WKT, for a field of this projection.
export const readWkt = (text: string, srid: number): WktRead => {
    const from = reader(text)
    const given = from.take(SRID)
    if (given !== null && Number(given) !== srid) {
        return { ok: false, reason: 'srid', given: Number(given) }
    }
    try {
        const read = geometry(from, 0)
        from.need(END)
        return { ok: true, text: read }
    } catch (error) {
        if (!(error instanceof Refusal)) throw error
        return { ok: false, reason: error.reason }
    }
}

export const wktProblem = (
    path: string,
    srid: number,
    failure: { reason: Reason; given?: number }
): Problem => ({
    path,
    code: `wkt_${failure.reason}`,
    params: failure.given === undefined ? { srid } : { srid, given: failure.given }
})

// A number of a GeoJSON text, as it was written.
class Numeral {
    readonly text: string
    constructor(text: string) {
        this.text = text
    }
}

const numeral = (_key: string, value: unknown, context?: { source: string }) =>
    typeof value === 'number' ? new Numeral(context?.source ?? String(value)) : value

// A position as the texts of its numbers, or a list of lists of them.
type Tree = { at: string[] } | Tree[]

const positionOf = (value: unknown[]): Tree | null => {
    const at = value.flatMap((one) => (one instanceof Numeral ? [one.text] : []))
    return at.length === value.length && (at.length === 2 || at.length === 3) ? { at } : null
}

const treeOf = (value: unknown, depth: number): Tree | null => {
    if (!Array.isArray(value)) return null
    if (depth === 0) return positionOf(value)
    const parts: Tree[] = []
    for (const one of value) {
        const part = treeOf(one, depth - 1)
        if (!part) return null
        parts.push(part)
    }
    return parts.length > 0 ? parts : null
}

type Shaped = { type: string; tree: Tree } | { type: string; parts: Shaped[] }

const shapedOf = (value: unknown, nesting: number): Shaped | null => {
    if (!isObject(value) || typeof value.type !== 'string') return null
    const { type, coordinates: held, geometries } = value
    if (type === COLLECTION) {
        if (!Array.isArray(geometries) || nesting >= MAX_NESTING) return null
        const parts: Shaped[] = []
        for (const one of geometries) {
            const part = shapedOf(one, nesting + 1)
            if (!part) return null
            parts.push(part)
        }
        return { type, parts }
    }
    const depth = Object.hasOwn(DEPTHS, type) ? DEPTHS[type] : undefined
    if (depth === undefined) return null
    const none = type.startsWith('Multi') && Array.isArray(held) && held.length === 0
    const tree = none ? [] : treeOf(held, depth)
    return tree ? { type, tree } : null
}

const positionsOf = (tree: Tree): string[][] =>
    Array.isArray(tree) ? tree.flatMap(positionsOf) : [tree.at]

const allPositions = (shaped: Shaped): string[][] =>
    'parts' in shaped ? shaped.parts.flatMap(allPositions) : positionsOf(shaped.tree)

const writtenTree = (tree: Tree, z: boolean): string =>
    Array.isArray(tree)
        ? `(${tree.map((part) => writtenTree(part, z)).join(', ')})`
        : tree.at.slice(0, z ? 3 : 2).join(' ')

const writtenBody = (shaped: Shaped, z: boolean): string => {
    if ('parts' in shaped) {
        if (shaped.parts.length === 0) return 'EMPTY'
        return `(${shaped.parts.map((part) => written(part, z)).join(', ')})`
    }
    const { type, tree } = shaped
    if (!Array.isArray(tree)) return `(${writtenTree(tree, z)})`
    if (tree.length === 0) return 'EMPTY'
    if (type !== 'MultiPoint') return writtenTree(tree, z)
    return `(${tree.map((point) => `(${writtenTree(point, z)})`).join(', ')})`
}

const written = (shaped: Shaped, z: boolean): string =>
    `${shaped.type.toUpperCase()}${z ? ' Z' : ''} ${writtenBody(shaped, z)}`

// The WKT of a GeoJSON text, null when it is no geometry. WKT cannot say that some positions of a
// geometry have no altitude: then none is written.
export const writeWkt = (text: string): string | null => {
    let read: unknown
    try {
        read = JSON.parse(text, numeral)
    } catch {
        return null
    }
    const shaped = shapedOf(read, 0)
    if (!shaped) return null
    const positions = allPositions(shaped)
    return written(shaped, positions.length > 0 && positions.every((at) => at.length === 3))
}
