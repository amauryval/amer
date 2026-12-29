// What a card of a table is, and its sizes in the diagram.
import type { TableDescription } from '@/api/schema'

export const CARD_WIDTH = 256
export const HEADER_HEIGHT = 44
export const ROW_HEIGHT = 28
export const COLUMN_GAP = 96
export const ROW_GAP = 32
export const MARGIN = 48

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

export const heightOf = ({ fields }: TableDescription) =>
    HEADER_HEIGHT + (fields.length + 1) * ROW_HEIGHT

export const columnX = (column: number) => MARGIN + column * (CARD_WIDTH + COLUMN_GAP)

export const columnOf = ({ x }: Card) => (x - MARGIN) / (CARD_WIDTH + COLUMN_GAP)

export const bottomOf = (cards: Card[]) =>
    cards.reduce((bottom, card) => Math.max(bottom, card.y + card.height), 0)
