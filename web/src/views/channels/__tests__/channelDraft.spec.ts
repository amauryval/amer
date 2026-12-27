import { describe, expect, it } from 'vitest'
import { parseExactJson } from '@/api/json'
import { makeTable } from '@/test/server'
import {
    channelDefinition,
    channelDraft,
    channelFingerprint,
    filterableFields,
    filterRow,
    placeProblems,
    publicChoices,
    sortableField,
    type ChannelDraft
} from '../channelDraft'

const table = makeTable({
    fields: [
        { name: 'title', type: 'text' },
        { name: 'count', type: 'integer' },
        { name: 'extra', type: 'json' },
        { name: 'others', type: 'relations', table: 'items' },
        { name: 'shape', type: '' }
    ],
    indexes: [{ fields: ['title'] }],
    api: true,
    public: { fields: ['extra', 'title'], where: { title: '' } },
    roles: { a: 'read' }
})

const definitionOf = (change: (draft: ChannelDraft) => void) => {
    const draft = channelDraft('items', table)
    change(draft)
    return channelDefinition(draft)
}

const addCondition = (field: string, text: string) => (draft: ChannelDraft) =>
    draft.where.push({ ...filterRow(field), text })

describe('channelDefinition', () => {
    it('gives back what was read when nothing was typed', () => {
        const { fields, indexes, api, public: rules, roles, realtime } = table

        expect(definitionOf(() => {})).toEqual({
            definition: { fields, indexes, api, public: rules, roles, realtime },
            problems: []
        })
    })

    it('keeps the order of the public fields, the new ones last', () => {
        const { definition } = definitionOf(
            (draft) => (draft.fields = ['created_at', 'count', 'title', 'extra'])
        )

        expect(definition.public?.fields).toEqual(['extra', 'title', 'count', 'created_at'])
    })

    it('withdraws the rules when the public reading is off', () => {
        expect(definitionOf((draft) => (draft.publicRead = false)).definition.public).toBeNull()
    })

    it('sends the roles and the realtime as they are typed', () => {
        const { definition } = definitionOf((draft) => {
            draft.roles.b = 'write'
            draft.realtime = true
        })

        expect(definition.roles).toEqual({ a: 'read', b: 'write' })
        expect(definition.realtime).toBe(true)
    })

    it('reads the value of a condition in the type of its field', () => {
        const { definition } = definitionOf(addCondition('count', '3'))

        expect(definition.public?.where).toEqual({ title: '', count: 3 })
    })

    it('keeps an integer beyond what a number holds', () => {
        const read = makeTable({
            fields: [{ name: 'count', type: 'integer' }],
            public: { fields: [], where: { count: parseExactJson('9007199254740993') } }
        })

        const { definition } = channelDefinition(channelDraft('items', read))
        expect(JSON.stringify(definition.public?.where)).toBe('{"count":9007199254740993}')
    })

    it.each([
        ['', 'required'],
        ['x', 'type']
    ])('refuses the condition %j instead of leaving it out', (text, code) => {
        expect(definitionOf(addCondition('count', text)).problems).toMatchObject([
            { path: 'public.where.count', code }
        ])
    })
})

describe('channelFingerprint', () => {
    it('tells a condition that has no value yet', () => {
        const draft = channelDraft('items', table)
        const before = channelFingerprint(draft)
        addCondition('count', '')(draft)

        expect(channelFingerprint(draft)).not.toBe(before)
    })

    it('tells a role whose right changed, and the realtime switched', () => {
        const draft = channelDraft('items', table)
        const before = channelFingerprint(draft)
        draft.roles.a = 'write'
        const roled = channelFingerprint(draft)
        draft.realtime = true

        expect(roled).not.toBe(before)
        expect(channelFingerprint(draft)).not.toBe(roled)
    })
})

describe('the fields', () => {
    it('offers to publish all those the API gives', () => {
        expect(publicChoices(table)).toEqual([
            'title',
            'count',
            'extra',
            'others',
            'created_at',
            'updated_at',
            '_version'
        ])
    })

    it('offers to filter on those that compare', () => {
        expect(filterableFields(table).map(({ name }) => name)).toEqual(['title', 'count'])
    })

    it('sorts the example on a public field that sorts', () => {
        expect(sortableField(table)).toBe('title')
        expect(sortableField(makeTable())).toBeUndefined()
    })
})

describe('placeProblems', () => {
    it.each([
        ['public.where.title', 'where'],
        ['public.fields.count', 'fields'],
        ['public.where.gone', 'other'],
        ['fields.title', 'other'],
        ['roles.a', 'roles'],
        ['roles.gone', 'other']
    ])('shows %s where it belongs', (path, place) => {
        const problem = { path, code: 'unknown', params: {} }
        const placed = placeProblems([problem], channelDraft('items', table))

        const shown = [
            ...(placed.where.size ? ['where'] : []),
            ...(placed.fields.size ? ['fields'] : []),
            ...(placed.roles.size ? ['roles'] : []),
            ...(placed.other.length ? ['other'] : [])
        ]
        expect(shown).toEqual([place])
    })
})
