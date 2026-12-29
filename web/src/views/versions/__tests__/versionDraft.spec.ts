import { describe, expect, it } from 'vitest'
import { makeSchema, makeTable, NBSP } from '@/test/server'
import { aSchema, aVersion, servedField, servedTable } from '@/test/versions'
import {
    contentOf,
    fingerprint,
    lossesOf,
    tableDraft,
    versionDraft
} from '@/views/versions/versionDraft'

const itemsFields = (
    titre: { name: string; served: boolean } = { name: 'titre', served: true }
) => [
    {
        field: 'titre',
        type: 'text',
        needed: true,
        served: titre.served,
        name: titre.name
    },
    { field: 'nom', type: 'text', needed: false, served: false, name: 'nom' }
]

const fingerprintOf = (fields: ReturnType<typeof servedField>[]) =>
    fingerprint(versionDraft(aSchema(), aVersion({ tables: [servedTable('items', fields)] })))

describe('the draft of a version', () => {
    describe('a table', () => {
        it('serves every field of a table added, under its own name', () => {
            expect(tableDraft(aSchema(), 'items')).toEqual({
                table: 'items',
                name: 'items',
                closed: false,
                fields: [
                    { field: 'titre', type: 'text', needed: true, served: true, name: 'titre' },
                    { field: 'nom', type: 'text', needed: false, served: true, name: 'nom' }
                ]
            })
        })

        it('closes a table whose API is off', () => {
            expect(tableDraft(aSchema(), 'archive').closed).toBe(true)
            expect(tableDraft(aSchema(), 'items').closed).toBe(false)
        })

        it('leaves out the fields that are no part of the API', () => {
            const schema = makeSchema({
                items: makeTable({
                    api: true,
                    fields: [
                        { name: 'titre', type: 'text' },
                        { name: 'vrac', type: '' }
                    ]
                })
            })

            expect(tableDraft(schema, 'items').fields.map(({ field }) => field)).toEqual(['titre'])
        })

        it('keeps the name given and the fields served under their names', () => {
            const draft = tableDraft(
                aSchema(),
                'items',
                servedTable('items', [servedField('titre', 'title')], 'articles')
            )

            expect(draft).toEqual({
                table: 'items',
                name: 'articles',
                closed: false,
                fields: [
                    { field: 'titre', type: 'text', needed: true, served: true, name: 'title' },
                    { field: 'nom', type: 'text', needed: false, served: false, name: 'nom' }
                ]
            })
        })

        it('does not need a field that has a default', () => {
            const draft = tableDraft(aSchema(), 'comments')

            expect(draft.fields.find(({ field }) => field === 'statut')?.needed).toBe(false)
        })
    })

    describe('a version', () => {
        it('opens each table as it is served', () => {
            const draft = versionDraft(
                aSchema(),
                aVersion({
                    name: 'v1',
                    on: false,
                    tables: [servedTable('items', [servedField('titre', 'title')], 'articles')]
                })
            )

            expect(draft).toEqual({
                name: 'v1',
                on: false,
                deprecated: false,
                tables: [
                    {
                        table: 'items',
                        name: 'articles',
                        closed: false,
                        fields: itemsFields({ name: 'title', served: true })
                    }
                ]
            })
        })

        it('keeps only the fields served, under their names', () => {
            const draft = versionDraft(
                aSchema(),
                aVersion({
                    tables: [servedTable('items', [servedField('titre', 'title')], 'articles')]
                })
            )

            expect(contentOf(draft)).toEqual({
                on: true,
                deprecated: false,
                tables: [servedTable('items', [servedField('titre', 'title')], 'articles')]
            })
        })

        it('keeps a table added with all its fields', () => {
            const draft = {
                ...versionDraft(aSchema(), aVersion()),
                tables: [tableDraft(aSchema(), 'comments')]
            }

            expect(contentOf(draft).tables).toEqual([
                servedTable('comments', [servedField('texte'), servedField('statut')])
            ])
        })

        it('has the same fingerprint for the same content', () => {
            expect(fingerprintOf([servedField('titre')])).toBe(
                fingerprintOf([servedField('titre')])
            )
        })

        it('changes its fingerprint when a field is served or renamed', () => {
            const titre = fingerprintOf([servedField('titre')])

            expect(fingerprintOf([servedField('titre'), servedField('nom')])).not.toBe(titre)
            expect(fingerprintOf([servedField('titre', 'title')])).not.toBe(titre)
        })
    })

    describe('the losses of a change', () => {
        const content = (tables: ReturnType<typeof servedTable>[], on = true) => ({ on, tables })

        it('tells nothing when things are only added', () => {
            const before = content([servedTable('items', [servedField('titre')])])
            const after = content([
                servedTable('items', [servedField('titre'), servedField('nom')]),
                servedTable('comments', [servedField('texte')])
            ])

            expect(lossesOf(before, after)).toEqual([])
        })

        it('tells a table left out', () => {
            const before = content([servedTable('items', [servedField('titre')])])

            expect(lossesOf(before, content([]))).toEqual([
                `La table «${NBSP}items${NBSP}» n’est plus servie.`
            ])
        })

        it('tells a table renamed', () => {
            const before = content([servedTable('items', [servedField('titre')])])
            const after = content([servedTable('items', [servedField('titre')], 'articles')])

            expect(lossesOf(before, after)).toEqual([
                `La table «${NBSP}items${NBSP}» devient «${NBSP}articles${NBSP}».`
            ])
        })

        it('tells a field renamed, and a field left out', () => {
            const before = content([
                servedTable('items', [servedField('titre'), servedField('nom')])
            ])
            const after = content([servedTable('items', [servedField('titre', 'title')])])

            expect(lossesOf(before, after)).toEqual([
                `Le champ «${NBSP}titre${NBSP}» de «${NBSP}items${NBSP}» devient «${NBSP}title${NBSP}».`,
                `Le champ «${NBSP}nom${NBSP}» de «${NBSP}items${NBSP}» n’est plus servi.`
            ])
        })
    })
})
