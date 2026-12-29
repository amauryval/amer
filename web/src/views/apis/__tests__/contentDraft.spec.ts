import { describe, expect, it } from 'vitest'
import type { VersionContent, VersionTable } from '@/api/apis'
import { makeSchema, makeTable, NBSP } from '@/test/server'
import { aMainApi, aNamedApi, aSchema, aVersion, servedField, servedTable } from '@/test/apis'
import {
    contentDraft,
    contentOf,
    fingerprint,
    lossesOf,
    savedOf,
    tableDraft
} from '@/views/apis/contentDraft'

const ALL = ['read', 'create', 'update', 'delete']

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

const draftOf = (tables: VersionTable[]) =>
    contentDraft(aSchema(), 'shop', 'v1', { on: true, deprecated: false, tables })

const fingerprintOf = (fields: ReturnType<typeof servedField>[]) =>
    fingerprint(draftOf([servedTable('items', fields)]))

describe('the draft of an API version', () => {
    describe('a table', () => {
        it('serves every field of a table added, under its own name, reading alone', () => {
            expect(tableDraft(aSchema(), 'items')).toEqual({
                table: 'items',
                name: 'items',
                closed: false,
                allows: ['read'],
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

        it('keeps the name given, the operations and the fields served under their names', () => {
            const draft = tableDraft(
                aSchema(),
                'items',
                servedTable('items', [servedField('titre', 'title')], 'articles', [
                    'read',
                    'update'
                ])
            )

            expect(draft).toEqual({
                table: 'items',
                name: 'articles',
                closed: false,
                allows: ['read', 'update'],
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
            const draft = contentDraft(aSchema(), 'main', 'v1', {
                on: false,
                deprecated: false,
                tables: [servedTable('items', [servedField('titre', 'title')], 'articles')]
            })

            expect(draft).toEqual({
                api: 'main',
                version: 'v1',
                isNew: false,
                on: false,
                deprecated: false,
                tables: [
                    {
                        table: 'items',
                        name: 'articles',
                        closed: false,
                        allows: ALL,
                        fields: itemsFields({ name: 'title', served: true })
                    }
                ]
            })
        })

        it('keeps only the fields served, under their names', () => {
            const draft = draftOf([
                servedTable('items', [servedField('titre', 'title')], 'articles')
            ])

            expect(contentOf(draft)).toEqual({
                on: true,
                deprecated: false,
                tables: [servedTable('items', [servedField('titre', 'title')], 'articles')]
            })
        })

        it('keeps a table added with all its fields, reading alone', () => {
            const draft = {
                ...draftOf([]),
                tables: [tableDraft(aSchema(), 'comments')]
            }

            expect(contentOf(draft).tables).toEqual([
                servedTable('comments', [servedField('texte'), servedField('statut')], 'comments', [
                    'read'
                ])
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

        it('changes its fingerprint when an operation is allowed or not', () => {
            const all = fingerprint(draftOf([servedTable('items', [servedField('titre')])]))
            const readOnly = fingerprint(
                draftOf([servedTable('items', [servedField('titre')], 'items', ['read'])])
            )

            expect(readOnly).not.toBe(all)
        })
    })

    describe('the saved content of an API', () => {
        it('is the tables of a named API current version', () => {
            const tables = [servedTable('items', [servedField('titre')])]

            expect(savedOf(aNamedApi({ tables }), '')).toEqual({
                on: true,
                deprecated: false,
                tables,
                last_used_at: null
            })
        })

        it('is the tables served by the current version of the main API', () => {
            expect(savedOf(aMainApi(), '')).toEqual({
                on: true,
                deprecated: false,
                tables: aMainApi().tables,
                last_used_at: null
            })
        })

        it('is a frozen version, with its switch and its deprecation', () => {
            const api = aMainApi({
                versions: [
                    aVersion({
                        name: 'v1',
                        on: false,
                        deprecated_at: '2026-06-01T10:00:00Z',
                        last_used_at: '2026-12-28T10:00:00Z'
                    })
                ]
            })

            expect(savedOf(api, 'v1')).toEqual({
                on: false,
                deprecated: true,
                tables: [],
                last_used_at: '2026-12-28T10:00:00Z'
            })
        })
    })

    describe('the losses of a change', () => {
        const content = (tables: VersionTable[], on = true): VersionContent => ({
            on,
            deprecated: false,
            tables
        })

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

        it('tells an operation no longer allowed', () => {
            const before = content([servedTable('items', [servedField('titre')])])
            const after = content([
                servedTable('items', [servedField('titre')], 'items', ['read', 'create', 'update'])
            ])

            expect(lossesOf(before, after)).toEqual([
                `La table «${NBSP}items${NBSP}» ne permet plus «${NBSP}Supprimer${NBSP}».`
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
