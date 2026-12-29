import { describe, expect, it } from 'vitest'
import type { Places } from '@/api/diagram'
import type { FieldDefinition } from '@/api/schema'
import { makeSchema, makeTable } from '@/test/server'
import { CARD_WIDTH, type Card, layoutDiagram } from '../layout'

const relation = (name: string, table: string, more: Partial<FieldDefinition> = {}) =>
    ({ name, type: 'relation', table, on_delete: 'refuse', ...more }) satisfies FieldDefinition

const schemaOf = (tables: Record<string, FieldDefinition[]>) =>
    makeSchema(
        Object.fromEntries(
            Object.entries(tables).map(([name, fields]) => [name, makeTable({ fields })])
        )
    )

const layout = (tables: Record<string, FieldDefinition[]>, places?: Places) =>
    layoutDiagram(schemaOf(tables), places)

const xOf = ({ cards }: ReturnType<typeof layout>, name: string) =>
    cards.find((card) => card.name === name)?.x ?? NaN

// The points of a path made of absolute moves, level runs and cubics.
const pointsOf = (path: string) => {
    const points: { x: number; y: number }[] = []
    let at = { x: 0, y: 0 }
    for (const [, command, given = ''] of path.matchAll(/([MLC])([^MLC]*)/g)) {
        const n = given.split(/[ ,]+/).filter(Boolean).map(Number)
        const end = { x: n.at(-2) ?? NaN, y: n.at(-1) ?? NaN }
        const [x1 = at.x, y1 = at.y, x2 = end.x, y2 = end.y] = command === 'C' ? n : []
        const curve = (t: number, a: number, b: number, c: number, d: number) =>
            (1 - t) ** 3 * a + 3 * (1 - t) ** 2 * t * b + 3 * (1 - t) * t ** 2 * c + t ** 3 * d
        for (let step = command === 'M' ? 40 : 0; step <= 40; step++) {
            const t = step / 40
            points.push({ x: curve(t, at.x, x1, x2, end.x), y: curve(t, at.y, y1, y2, end.y) })
        }
        at = end
    }
    return points
}

const overlapping = (cards: Card[]) =>
    cards.filter((one, index) =>
        cards
            .slice(index + 1)
            .some(
                (other) =>
                    one.x < other.x + CARD_WIDTH &&
                    other.x < one.x + CARD_WIDTH &&
                    one.y < other.y + other.height &&
                    other.y < one.y + one.height
            )
    )

describe('layoutDiagram', () => {
    it('draws the automatic layout when no place is kept, or none for a name there is', () => {
        const tables = { a: [relation('b', 'b')], b: [], c: [] }

        expect(layout(tables, {})).toEqual(layout(tables))
        expect(layout(tables, { nope: { x: 10, y: 10 } })).toEqual(layout(tables))
    })

    it('places a table before all those it references', () => {
        const diagram = layout({
            a: [relation('b', 'b'), relation('c', 'c')],
            b: [relation('c', 'c')],
            c: []
        })

        expect(xOf(diagram, 'a')).toBeLessThan(xOf(diagram, 'b'))
        expect(xOf(diagram, 'b')).toBeLessThan(xOf(diagram, 'c'))
    })

    it.each([
        ['one to one', relation('b', 'b', { unique: true }), '1', '1'],
        ['several to one', relation('b', 'b'), 'N', '1'],
        ['several to several', relation('b', 'b', { type: 'relations' }), 'N', 'N']
    ])('tells %s at the ends of a line', (_, field, source, target) => {
        const { lines } = layout({ a: [field], b: [] })

        expect(lines).toMatchObject([
            { key: 'a.b', source: { text: source }, target: { text: target } }
        ])
    })

    it('draws a loop at the right of a table referencing itself', () => {
        const { cards, lines, width } = layout({ a: [relation('parent', 'a')] })
        const right = (cards[0]?.x ?? 0) + CARD_WIDTH

        expect(lines).toHaveLength(1)
        expect(lines[0]?.path.startsWith(`M ${right} `)).toBe(true)
        expect(width).toBeGreaterThan(right)
    })

    it('draws no line to a table that is not there', () => {
        expect(layout({ a: [relation('b', 'gone')] }).lines).toEqual([])
    })

    it('never overlaps two cards nor hides a line, whatever references what', () => {
        const names = Array.from({ length: 200 }, (_, index) => `t${index}`)
        const { cards, lines, width, height } = layout(
            Object.fromEntries(
                names.map((name, index) => [
                    name,
                    index % 5 === 0
                        ? []
                        : [1, 7, 31].map((step) =>
                              relation(`r${step}`, `t${(index * step + 1) % 200}`)
                          )
                ])
            )
        )

        expect(cards).toHaveLength(200)
        expect(lines).toHaveLength(480)
        expect(overlapping(cards)).toEqual([])
        const hidden = lines.filter(({ path }) =>
            pointsOf(path).some(
                ({ x, y }) =>
                    !(x >= 0 && x <= width && y >= 0 && y <= height) ||
                    cards.some(
                        (card) =>
                            x > card.x + 0.01 &&
                            x < card.x + CARD_WIDTH - 0.01 &&
                            y > card.y &&
                            y < card.y + card.height
                    )
            )
        )
        expect(hidden).toEqual([])
        expect(cards.every((card) => card.x + CARD_WIDTH < width)).toBe(true)
        expect(cards.every((card) => card.y + card.height < height)).toBe(true)
    })

    it.each([
        ['automatic', {}],
        ['placed', { b: { x: 700, y: 900 } }]
    ])('frames all the cards plus 48 when %s', (_, places) => {
        const { cards, width, height } = layout({ a: [relation('b', 'b')], b: [], c: [] }, places)

        expect(width).toBe(Math.max(...cards.map((card) => card.x + CARD_WIDTH)) + 48)
        expect(height).toBe(Math.max(...cards.map((card) => card.y + card.height)) + 48)
    })

    it('keeps the placed cards where they are, the others below the lowest, none overlapping', () => {
        const { cards } = layout(
            { a: [relation('b', 'b')], b: [], c: [], d: [] },
            { b: { x: 500, y: 40 }, d: { x: 0, y: 0 } }
        )
        const placed = cards.filter(({ name }) => name === 'b' || name === 'd')
        const others = cards.filter(({ name }) => name === 'a' || name === 'c')
        const lowest = Math.max(...placed.map(({ y, height }) => y + height))

        expect(cards).toEqual(
            expect.arrayContaining([
                expect.objectContaining({ name: 'b', x: 500, y: 40 }),
                expect.objectContaining({ name: 'd', x: 0, y: 0 })
            ])
        )
        expect(others).toHaveLength(2)
        expect(Math.min(...others.map(({ y }) => y))).toBeGreaterThanOrEqual(lowest)
        expect(overlapping(cards)).toEqual([])
    })

    it.each([-150, -40, 0, 40, 150])(
        'keeps every line between two cards one above the other inside the frame, offset %i',
        (offset) => {
            for (const places of [
                { a: { x: 300, y: 0 }, b: { x: 300 + offset, y: 400 } },
                { a: { x: 300, y: 400 }, b: { x: 300 + offset, y: 0 } }
            ]) {
                const { lines, width } = layout({ a: [relation('b', 'b')], b: [] }, places)

                expect(lines).toHaveLength(1)
                for (const { path } of lines) {
                    expect(pointsOf(path).every(({ x }) => x >= 0 && x <= width)).toBe(true)
                }
            }
        }
    )
})
