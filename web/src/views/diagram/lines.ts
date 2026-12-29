// The lines of the foreign keys, between cards already placed.
import { targetOf } from '@/components/references'
import {
    CARD_WIDTH,
    COLUMN_GAP,
    columnOf,
    columnX,
    HEADER_HEIGHT,
    MARGIN,
    ROW_GAP,
    ROW_HEIGHT,
    type Card,
    type Point
} from './cards'

const LOOP = 40
const LABEL_OFFSET = 10
// How far from the middle of a gap the lines sharing it run, all inside ROW_GAP.
const SPREAD = [0, 4, -4, 8, -8, 12, -12]

export interface Line {
    key: string
    path: string
    source: Point & { text: string }
    target: Point & { text: string }
}

// The side each end leaves its card by: 1 the right one, -1 the left one.
type Sides = [number, number]

interface Route {
    sides: (from: Card, to: Card) => Sides
    path: (from: Card, to: Card, start: Point, end: Point, sides: Sides) => string
}

const rowY = (card: Card, row: number) => card.y + HEADER_HEIGHT + row * ROW_HEIGHT + ROW_HEIGHT / 2

const edgeX = (card: Card, side: number) => (side > 0 ? card.x + CARD_WIDTH : card.x)

// The middles of the gaps of each column: above its first card, then below each one.
const gapsOf = (cards: Card[]): number[][] => {
    const gaps: number[][] = []
    for (const card of cards) {
        const column = columnOf(card)
        const above = gaps[column] ?? [MARGIN - ROW_GAP / 2]
        gaps[column] = [...above, card.y + card.height + ROW_GAP / 2]
    }
    return gaps
}

// The gap on the shortest way from y to the end; then the nearest to y, then the upper one.
const nearestGap = (gaps: number[], y: number, end: number) => {
    const detour = (gap: number) => Math.abs(gap - y) + Math.abs(gap - end)
    return gaps.reduce((best, gap) => {
        const order =
            detour(gap) - detour(best) || Math.abs(gap - y) - Math.abs(best - y) || gap - best
        return order < 0 ? gap : best
    })
}

// The height at which a line crosses a column it does not stop at.
type Crossing = (column: number, y: number, end: number) => number

const crossingsOf = (cards: Card[]): Crossing => {
    const gaps = gapsOf(cards)
    const taken = new Map<string, number>()
    return (column, y, end) => {
        const gap = nearestGap(gaps[column] ?? [MARGIN - ROW_GAP / 2], y, end)
        const place = `${column}:${gap}`
        const count = taken.get(place) ?? 0
        taken.set(place, count + 1)
        return gap + (SPREAD[count % SPREAD.length] ?? 0)
    }
}

// A cubic leaving and arriving flat, by the sides given.
const curve = (start: Point, end: Point, out: number, into: number, bend: number) =>
    `C ${start.x + out * bend} ${start.y}, ${end.x + into * bend} ${end.y}, ${end.x} ${end.y}`

// Between columns: a curve in each gutter, a level run through a gap of each column between.
const columnRoute = (cards: Card[]): Route => {
    const crossing = crossingsOf(cards)
    return {
        sides: (from, to) => {
            if (from.x < to.x) return [1, -1]
            if (from.x > to.x) return [-1, 1]
            return [1, 1]
        },
        path: (from, to, start, end, [out, into]) => {
            if (from === to) return `M ${start.x} ${start.y} ${curve(start, end, out, into, LOOP)}`
            const steps = [`M ${start.x} ${start.y}`]
            let at = start
            for (let column = columnOf(from) + out; column !== columnOf(to); column += out) {
                const y = crossing(column, at.y, end.y)
                const near = { x: columnX(column) + (out > 0 ? 0 : CARD_WIDTH), y }
                const far = { x: near.x + out * CARD_WIDTH, y }
                steps.push(curve(at, near, out, into, COLUMN_GAP / 2), `L ${far.x} ${far.y}`)
                at = far
            }
            steps.push(curve(at, end, out, into, COLUMN_GAP / 2))
            return steps.join(' ')
        }
    }
}

// Cards anywhere: one free curve, by the sides facing each other, or both right ones when they overlap.
const freeRoute: Route = {
    sides: (from, to) => {
        if (to.x >= from.x + CARD_WIDTH) return [1, -1]
        if (to.x + CARD_WIDTH <= from.x) return [-1, 1]
        return [1, 1]
    },
    path: (_from, _to, start, end, [out, into]) => {
        const origin = `M ${start.x} ${start.y}`
        if (out !== into) {
            const bend = Math.max(LOOP, Math.abs(end.x - start.x) / 2)
            return `${origin} ${curve(start, end, out, into, bend)}`
        }
        // Around the right of both cards, inside the margin of the drawing.
        const side = Math.max(start.x, end.x) + LOOP
        return `${origin} C ${side} ${start.y}, ${side} ${end.y}, ${end.x} ${end.y}`
    }
}

const lineOf = (from: Card, to: Card, row: number, route: Route): Omit<Line, 'key'> => {
    const sides = route.sides(from, to)
    const [out, into] = sides
    const start = { x: edgeX(from, out), y: rowY(from, row) }
    const end = { x: edgeX(to, into), y: rowY(to, 0) }
    const field = from.table.fields[row - 1]
    const targetText = field?.type === 'relations' ? 'N' : '1'
    return {
        path: route.path(from, to, start, end, sides),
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

const linesOf = (cards: Card[], route: Route): Line[] => {
    const byName = new Map(cards.map((card) => [card.name, card]))
    return cards.flatMap((card) =>
        card.table.fields.flatMap((field, index) => {
            const to = byName.get(targetOf(field))
            const key = `${card.name}.${field.name}`
            return to ? [{ key, ...lineOf(card, to, index + 1, route) }] : []
        })
    )
}

// Every card a key leaves or reaches is in a column: those alone have no line.
export const columnLines = (joined: Card[]) => linesOf(joined, columnRoute(joined))

export const freeLines = (cards: Card[]) => linesOf(cards, freeRoute)
