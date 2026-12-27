import { describe, expect, it } from 'vitest'
import { parseExactJson } from '@/api/json'
import type { FieldDefinition } from '@/api/schema'
import { setupParisClock } from '@/test/fixtures'
import { localText, utcText } from '../instantText'
import { changesOf, differences, draftOf, rebase, type FormDraft } from '../recordValues'

const fields: FieldDefinition[] = [
    { name: 'title', type: 'text' },
    { name: 'count', type: 'integer' },
    { name: 'done', type: 'boolean' },
    { name: 'made_at', type: 'instant' },
    { name: 'others', type: 'relations', table: 'items' }
]

const record = {
    title: '',
    count: parseExactJson('9007199254740993'),
    done: false,
    made_at: '2026-01-31T10:00:00.123Z',
    others: ['a', 'b']
}

describe('changesOf', () => {
    setupParisClock()

    const original = () => draftOf(fields, record)
    const changed = (typed: FormDraft) => changesOf(fields, original(), { ...original(), ...typed })

    it('sends nothing of what was not typed', () => {
        expect(changed({})).toEqual({ values: {}, problems: [] })
    })

    it.each<[string, FormDraft, object]>([
        ['a text emptied', { count: '' }, { count: null }],
        ['a list emptied', { others: [] }, { others: [] }],
        ['a list in another order', { others: ['b', 'a'] }, { others: ['b', 'a'] }],
        ['a boolean', { done: 'true' }, { done: true }],
        [
            'an instant in the time of the device',
            { made_at: '2026-07-01T12:00:00' },
            { made_at: '2026-07-01T10:00:00.000Z' }
        ]
    ])('sends %s', (_name, typed, values) => {
        expect(changed(typed)).toEqual({ values, problems: [] })
    })

    it.each<[string, FormDraft]>([
        ['count', { count: 'x' }],
        ['made_at', { made_at: '2026-03-29T02:30:00' }]
    ])('refuses a %s that is no value', (path, typed) => {
        expect(changed(typed)).toMatchObject({ values: {}, problems: [{ path, code: 'type' }] })
    })
})

describe('instants', () => {
    setupParisClock()

    it('are shown in the time of the device and read back', () => {
        expect(localText('2026-07-01T10:00:05Z')).toBe('2026-07-01T12:00:05')
        expect(utcText('2026-07-01T12:00:05')).toBe('2026-07-01T10:00:05.000Z')
        expect(utcText('2026-07-01T12:00')).toBe('2026-07-01T10:00:00.000Z')
    })
})

describe('a conflict', () => {
    const original = { a: '1', b: '1', c: '1', d: '1' }
    const typed = { a: '2', b: '1', c: '2', d: '1' }
    const inPlace = { a: '3', b: '3', c: '2', d: '1' }

    it('keeps what was typed over what is in place', () => {
        expect(rebase(original, typed, inPlace)).toEqual({ a: '2', b: '3', c: '2', d: '1' })
    })

    it('shows the fields that differ', () => {
        const all = ['a', 'b', 'c', 'd'].map((name): FieldDefinition => ({ name, type: 'text' }))

        expect(differences(all, original, typed, inPlace).map(({ name }) => name)).toEqual([
            'a',
            'b'
        ])
    })
})
