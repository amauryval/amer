import { flushPromises, type VueWrapper } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { FieldDefinition, TableDescription } from '@/api/schema'
import { jsonResponse } from '@/test/fixtures'
import {
    byLabel,
    dialog,
    inputLabelled,
    isShown,
    makeSchema,
    makeTable,
    NBSP,
    openPage,
    optionOf,
    pick,
    press,
    screenText,
    selectOf,
    serveSchema,
    setChecked,
    type
} from '@/test/server'

const title: FieldDefinition = { name: 'title', type: 'text' }
const price: FieldDefinition = { name: 'price', type: 'integer' }
const many = `plusieurs enregistrements de items (N${NBSP}→${NBSP}N)`
const one = `un seul enregistrement de items (N${NBSP}→${NBSP}1)`
const TARGET_OF_TAG = 'Quand un enregistrement de tags est supprimé (ON DELETE)'
const REQUIRED = 'Obligatoire (NOT NULL)'

const keyLine = (): ParentNode => byLabel('Supprimer la clé étrangère').closest('li') ?? document

describe('the links of a table', () => {
    let mounted: VueWrapper | undefined

    afterEach(() => {
        mounted?.unmount()
        mounted = undefined
        vi.unstubAllGlobals()
    })

    const open = async (
        path: string,
        problems: object[] = [],
        given: Partial<TableDescription> = {}
    ) => {
        const tags = makeTable({ fields: [title], ...given })
        const items = makeTable({
            fields: [
                { name: 'title', type: 'text' },
                { name: 'tag', type: 'relation', table: 'tags', on_delete: 'refuse' }
            ]
        })
        const server = serveSchema(makeSchema({ items, tags }), ({ method }) =>
            method === 'PUT' ? jsonResponse({ changes: true, lost: {}, problems }) : undefined
        )
        const page = await openPage(path)
        mounted = page.wrapper
        return server
    }

    const sentFields = (server: Awaited<ReturnType<typeof open>>) => {
        const body = server.changes()[0]?.body
        return typeof body === 'object' && body !== null && 'fields' in body ? body.fields : null
    }

    it('are offered as a type of field, and listed apart from the fields', async () => {
        await open('/tables/tags')

        expect(screenText()).toMatch(/id\s*Clé primaire/)
        expect(screenText()).toContain('Aucune clé étrangère.')
        const types = [...selectOf('Type').options].map(({ value }) => value)
        expect(types).toContain('relation')
        expect(types).not.toContain('relations')
    })

    it('are named after their table, open as soon as added', async () => {
        const server = await open('/tables/tags')
        await press('Ajouter une clé étrangère')
        await type('Table référencée', 'items')
        await press('Enregistrer')

        expect(sentFields(server)).toEqual([
            { name: 'title', type: 'text' },
            { name: 'items_id', type: 'relation', table: 'items', on_delete: 'refuse' }
        ])
    })

    it('are many to many when the count says so, named in the plural', async () => {
        const server = await open('/tables/tags')
        await press('Ajouter une clé étrangère')
        await type('Table référencée', 'items')
        await setChecked(many)
        await press('Enregistrer')

        expect(sentFields(server)).toEqual([
            { name: 'title', type: 'text' },
            { name: 'items_ids', type: 'relations', table: 'items', on_delete: 'refuse' }
        ])
    })

    it('follow the table and the count until a name is typed', async () => {
        const server = await open('/tables/tags')
        await press('Ajouter une clé étrangère')
        await type('Table référencée', 'items')
        await setChecked(many)
        await setChecked(one)
        await press('Enregistrer')

        expect(sentFields(server)).toEqual([
            { name: 'title', type: 'text' },
            { name: 'items_id', type: 'relation', table: 'items', on_delete: 'refuse' }
        ])
    })

    it('keep a name typed, whatever the table and the count', async () => {
        const server = await open('/tables/tags')
        await press('Ajouter une clé étrangère')
        await type('Table référencée', 'items')
        await type('Nom du champ', 'mine', keyLine())
        await setChecked(many)
        await press('Enregistrer')

        expect(sentFields(server)).toEqual([
            { name: 'title', type: 'text' },
            { name: 'mine', type: 'relations', table: 'items', on_delete: 'refuse' }
        ])
    })

    it('are numbered when the name of a field is taken', async () => {
        const server = await open('/tables/tags', [], {
            fields: [title, { name: 'items_id', type: 'text' }]
        })
        await press('Ajouter une clé étrangère')
        await type('Table référencée', 'items')
        await press('Enregistrer')

        expect(sentFields(server)).toEqual([
            { name: 'title', type: 'text' },
            { name: 'items_id', type: 'text' },
            { name: 'items_id_2', type: 'relation', table: 'items', on_delete: 'refuse' }
        ])
    })

    it('keep the name of a link in place when its table changes', async () => {
        const server = await open('/tables/items')
        await press('Réglages de la clé')
        await type('Table référencée', '(self)')
        await press('Enregistrer')

        expect(sentFields(server)).toMatchObject([{}, { name: 'tag', table: 'items' }])
    })

    it('follow the name of a new table linked to itself', async () => {
        const server = await open('/tables')
        await press('Créer une table')
        await type('Nom de la table', 'a')
        await press('Ajouter une clé étrangère')
        await type('Table référencée', '(self)')
        await type('Nom de la table', 'tags')
        await type('Nom de la table', '')
        await type('Nom de la table', 'ab')
        await press('Enregistrer')

        expect(sentFields(server)).toMatchObject([{ name: 'ab_id', table: 'ab' }])
    })

    it('are listed on the table they point at', async () => {
        await open('/tables/tags')

        expect(screenText()).toMatch(/Référencée par\s*items\.tag → tags\.id/)
    })

    it('tell what is missing until it is chosen', async () => {
        await open('/tables/tags', [{ path: 'fields.items.table', code: 'required' }])
        await press('Ajouter une clé étrangère')
        await type('Nom du champ', 'items', keyLine())
        await press('Enregistrer')
        expect(screenText()).toContain('Choisissez la table référencée')
        expect(dialog()).toBeNull()

        await type('Table référencée', 'items')
        await flushPromises()
        expect(screenText()).not.toContain('Choisissez la table référencée')
    })

    it('hold a field of the table as the key, and say what it empties', async () => {
        const server = await open('/tables/tags', [], { fields: [title, price] })
        await press('Ajouter une clé étrangère')
        await type('Table référencée', 'items')
        await pick('Champ', 'price')

        expect(screenText()).toContain('seront vidées')
        await press('Enregistrer')

        expect(sentFields(server)).toEqual([
            { name: 'title', type: 'text' },
            { name: 'price', type: 'relation', table: 'items', on_delete: 'refuse' }
        ])
    })

    it('restore the new field when Nouveau champ is picked again', async () => {
        const server = await open('/tables/tags', [], { fields: [title, price] })
        await press('Ajouter une clé étrangère')
        await type('Table référencée', 'items')
        await pick('Champ', 'price')
        await pick('Champ', 'Nouveau champ')
        await press('Enregistrer')

        expect(sentFields(server)).toEqual([
            { name: 'title', type: 'text' },
            { name: 'items_id', type: 'relation', table: 'items', on_delete: 'refuse' },
            { name: 'price', type: 'integer' }
        ])
    })

    it('offer as a field the plain fields only, after Nouveau champ', async () => {
        await open('/tables/tags', [], {
            fields: [
                title,
                { name: 'pics', type: 'file' },
                { name: 'docs', type: 'files' },
                { name: 'area', type: 'geometry', shape: 'point', srid: 4326 },
                price
            ]
        })
        await press('Ajouter une clé étrangère')

        expect([...selectOf('Champ').options].map((choice) => choice.textContent.trim())).toEqual([
            'Nouveau champ',
            'title',
            'price'
        ])
    })

    it('leaves out a saved geometry, retyped to json too', async () => {
        await open('/tables/tags', [], {
            fields: [{ name: 'area', type: 'geometry', shape: 'point', srid: 4326 }, title]
        })
        await type('Type', 'json')
        await press('Ajouter une clé étrangère')

        expect([...selectOf('Champ').options].map((choice) => choice.textContent.trim())).toEqual([
            'Nouveau champ',
            'title'
        ])
    })

    it('keep an index naming the field held as the key', async () => {
        const server = await open('/tables/tags', [], {
            fields: [title, price],
            indexes: [{ fields: ['title'] }]
        })
        await press('Ajouter une clé étrangère')
        await type('Table référencée', 'items')
        await pick('Champ', 'title')
        await press('Enregistrer')

        expect(server.changes()[0]?.body).toMatchObject({ indexes: [{ fields: ['title'] }] })
    })

    it('refuse an existing field as a many to many key', async () => {
        await open('/tables/tags')
        await press('Ajouter une clé étrangère')
        await type('Table référencée', 'items')
        await pick('Champ', 'title')

        expect(inputLabelled(many).disabled).toBe(true)
        expect(screenText()).toContain(
            `Un champ existant ne peut pas devenir une clé N${NBSP}→${NBSP}N.`
        )
    })

    it('become a key from the type of a field, open, and simple again with their former type', async () => {
        const server = await open('/tables/tags', [], { fields: [price, title] })
        await type('Type', 'relation')
        expect(isShown('Table référencée')).toBe(true)
        await press('En faire un champ simple')
        await setChecked('Obligatoire')
        await press('Enregistrer')

        expect(sentFields(server)).toEqual([
            { name: 'price', type: 'integer', required: true },
            { name: 'title', type: 'text' }
        ])
    })

    it('become simple as text with no table, from a saved key', async () => {
        const server = await open('/tables/items')
        await press('Réglages de la clé')
        await press('En faire un champ simple')
        await press('Enregistrer')

        expect(sentFields(server)).toEqual([
            { name: 'title', type: 'text' },
            { name: 'tag', type: 'text' }
        ])
    })

    it('say that a many to many key goes through many to one before it is simple', async () => {
        await open('/tables/tags', [], {
            fields: [
                title,
                { name: 'others', type: 'relations', table: 'items', on_delete: 'refuse' }
            ]
        })
        await press('Réglages de la clé')

        expect(isShown('En faire un champ simple')).toBe(false)
        expect(screenText()).toContain(
            `Une clé N${NBSP}→${NBSP}N ne devient pas un champ simple${NBSP}: passez-la d’abord en N${NBSP}→${NBSP}1 et enregistrez.`
        )
    })

    it('cannot be required yet for a new key of a saved table', async () => {
        await open('/tables/tags')
        await press('Ajouter une clé étrangère')

        expect(inputLabelled(REQUIRED, keyLine()).disabled).toBe(true)
        expect(screenText()).toContain(
            `Une nouvelle clé d’une table existante ne peut pas être obligatoire tout de suite${NBSP}: enregistrez-la, remplissez-la, puis rendez-la obligatoire.`
        )
    })

    it('can be required for a new key of a new table', async () => {
        await open('/tables')
        await press('Créer une table')
        await type('Nom de la table', 'a')
        await press('Ajouter une clé étrangère')

        expect(inputLabelled(REQUIRED, keyLine()).disabled).toBe(false)
    })

    it('exclude Obligatoire and Vider la clé, each with its reason', async () => {
        await open('/tables/items')
        await press('Réglages de la clé')
        await setChecked(REQUIRED)

        expect(optionOf(TARGET_OF_TAG, 'Vider la clé (SET NULL)').disabled).toBe(true)
        expect(screenText()).toContain('Une clé obligatoire ne peut pas être vidée.')

        await setChecked(REQUIRED, false)
        await pick(TARGET_OF_TAG, 'Vider la clé (SET NULL)')

        expect(inputLabelled(REQUIRED).disabled).toBe(true)
        expect(screenText()).toContain(
            'Une clé vidée à la suppression ne peut pas être obligatoire.'
        )
    })

    it('show the saved default of a key, which removing sends away', async () => {
        const server = await open('/tables/tags', [], {
            fields: [
                title,
                {
                    name: 'owner',
                    type: 'relation',
                    table: 'items',
                    on_delete: 'refuse',
                    default: 'abc'
                }
            ]
        })
        await press('Réglages de la clé')

        expect(screenText()).toContain('abc')
        await press('Retirer la valeur par défaut')
        expect(isShown('Retirer la valeur par défaut')).toBe(false)
        await press('Enregistrer')

        expect(sentFields(server)).toEqual([
            { name: 'title', type: 'text' },
            { name: 'owner', type: 'relation', table: 'items', on_delete: 'refuse' }
        ])
    })
})
