// Where the cards of the tables and the lines of their foreign keys are drawn.
import type { Schema, TableDescription } from '@/api/schema'
import { targetOf } from '@/components/references'

export const CARD_WIDTH = 224
export const HEADER_HEIGHT = 44
export const ROW_HEIGHT = 28
const COLUMN_GAP = 96
const ROW_GAP = 32
const MARGIN = 48
const LOOP = 40
const LABEL_OFFSET = 10
const GRID_COLUMNS = 4

export interface Card {
    name: string
    table: TableDescription
    x: number
    y: number
    height: number
}

export interface Point {
    x: number
    y: number
}

export interface Line {
    key: string
    path: string
    source: Point & { text: string }
    target: Point & { text: string }
}

export interface Diagram {
    cards: Card[]
    lines: Line[]
    width: number
    height: number
}

type Links = Map<string, string[]>

const linksOf = (tables: Map<string, TableDescription>): Links =>
    new Map(
        [...tables].map(([name, { fields }]) => [
            name,
            fields.map(targetOf).filter((target) => tables.has(target))
        ])
    )

// Depth first, each table once: the last finished comes before all it references.
const finishOrder = (names: string[], links: Links): string[] => {
    const seen = new Set<string>()
    const finished: string[] = []
    const visit = (name: string) => {
        if (seen.has(name)) return
        seen.add(name)
        links.get(name)?.forEach(visit)
        finished.push(name)
    }
    names.forEach(visit)
    return finished
}

// The column of each table: the longest way to it, a link closing a cycle left out.
const ranksOf = (names: string[], links: Links): Map<string, number> => {
    const order = finishOrder(names, links)
    const position = new Map(order.map((name, index) => [name, index]))
    const ranks = new Map(names.map((name) => [name, 0]))
    for (const name of [...order].reverse()) {
        const next = (ranks.get(name) ?? 0) + 1
        for (const target of links.get(name) ?? []) {
            if ((position.get(target) ?? 0) >= (position.get(name) ?? 0)) continue
            ranks.set(target, Math.max(ranks.get(target) ?? 0, next))
        }
    }
    return ranks
}

const heightOf = ({ fields }: TableDescription) => HEADER_HEIGHT + (fields.length + 1) * ROW_HEIGHT

const columnX = (column: number) => MARGIN + column * (CARD_WIDTH + COLUMN_GAP)

const placeColumns = (entries: [string, TableDescription][], ranks: Map<string, number>) => {
    const bottoms: number[] = []
    return entries.map(([name, table]): Card => {
        const column = ranks.get(name) ?? 0
        const y = bottoms[column] ?? MARGIN
        const height = heightOf(table)
        bottoms[column] = y + height + ROW_GAP
        return { name, table, x: columnX(column), y, height }
    })
}

const placeGrid = (entries: [string, TableDescription][], columns: number, top: number) => {
    const cards: Card[] = []
    let y = top
    for (let start = 0; start < entries.length; start += columns) {
        const row = entries.slice(start, start + columns).map(([name, table], column) => ({
            name,
            table,
            x: columnX(column),
            y,
            height: heightOf(table)
        }))
        cards.push(...row)
        y += Math.max(...row.map((card) => card.height)) + ROW_GAP
    }
    return cards
}

const bottomOf = (cards: Card[]) =>
    cards.reduce((bottom, card) => Math.max(bottom, card.y + card.height), 0)

const placeCards = (tables: Map<string, TableDescription>): Card[] => {
    const links = linksOf(tables)
    const referenced = new Set([...links.values()].flat())
    const linked = (name: string) => referenced.has(name) || (links.get(name)?.length ?? 0) > 0
    const entries = [...tables]
    const ranks = ranksOf([...tables.keys()], links)
    const joined = placeColumns(
        entries.filter(([name]) => linked(name)),
        ranks
    )
    const columns = new Set(joined.map((card) => card.x)).size
    const alone = placeGrid(
        entries.filter(([name]) => !linked(name)),
        Math.max(columns, GRID_COLUMNS),
        joined.length > 0 ? bottomOf(joined) + ROW_GAP : MARGIN
    )
    return [...joined, ...alone]
}

const rowY = (card: Card, row: number) => card.y + HEADER_HEIGHT + row * ROW_HEIGHT + ROW_HEIGHT / 2

// The side each end leaves its card by: 1 the right one, -1 the left one.
const sidesOf = (from: Card, to: Card): [number, number] => {
    if (from.x < to.x) return [1, -1]
    if (from.x > to.x) return [-1, 1]
    return [1, 1]
}

const edgeX = (card: Card, side: number) => (side > 0 ? card.x + CARD_WIDTH : card.x)

const lineOf = (from: Card, to: Card, row: number): Omit<Line, 'key'> => {
    const [out, into] = sidesOf(from, to)
    const start = { x: edgeX(from, out), y: rowY(from, row) }
    const end = { x: edgeX(to, into), y: rowY(to, 0) }
    const bend = from.x === to.x ? LOOP : Math.max(Math.abs(end.x - start.x) / 2, LOOP)
    const field = from.table.fields[row - 1]
    const targetText = field?.type === 'relations' ? 'N' : '1'
    return {
        path: `M ${start.x} ${start.y} C ${start.x + out * bend} ${start.y}, ${end.x + into * bend} ${end.y}, ${end.x} ${end.y}`,
        source: {
            x: start.x + out * LABEL_OFFSET,
            y: start.y - 5,
            text: field?.unique ? '1' : 'N'
        },
        // The two cardinalities do not overwrite each other where several keys arrive.
        target: {
            x: end.x + into * LABEL_OFFSET,
            y: targetText === 'N' ? end.y + 13 : end.y - 5,
            text: targetText
        }
    }
}

const linesOf = (cards: Card[]): Line[] => {
    const byName = new Map(cards.map((card) => [card.name, card]))
    return cards.flatMap((card) =>
        card.table.fields.flatMap((field, index) => {
            const to = byName.get(targetOf(field))
            const key = `${card.name}.${field.name}`
            return to ? [{ key, ...lineOf(card, to, index + 1) }] : []
        })
    )
}

export const layoutDiagram = ({ tables }: Schema): Diagram => {
    const sorted = new Map(Object.entries(tables).sort(([a], [b]) => (a < b ? -1 : 1)))
    const cards = placeCards(sorted)
    const right = cards.reduce((edge, card) => Math.max(edge, card.x + CARD_WIDTH), 0)
    return {
        cards,
        lines: linesOf(cards),
        width: right + MARGIN,
        height: bottomOf(cards) + MARGIN
    }
}
