import { describe, expect, it } from 'vitest'
import type { FieldDefinition, TableDefinition } from '@/api/schema'
import { draftOf, emptyDraft, newField, removeField, type TableDraft } from '../draft'
import { fingerprint, nameProblems, tableDefinition } from '../tableDefinition'

const everything: TableDefinition = {
    fields: [
        {
            name: 'title',
            type: 'text',
            required: true,
            unique: true,
            pattern: '[a-z]+',
            min: 2,
            max: 9,
            values: ['a', 'b'],
            default: 'a'
        },
        { name: 'count', type: 'integer', default: 'abs(-1)', values: [1, 2] },
        { name: 'made_at', type: 'instant', default: 'CURRENT_TIMESTAMP' },
        { name: 'empty', type: 'text', default: '' },
        { name: 'extra', type: 'json', default: { a: 1 } },
        { name: 'parent', type: 'relation', table: 'items', on_delete: 'empty' },
        { name: 'others', type: 'relations', table: 'items', on_delete: 'refuse' },
        { name: 'shape', type: '' }
    ],
    indexes: [{ fields: ['title', 'count'], unique: true }, { fields: ['created_at'] }],
    api: true,
    public: { fields: ['title', 'count'], where: { title: 'a' } }
}

const fieldOf = (draft: TableDraft, name: string) => {
    const field = draft.fields.find((candidate) => candidate.name === name)
    if (!field) throw new Error(`no field ${name}`)
    return field
}

const definitionOf = (change: (draft: TableDraft) => void) => {
    const draft = draftOf('items', everything)
    change(draft)
    return tableDefinition(draft)
}

const fieldDefinitionOf = (field: Partial<ReturnType<typeof newField>>) => {
    const draft = { ...emptyDraft(), fields: [{ ...newField(), name: 'a', ...field }] }
    const { definition, problems } = tableDefinition(draft)
    return { field: definition.fields[0], problems }
}

describe('tableDefinition', () => {
    it('gives back what was read when nothing was typed', () => {
        expect(definitionOf(() => {})).toEqual({ definition: everything, problems: [] })
    })

    it('renames a field in the indexes and the public rules', () => {
        const { definition } = definitionOf((draft) => (fieldOf(draft, 'title').name = 'label'))

        expect(definition.fields[0]).toMatchObject({ name: 'label', was: 'title' })
        expect(definition.indexes[0]).toEqual({ fields: ['label', 'count'], unique: true })
        expect(definition.public).toEqual({ fields: ['label', 'count'], where: { label: 'a' } })
    })

    it('follows two fields exchanging their names', () => {
        const { definition } = definitionOf((draft) => {
            const [title, count] = [fieldOf(draft, 'title'), fieldOf(draft, 'count')]
            title.name = 'count'
            count.name = 'title'
        })

        expect(definition.public).toEqual({ fields: ['count', 'title'], where: { count: 'a' } })
    })

    it('withdraws a deleted field from everything but the publication filter', () => {
        const { definition } = definitionOf((draft) =>
            removeField(draft, fieldOf(draft, 'title').key)
        )

        expect(definition.fields.map((field) => field.name)).not.toContain('title')
        expect(definition.indexes).toEqual([{ fields: ['created_at'] }])
        expect(definition.public).toEqual({ fields: ['count'], where: { title: 'a' } })
    })

    it('refuses that another field takes the filter of a deleted one', () => {
        const { problems } = definitionOf((draft) => {
            removeField(draft, fieldOf(draft, 'title').key)
            fieldOf(draft, 'empty').name = 'title'
        })

        expect(problems).toEqual([{ path: 'public.where.title', code: 'unknown', params: {} }])
    })

    it('sends only the properties the type takes', () => {
        const { definition } = definitionOf((draft) => (fieldOf(draft, 'title').type = 'boolean'))

        expect(definition.fields[0]).toEqual({
            name: 'title',
            type: 'boolean',
            required: true,
            unique: true,
            default: 'a'
        })
    })

    it.each<[string, Partial<ReturnType<typeof newField>>, Partial<FieldDefinition>]>([
        ['a number', { type: 'integer', defaultText: '3' }, { default: 3 }],
        ['bounds', { type: 'decimal', minText: '0.5', maxText: '2' }, { min: 0.5, max: 2 }],
        ['allowed values', { type: 'integer', choices: ['1', '2'] }, { values: [1, 2] }],
        ['a list of text', { type: 'text', choices: ['a', ' b'] }, { values: ['a', ' b'] }],
        [
            'a relation',
            { type: 'relation', table: 'b', onDelete: 'cascade' },
            { table: 'b', on_delete: 'cascade' }
        ]
    ])('reads %s typed', (_name, typed, expected) => {
        const { field, problems } = fieldDefinitionOf(typed)

        expect(problems).toEqual([])
        expect(field).toEqual({ name: 'a', type: typed.type, ...expected })
    })

    it.each<[string, Partial<ReturnType<typeof newField>>]>([
        ['default', { type: 'integer', defaultText: 'x' }],
        ['min', { type: 'text', minText: 'x' }],
        ['max', { type: 'decimal', maxText: 'x' }],
        ['values', { type: 'integer', choices: ['1', 'x'] }],
        ['default', { type: 'json', defaultText: '{a}' }]
    ])('tells a %s that is no value', (property, typed) => {
        expect(fieldDefinitionOf(typed).problems).toMatchObject([
            { path: `fields.a.${property}`, code: 'type' }
        ])
    })

    it.each<[string, Partial<ReturnType<typeof newField>>, string]>([
        ['an empty line', { type: 'text', choices: ['a', ''] }, 'choices'],
        ['a choice twice', { type: 'text', choices: ['a', 'a'] }, 'choices'],
        ['no choice', { type: 'text', choices: [] }, 'noChoice']
    ])('refuses a list with %s', (_name, typed, code) => {
        expect(fieldDefinitionOf(typed).problems).toContainEqual({
            path: 'fields.a.values',
            code,
            params: {}
        })
    })
})

