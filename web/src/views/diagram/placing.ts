// Where the cards stand: by themselves in columns and a grid, or where they were moved.
import type { Places } from '@/api/diagram'
import type { TableDescription } from '@/api/schema'
import { targetOf } from '@/components/references'
import { bottomOf, columnX, heightOf, MARGIN, ROW_GAP, type Card } from './cards'

const GRID_COLUMNS = 4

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

// The linked cards in their columns, then the others below them.
export const placeCards = (tables: Map<string, TableDescription>) => {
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
    return { joined, alone }
}

// Each moved card at its place, the others in a grid below the lowest.
export const placeKept = (cards: Card[], places: Places): Card[] => {
    const placed = cards.flatMap((card) => {
        const place = Object.hasOwn(places, card.name) ? places[card.name] : undefined
        return place ? [{ ...card, x: place.x, y: place.y }] : []
    })
    const others = placeGrid(
        cards
            .filter((card) => !Object.hasOwn(places, card.name))
            .map(({ name, table }) => [name, table]),
        GRID_COLUMNS,
        placed.length > 0 ? bottomOf(placed) + ROW_GAP : MARGIN
    )
    const byName = new Map([...placed, ...others].map((card) => [card.name, card]))
    return cards.map((card) => byName.get(card.name) ?? card)
}
