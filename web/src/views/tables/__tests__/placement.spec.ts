import { describe, expect, it } from 'vitest'
import { draftOf } from '../draft'
import { placeProblems } from '../placement'

const draft = () =>
    draftOf('items', {
        fields: [
            { name: 'a', type: 'text' },
            { name: 'b', type: 'boolean' },
            { name: 'b', type: 'integer' }
        ],
        indexes: [{ fields: ['a'] }],
        api: false,
        public: null
    })

const place = (path: string) => {
    const table = draft()
    const problem = { path, code: 'required', params: {} }
    const placed = placeProblems([problem], table)
    return {
        name: placed.name.length,
        fields: table.fields.map((field) => Object.keys(placed.fields.get(field.key) ?? {})),
        indexes: table.indexes.map((index) => placed.indexes.get(index.key)?.length ?? 0),
        other: placed.other.length
    }
}

const nowhere = { name: 0, fields: [[], [], []], indexes: [0], other: 0 }

describe('placeProblems', () => {
    it.each([
        ['fields.a', { fields: [['row'], [], []] }],
        ['fields.a.pattern', { fields: [['pattern'], [], []] }],
        ['fields.a.type', { fields: [['row'], [], []] }],
        ['public.fields.a', { fields: [['row'], [], []] }],
        ['public.where.a', { fields: [['row'], [], []] }],
        ['fields.b', { fields: [[], ['row'], ['row']] }],
        ['fields.b.min', { fields: [[], ['row'], ['min']] }],
        ['indexes.0', { indexes: [1] }],
        ['indexes.4', { other: 1 }],
        ['public.where.gone', { other: 1 }],
        ['name', { name: 1 }],
        ['was', { name: 1 }],
        ['', { other: 1 }]
    ])('shows %j where it belongs', (path, expected) => {
        expect(place(path)).toEqual({ ...nowhere, ...expected })
    })

    it('shows the shape problem of a geometry on its shape', () => {
        const table = draftOf('items', {
            fields: [{ name: 'g', type: 'geometry', shape: 'point', srid: 4326 }],
            indexes: [],
            api: false,
            public: null
        })
        const placed = placeProblems([{ path: 'fields.g', code: 'shape', params: {} }], table)
        expect(
            table.fields.map((field) => Object.keys(placed.fields.get(field.key) ?? {}))
        ).toEqual([['shape']])
    })
})