describe('a geometry field', () => {
    it('is sent with its shape and its projection, and no unique nor default', () => {
        const { field, problems } = fieldDefinitionOf({
            type: 'geometry',
            shape: 'linestring',
            srid: '2154',
            unique: true,
            defaultText: 'x'
        })

        expect(problems).toEqual([])
        expect(field).toEqual({ name: 'a', type: 'geometry', shape: 'linestring', srid: 2154 })
    })

    it('refuses an empty projection', () => {
        expect(fieldDefinitionOf({ type: 'geometry', srid: '' }).problems).toEqual([
            { path: 'fields.a.srid', code: 'required', params: {} }
        ])
    })

    it.each(['abc', '4.5'])('refuses the projection %s, which is no whole number', (srid) => {
        expect(fieldDefinitionOf({ type: 'geometry', srid }).problems).toEqual([
            { path: 'fields.a.srid', code: 'type', params: { type: 'integer' } }
        ])
    })

    it('reads its shape and its projection from the definition', () => {
        const area: FieldDefinition = {
            name: 'area',
            type: 'geometry',
            shape: 'linestring',
            srid: 2154
        }
        const draft = draftOf('items', { fields: [area], indexes: [], api: false, public: null })

        expect(fieldOf(draft, 'area')).toMatchObject({ shape: 'linestring', srid: '2154' })
        expect(tableDefinition(draft).definition.fields).toEqual([area])
    })

    it('proposes a point in WGS 84 to a new field', () => {
        expect(newField()).toMatchObject({ shape: 'point', srid: '4326' })
    })
})

describe('fingerprint', () => {
    it('is the same again once a change is undone by hand', () => {
        const draft = draftOf('items', everything)
        const before = fingerprint(draft)
        fieldOf(draft, 'title').pattern = 'x'

        expect(fingerprint(draft)).not.toBe(before)
        fieldOf(draft, 'title').pattern = '[a-z]+'
        expect(fingerprint(draft)).toBe(before)
    })
})

describe('nameProblems', () => {
    it.each([
        ['', 'required'],
        ['Items', 'unique'],
        ['..', 'pattern']
    ])('refuses %j', (name, code) => {
        expect(nameProblems(name, ['items'])).toMatchObject([{ path: 'name', code }])
    })

    it('takes a new name', () => {
        expect(nameProblems('b', ['items'])).toEqual([])
    })
})
