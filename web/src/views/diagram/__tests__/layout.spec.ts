import { describe, expect, it } from 'vitest'
import type { FieldDefinition } from '@/api/schema'
import { makeSchema, makeTable } from '@/test/server'
import { CARD_WIDTH, layoutDiagram } from '../layout'

const relation = (name: string, table: string, more: Partial<FieldDefinition> = {}) =>
    ({ name, type: 'relation', table, on_delete: 'refuse', ...more }) satisfies FieldDefinition

const layout = (tables: Record<string, FieldDefinition[]>) =>
    layoutDiagram(
        makeSchema(
            Object.fromEntries(
                Object.entries(tables).map(([name, fields]) => [name, makeTable({ fields })])
            )
        )
    )

const xOf = ({ cards }: ReturnType<typeof layout>, name: string) =>
    cards.find((card) => card.name === name)?.x ?? NaN

describe('layoutDiagram', () => {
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

    it('never overlaps two cards, whatever references what', () => {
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
        const overlaps = cards.filter((one, index) =>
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
        expect(overlaps).toEqual([])
        expect(cards.every((card) => card.x + CARD_WIDTH < width)).toBe(true)
        expect(cards.every((card) => card.y + card.height < height)).toBe(true)
    })
})
