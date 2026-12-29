import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import { emptyDraft, newField, type FieldDraft, type TableDraft } from '../draft'
import LinkMeaning from '../LinkMeaning.vue'

const NBSP = '\u00a0'

const setupDraft = (given: Partial<TableDraft> = {}): TableDraft => ({
    ...emptyDraft(),
    name: 'items',
    was: 'items',
    ...given
})

const setupField = (given: Partial<FieldDraft> = {}): FieldDraft => ({
    ...newField(),
    key: 1,
    name: 'price',
    type: 'relation',
    table: 'tags',
    plainBefore: { type: 'integer', choices: null, required: false, unique: false },
    original: { name: 'price', type: 'integer' },
    ...given
})

const warningOf = (draft: TableDraft, field: FieldDraft) =>
    mount(LinkMeaning, { props: { draft, field } }).text()

const LOST = `Les valeurs de «${NBSP}price${NBSP}» qui ne sont l’id d’aucun enregistrement de «${NBSP}tags${NBSP}» seront vidées${NBSP}; leur nombre s’affiche avant d’enregistrer.`

describe('the warning of a field made a key', () => {
    it('says which values are emptied, once the table is chosen', () => {
        expect(warningOf(setupDraft(), setupField())).toBe(LOST)
    })

    it('names the table itself when the key points at it', () => {
        const field = setupField({ own: true, table: '' })

        expect(warningOf(setupDraft(), field)).toBe(LOST.replaceAll('tags', 'items'))
    })

    it.each<[string, Partial<TableDraft>, Partial<FieldDraft>]>([
        ['a new field', {}, { original: null, plainBefore: null }],
        [
            'a key already saved',
            {},
            { original: { name: 'price', type: 'relation', table: 'tags' } }
        ],
        ['a table not created yet', { was: '' }, {}],
        ['no table chosen', {}, { table: '' }]
    ])('says nothing for %s', (_name, draft, field) => {
        expect(warningOf(setupDraft(draft), setupField(field))).toBe('')
    })
})
