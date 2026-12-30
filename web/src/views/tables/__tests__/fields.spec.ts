import { type VueWrapper } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { FieldDefinition, TableDescription } from '@/api/schema'
import {
    inputLabelled,
    isShown,
    makeSchema,
    makeTable,
    openSchema,
    press,
    screenText,
    selectOf,
    setChecked,
    type,
    type Asked
} from '@/test/server'

const NEEDS_DEFAULT =
    'Un nouveau champ obligatoire a besoin d’une valeur par défaut, pour les enregistrements déjà là.'
const FILE_LATER =
    'Un nouveau champ fichier d’une table existante ne peut pas être obligatoire tout de suite.'

const GEOMETRY_LATER =
    'Un nouveau champ géométrie d’une table existante ne peut pas être obligatoire tout de suite.'
const CONVERSION = 'Une géométrie ne se convertit qu’en donnée structurée (JSON), et inversement.'
const title: FieldDefinition = { name: 'title', type: 'text' }
const area: FieldDefinition = { name: 'area', type: 'geometry', shape: 'point', srid: 4326 }

const sentFields = (changes: () => Asked[]) =>
    (changes().at(-1)?.body as { fields: unknown[] }).fields

const geometryOption = () => [...selectOf('Type').options].find(({ value }) => value === 'geometry')

describe('the fields of a saved table', () => {
    let mounted: VueWrapper | undefined

    afterEach(() => {
        mounted?.unmount()
        mounted = undefined
        vi.unstubAllGlobals()
    })

    const open = async (table: Partial<TableDescription> = {}) => {
        const page = await openSchema(
            '/tables/items',
            makeSchema({ items: makeTable({ fields: [], ...table }) })
        )
        mounted = page.wrapper
        return page
    }

    const addField = async (name: string) => {
        await press('Ajouter un champ')
        await type('Nom du champ', name)
    }

    it('says that a new required field needs a default, until one is set', async () => {
        await open()
        await addField('code')
        await setChecked('Obligatoire')

        expect(screenText()).toContain(NEEDS_DEFAULT)
        await type('Valeur par défaut', 'value')
        await type('Valeur par défaut saisie', 'x')

        expect(screenText()).not.toContain(NEEDS_DEFAULT)
    })

    it('takes an empty text as the default a new required field needs', async () => {
        await open()
        await addField('code')
        await setChecked('Obligatoire')
        await type('Valeur par défaut', 'empty')

        expect(screenText()).not.toContain(NEEDS_DEFAULT)
    })

    it('cannot make a new file field required', async () => {
        await open()
        await addField('pic')
        await type('Type', 'file')

        expect(screenText()).toContain(FILE_LATER)
        expect(inputLabelled('Obligatoire').disabled).toBe(true)
    })

    it('sends no default for a text with no default chosen', async () => {
        const { changes } = await open()
        await addField('code')
        await press('Enregistrer')

        expect(sentFields(changes)).toEqual([{ name: 'code', type: 'text' }])
    })

    it('sends an empty text as the default when Texte vide is chosen', async () => {
        const { changes } = await open()
        await addField('code')
        await press('Réglages du champ')
        await type('Valeur par défaut', 'empty')
        await press('Enregistrer')

        expect(sentFields(changes)).toEqual([{ name: 'code', type: 'text', default: '' }])
    })

    it('sends the value typed as the default', async () => {
        const { changes } = await open()
        await addField('code')
        await press('Réglages du champ')
        await type('Valeur par défaut', 'value')
        await type('Valeur par défaut saisie', 'hi')
        await press('Enregistrer')

        expect(sentFields(changes)).toEqual([{ name: 'code', type: 'text', default: 'hi' }])
    })

    it('keeps the empty text a saved text has as its default', async () => {
        const { changes } = await open({ fields: [{ name: 'note', type: 'text', default: '' }] })
        await type('Nom du champ', 'memo')
        await press('Enregistrer')

        expect(sentFields(changes)).toMatchObject([{ name: 'memo', type: 'text', default: '' }])
    })

    it('offers a saved geometry json and geometry only, and says why', async () => {
        await open({ fields: [area] })

        expect([...selectOf('Type').options].map(({ value }) => value)).toEqual([
            'json',
            'geometry'
        ])
        expect(screenText()).toContain(CONVERSION)
    })

    it('offers a saved field of another type geometry disabled, with its reason', async () => {
        await open({ fields: [title] })

        expect(geometryOption()?.disabled).toBe(true)
        expect(geometryOption()?.textContent.trim()).toBe('Géométrie (depuis du JSON seulement)')
    })

    it('offers a saved json geometry enabled', async () => {
        await open({ fields: [{ name: 'extra', type: 'json' }] })

        expect(geometryOption()?.disabled).toBe(false)
    })

    it('offers a new field geometry enabled', async () => {
        await open()
        await addField('area')

        expect(geometryOption()?.disabled).toBe(false)
    })

    it('opens the details of a new field when geometry is chosen', async () => {
        await open()
        await addField('area')
        expect(isShown('Code EPSG')).toBe(false)
        await type('Type', 'geometry')

        expect(isShown('Code EPSG')).toBe(true)
    })

    it('names the icon of a geometry by the shape chosen in its details', async () => {
        await open()
        await addField('area')
        await type('Type', 'geometry')
        expect(isShown('Géométrie\u00a0: Point')).toBe(true)
        await type('Forme', 'polygon')

        expect(isShown('Géométrie\u00a0: Polygone')).toBe(true)
        expect(isShown('Géométrie\u00a0: Point')).toBe(false)
    })

    it('gives a text field no shape icon, though its geometry draft held one', async () => {
        await open()
        await addField('title')
        await type('Type', 'geometry')
        await type('Type', 'text')

        expect(isShown('Texte')).toBe(true)
        expect(isShown('Géométrie\u00a0: Point')).toBe(false)
    })

    it('cannot make a new geometry required yet', async () => {
        await open()
        await addField('area')
        await type('Type', 'geometry')

        expect(screenText()).toContain(GEOMETRY_LATER)
        expect(inputLabelled('Obligatoire').disabled).toBe(true)
    })
})
