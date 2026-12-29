import { flushPromises, type VueWrapper } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { FieldDefinition } from '@/api/schema'
import { t } from '@/i18n/text'
import { card, pull, stubDrops, unstubDrops } from '@/test/diagram'
import { jsonResponse } from '@/test/fixtures'
import {
    accept,
    byLabel,
    dialog,
    isPlan,
    isShown,
    makeSchema,
    makeTable,
    openSchema,
    plan,
    press,
    readsOf,
    screenText,
    type
} from '@/test/server'

const EDIT = 'Modifier items'
const CREATE = 'Créer une table'
const CLOSE = 'Fermer le panneau'
const HANDLE = 'Créer une clé étrangère depuis items'
const NAME = t('tables.name')

const title: FieldDefinition = { name: 'title', type: 'text' }
const key: FieldDefinition = {
    name: 'tags_id',
    type: 'relation',
    table: 'tags',
    on_delete: 'refuse'
}

const schemaWith = (fields: FieldDefinition[]) =>
    makeSchema({
        items: makeTable({ fields }),
        shop_orders: makeTable({
            component: 'shop',
            fields: [{ name: 'item', type: 'relation', table: 'items', on_delete: 'refuse' }]
        }),
        tags: makeTable()
    })

describe('the table panel of the diagram', () => {
    let mounted: VueWrapper | undefined

    beforeEach(stubDrops)

    afterEach(() => {
        mounted?.unmount()
        mounted = undefined
        unstubDrops()
        vi.unstubAllGlobals()
    })

    const setup = async (schema = schemaWith([title]), answer = accept) => {
        const server = await openSchema('/diagram', schema, answer)
        mounted = server.wrapper
        return server
    }

    const panel = () => document.querySelector('aside')

    const valueOf = (label: string) => {
        const input = byLabel(label)
        if (!(input instanceof HTMLInputElement)) throw new Error(`${label} is no input`)
        return input.value
    }

    const inputValues = () =>
        [...(panel()?.querySelectorAll('input') ?? [])].map((input) => input.value)

    const saveLink = async () => {
        const link = dialog()
        if (!link) throw new Error('no link dialog')
        byLabel('Enregistrer', link).click()
        await flushPromises()
    }

    it('opens the panel of a table from the button of its card, with its name and fields', async () => {
        await setup()
        await press(EDIT)

        expect(panel()?.getAttribute('aria-label')).toBe('items')
        expect(valueOf(NAME)).toBe('items')
        expect(inputValues()).toContain('title')
    })

    it('gives no button of the panel to the table of a component', async () => {
        await setup()

        expect(isShown(EDIT)).toBe(true)
        expect(isShown('Modifier shop_orders')).toBe(false)
    })

    it('opens a new table from the toolbar', async () => {
        await setup()
        await press(CREATE)

        expect(panel()?.getAttribute('aria-label')).toBe('Nouvelle table')
    })

    it('opens a new table from the empty state when there is no table', async () => {
        await setup(makeSchema({}))
        await press(CREATE)

        expect(panel()?.getAttribute('aria-label')).toBe('Nouvelle table')
    })

    it('closes at once when nothing is typed', async () => {
        await setup()
        await press(EDIT)
        await press(CLOSE)

        expect(panel()).toBeNull()
        expect(dialog()).toBeNull()
    })

    it('asks before closing while something is typed, and keeps it when refused', async () => {
        await setup()
        await press(EDIT)
        await type(NAME, 'renamed')
        await press(CLOSE)

        expect(screenText()).toContain('Les abandonner')
        await press('Annuler')

        expect(panel()).not.toBeNull()
        expect(valueOf(NAME)).toBe('renamed')
    })

    it('closes and drops what is typed when it is abandoned', async () => {
        await setup()
        await press(EDIT)
        await type(NAME, 'renamed')
        await press(CLOSE)
        await press('Confirmer')

        expect(panel()).toBeNull()
    })

    it('asks before opening the panel of another table while something is typed', async () => {
        await setup()
        await press(EDIT)
        await type(NAME, 'renamed')
        await press('Modifier tags')

        expect(screenText()).toContain('Les abandonner')
        await press('Annuler')

        expect(panel()?.getAttribute('aria-label')).toBe('items')
        expect(valueOf(NAME)).toBe('renamed')
    })

    it('asks before the key handle is clicked while something is typed, and keeps it when refused', async () => {
        await setup()
        await press(EDIT)
        await type(NAME, 'renamed')
        await press(HANDLE)

        expect(screenText()).toContain('Les abandonner')
        await press('Annuler')

        expect(isShown('Table référencée')).toBe(false)
        expect(valueOf(NAME)).toBe('renamed')
    })

    it('shows the key saved from a card in the clean panel open on its table', async () => {
        const server = await setup()
        await press(EDIT)
        await pull(HANDLE, card('tags'))

        expect(panel()?.textContent).not.toContain('tags_id')

        server.served.schema = schemaWith([title, key])
        await saveLink()

        expect(server.changes().map(({ url }) => url)).toEqual([
            '/api/schema/tables/items?dry_run=true',
            '/api/schema/tables/items'
        ])
        expect(panel()?.textContent).toContain('tags_id')
    })

    it('creates a named table, then shows it in the panel', async () => {
        const server = await setup()
        await press(CREATE)
        await press('Enregistrer')

        expect(screenText()).toContain('Obligatoire.')
        expect(server.changes()).toEqual([])

        await type(NAME, 'b')
        await press('Ajouter un champ')
        await type('Nom du champ', 'title')
        server.served.schema = makeSchema({ b: makeTable() }, { version: 4 })
        await press('Enregistrer')

        expect(server.changes()[1]?.body).toEqual({
            version: 3,
            fields: [{ name: 'title', type: 'text' }],
            indexes: [],
            api: false,
            public: null,
            roles: {},
            realtime: false
        })
        expect(panel()?.getAttribute('aria-label')).toBe('b')
    })

    it('renames a table, then shows it under its new name with the schema and the places read again', async () => {
        const server = await setup()
        await press(EDIT)
        await type(NAME, 'things')
        const schemaReads = readsOf(server.asked, '/api/schema')
        const placesReads = readsOf(server.asked, '/api/diagram')
        server.served.schema = makeSchema({
            things: makeTable({ fields: [title] }),
            tags: makeTable()
        })
        await press('Enregistrer')

        expect(server.changes().at(-1)).toMatchObject({
            url: '/api/schema/tables/things',
            body: { was: 'items' }
        })
        expect(panel()?.getAttribute('aria-label')).toBe('things')
        expect(card('things')).not.toBeNull()
        expect(readsOf(server.asked, '/api/schema')).toBeGreaterThan(schemaReads)
        expect(readsOf(server.asked, '/api/diagram')).toBeGreaterThan(placesReads)
    })

    it('asks the confirmation of the tables page before a change that loses values is sent', async () => {
        const server = await setup(schemaWith([title]), (asked) => {
            if (asked.method === 'GET') return undefined
            return isPlan(asked) ? plan({ lost: { title: 2 } }) : jsonResponse({ version: 4 })
        })
        await press(EDIT)
        await type(NAME, 'things')
        await press('Enregistrer')

        expect(dialog()?.textContent).toContain('2 enregistrements perdent leur valeur')
        expect(byLabel('Confirmer')).toHaveProperty('disabled', true)
        expect(server.changes()).toHaveLength(1)
        await type(t('review.typeName', { name: 'items' }), 'items')
        await press('Confirmer')

        expect(server.changes().at(-1)?.url).toBe('/api/schema/tables/things')
    })

    it('drops the table, then closes the panel', async () => {
        const server = await setup()
        await press(EDIT)
        await press('Supprimer')

        expect(dialog()?.textContent).toContain('est vide.')
        expect(server.changes()).toHaveLength(1)
        server.served.schema = makeSchema({ tags: makeTable() }, { version: 4 })
        await press('Confirmer')

        expect(server.changes().map(({ method, url }) => `${method} ${url}`)).toEqual([
            'DELETE /api/schema/tables/items?version=3&dry_run=true',
            'DELETE /api/schema/tables/items?version=3'
        ])
        expect(panel()).toBeNull()
    })
})
