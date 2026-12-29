// Where the cards of the tables and the lines of their foreign keys are drawn.
import type { Places } from '@/api/diagram'
import type { Schema } from '@/api/schema'
import { bottomOf, CARD_WIDTH, MARGIN, type Card } from './cards'
import { columnLines, freeLines, type Line } from './lines'
import { placeCards, placeKept } from './placing'

export { CARD_WIDTH, HEADER_HEIGHT, ROW_HEIGHT, type Card, type Point } from './cards'
export type { Line } from './lines'

export interface Diagram {
    cards: Card[]
    lines: Line[]
    width: number
    height: number
}

const framed = (cards: Card[], lines: Line[]): Diagram => ({
    cards,
    lines,
    width: cards.reduce((edge, card) => Math.max(edge, card.x + CARD_WIDTH), 0) + MARGIN,
    height: bottomOf(cards) + MARGIN
})

export const layoutDiagram = ({ tables }: Schema, places: Places = {}): Diagram => {
    const sorted = new Map(Object.entries(tables).sort(([a], [b]) => (a < b ? -1 : 1)))
    const { joined, alone } = placeCards(sorted)
    const cards = [...joined, ...alone]
    if (!cards.some(({ name }) => Object.hasOwn(places, name))) {
        return framed(cards, columnLines(joined))
    }
    const kept = placeKept(cards, places)
    return framed(kept, freeLines(kept))
}
