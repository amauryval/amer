import { describe, expect, it } from 'vitest'
import { BY_ROW, hitsOf, pickOf, type Hit, type Position } from '../picking'

const POINT = { type: 'Point', coordinates: [2, 46] }
const CLICKED: Position = [5, 44]

const feature = (
    properties: Record<string, unknown>,
    geometry: { type: string; coordinates?: unknown } = POINT
) => ({ properties, geometry })

const hit = (id: string, count = 1, at: Position = [2, 46]): Hit => ({ id, count, at })

describe('hitsOf', () => {
    it.each([
        ['no id', {}],
        ['an id that is no string', { id: 1 }],
        ['a row, not an id', { row: 3 }]
    ])('ignores an object with %s', (_, properties) => {
        expect(hitsOf([feature(properties)], CLICKED)).toEqual([])
    })

    it('counts an object alone as 1, at its own point', () => {
        expect(hitsOf([feature({ id: 'a' })], CLICKED)).toEqual([
            { id: 'a', count: 1, at: [2, 46] }
        ])
    })

    it('gives the count of a merged object', () => {
        expect(hitsOf([feature({ id: 'a', count: 3 })], CLICKED)).toEqual([
            { id: 'a', count: 3, at: [2, 46] }
        ])
    })

    it.each([
        [
            'a LineString',
            {
                type: 'LineString',
                coordinates: [
                    [0, 0],
                    [1, 1]
                ]
            }
        ],
        [
            'a Polygon',
            {
                type: 'Polygon',
                coordinates: [
                    [
                        [0, 0],
                        [1, 0],
                        [1, 1],
                        [0, 0]
                    ]
                ]
            }
        ]
    ])('places a hit on %s at the click', (_, geometry) => {
        expect(hitsOf([feature({ id: 'a' }, geometry)], CLICKED)).toEqual([
            { id: 'a', count: 1, at: CLICKED }
        ])
    })
})

describe('hitsOf named by row', () => {
    it('names an object by its row, as a string', () => {
        expect(hitsOf([feature({ row: 3 })], CLICKED, BY_ROW)).toEqual([
            { id: '3', count: 1, at: [2, 46] }
        ])
    })

    it('gives the count of a merged object named by its row', () => {
        expect(hitsOf([feature({ row: 3, count: 4 })], CLICKED, BY_ROW)).toEqual([
            { id: '3', count: 4, at: [2, 46] }
        ])
    })

    it.each([
        ['a row that is a string', { row: '3' }],
        ['an id', { id: 'a' }]
    ])('ignores an object with %s', (_, properties) => {
        expect(hitsOf([feature(properties)], CLICKED, BY_ROW)).toEqual([])
    })
})

describe('pickOf', () => {
    it('picks nothing without a hit', () => {
        expect(pickOf([], 10, 22)).toBeNull()
    })

    it('picks the distinct records hit', () => {
        expect(pickOf([hit('a'), hit('b')], 10, 22)).toEqual({ kind: 'records', ids: ['a', 'b'] })
    })

    it('counts a record hit twice once', () => {
        expect(pickOf([hit('a'), hit('a')], 10, 22)).toEqual({ kind: 'records', ids: ['a'] })
    })

    it('zooms in on a merged object by 3, at its position', () => {
        expect(pickOf([hit('a', 4, [2, 46])], 10, 22)).toEqual({
            kind: 'zoom',
            at: [2, 46],
            zoom: 13
        })
    })

    it('caps the zoom at the maximum', () => {
        expect(pickOf([hit('a', 4)], 20, 22)).toEqual({ kind: 'zoom', at: [2, 46], zoom: 22 })
    })

    it('zooms in on the merged object of the greatest count', () => {
        expect(pickOf([hit('a', 3, [1, 1]), hit('b', 9, [5, 5])], 10, 22)).toEqual({
            kind: 'zoom',
            at: [5, 5],
            zoom: 13
        })
    })

    it('stacks the merged object of the greatest count at the greatest zoom', () => {
        expect(pickOf([hit('a', 3), hit('b', 9)], 22, 22)).toEqual({
            kind: 'stacked',
            id: 'b',
            count: 9
        })
    })

    it('zooms in just under the maximum minus 0.5', () => {
        expect(pickOf([hit('a', 4)], 21.4, 22)).toEqual({ kind: 'zoom', at: [2, 46], zoom: 22 })
    })

    it.each([21.5, 22])('stacks a merged object at the zoom %s', (zoom) => {
        expect(pickOf([hit('a', 4)], zoom, 22)).toEqual({ kind: 'stacked', id: 'a', count: 4 })
    })
})
