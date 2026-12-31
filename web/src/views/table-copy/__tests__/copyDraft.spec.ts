import { describe, expect, it } from 'vitest'
import type { FileColumn } from '@/api/dataFiles'
import type { FieldType } from '@/api/schema'
import {
    copyRequest,
    nameFrom,
    proposedDraft,
    proposeShapes,
    type CopyDraft
} from '@/views/table-copy/copyDraft'

const column = (name: string, type: FieldType = 'text', srid?: number | null): FileColumn => ({
    name,
    type,
    found: type,
    ...(srid !== undefined && { srid })
})

const draftOf = (columns: FileColumn[], tables: string[] = []) =>
    proposedDraft('cities.csv', columns, tables)

const lineOf = (draft: CopyDraft, name: string) => {
    const line = draft.columns.find(({ column }) => column.name === name)
    if (!line) throw new Error(`no column ${name}`)
    return line
}

describe('the copy draft', () => {
    describe('the names', () => {
        it.each([
            ['Nom Été (2)', 'nom_ete_2'],
            ['2020', 'champ_2020'],
            ['', 'champ'],
            ['Œuf ß', 'oeuf_ss'],
            ['  Bonjour  ', 'bonjour']
        ])('makes of %j the name %s', (text, name) => {
            expect(nameFrom(text, 'champ')).toBe(name)
        })

        it('keeps at most 56 letters', () => {
            expect(nameFrom('a'.repeat(80), 'champ')).toBe('a'.repeat(56))
        })

        it('numbers the columns that take a name taken, the reserved names first', () => {
            const { columns } = draftOf([
                column('id'),
                column('created_at'),
                column('updated_at'),
                column('a'),
                column('A')
            ])

            expect(columns.map(({ name }) => name)).toEqual([
                'id_2',
                'created_at_2',
                'updated_at_2',
                'a',
                'a_2'
            ])
        })

        it('names the table after the file, avoiding the tables that exist', () => {
            expect(proposedDraft('Mes données.csv', [], []).name).toBe('mes_donnees')
            expect(proposedDraft('Mes données.csv', [], ['mes_donnees']).name).toBe('mes_donnees_2')
            expect(draftOf([], ['cities']).name).toBe('cities_2')
        })
    })

    describe('the columns proposed', () => {
        it('keeps every column, of its type, with the projection the file tells', () => {
            const { columns } = draftOf([column('geom', 'geometry', 4326), column('n', 'integer')])

            expect(columns).toMatchObject([
                {
                    taken: true,
                    type: 'geometry',
                    shape: 'point',
                    srid: '4326',
                    required: false,
                    unique: false
                },
                { taken: true, type: 'integer', srid: '', required: false, unique: false }
            ])
        })
    })

    describe('the request', () => {
        it('sends the name, the version and only the columns kept', () => {
            const draft = draftOf([column('title'), column('n', 'integer')])
            lineOf(draft, 'title').taken = false

            expect(copyRequest(draft, 3)).toEqual({
                version: 3,
                name: 'cities',
                fields: [
                    { column: 'n', name: 'n', type: 'integer', required: false, unique: false }
                ]
            })
        })

        it('sends the shape of a geometry only, and the unique where it is taken', () => {
            const draft = draftOf([column('geom', 'geometry'), column('title')])
            lineOf(draft, 'geom').shape = 'polygon'
            lineOf(draft, 'geom').unique = true
            lineOf(draft, 'title').unique = true

            expect(copyRequest(draft, 3).fields).toEqual([
                {
                    column: 'geom',
                    name: 'geom',
                    type: 'geometry',
                    required: false,
                    unique: false,
                    shape: 'polygon'
                },
                {
                    column: 'title',
                    name: 'title',
                    type: 'text',
                    required: false,
                    unique: true
                }
            ])
        })

        it('sends the projection typed when the file tells none', () => {
            const draft = draftOf([column('geom', 'geometry', null)])
            lineOf(draft, 'geom').srid = '3857'

            expect(copyRequest(draft, 3).fields[0]).toMatchObject({ srid: 3857 })
        })

        it('sends no projection when the file tells one', () => {
            const draft = draftOf([column('geom', 'geometry', 4326)])
            lineOf(draft, 'geom').srid = '3857'

            expect(copyRequest(draft, 3).fields[0]).not.toHaveProperty('srid')
        })

        it.each(['', '0', 'abc', '1.5'])('sends no projection for the code %j', (code) => {
            const draft = draftOf([column('geom', 'geometry', null)])
            lineOf(draft, 'geom').srid = code

            expect(copyRequest(draft, 3).fields[0]).not.toHaveProperty('srid')
        })

        it('sends the layer of the file with the copy, and no layer for a file', () => {
            const draft = draftOf([column('title')])

            expect(copyRequest(draft, 3, 'roads')).toMatchObject({ version: 3, layer: 'roads' })
            expect(copyRequest(draft, 3)).not.toHaveProperty('layer')
        })
    })

    describe('the shapes proposed', () => {
        it('takes the most frequent shape of the geometry', () => {
            const draft = draftOf([column('geom', 'geometry')])
            proposeShapes(draft, { geom: { point: 1, polygon: 3 } })

            expect(lineOf(draft, 'geom').shape).toBe('polygon')
        })

        it('keeps the shape chosen, and the shape of a column without a count', () => {
            const draft = draftOf([column('geom', 'geometry'), column('other', 'geometry')])
            lineOf(draft, 'geom').shape = 'point'
            lineOf(draft, 'geom').shapeChosen = true
            proposeShapes(draft, { geom: { polygon: 3 }, other: {} })

            expect(lineOf(draft, 'geom').shape).toBe('point')
            expect(lineOf(draft, 'other').shape).toBe('point')
        })
    })
})
