import type { VueWrapper } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { TableDescription } from '@/api/schema'
import { jsonResponse } from '@/test/fixtures'
import {
    byLabel,
    dialog,
    makeSchema,
    makeTable,
    menuItems,
    openPage,
    press,
    pressInMenu,
    serveSchema,
    type
} from '@/test/server'
import { copyOf } from '../draft'
import { tableDefinition } from '../tableDefinition'

const items = makeTable({
    fields: [
        { name: 'title', type: 'text', required: true, unique: true, pattern: 'a+', default: '' },
        { name: 'items', type: 'relation', table: 'items', on_delete: 'empty' },
        { name: 'tag', type: 'relation', table: 'tags', on_delete: 'refuse' }
    ],
    indexes: [{ fields: ['title', 'tag'], unique: true }],
    api: true,
    public: { fields: ['title'], where: { title: 'a' } }
})

describe('copyOf', () => {
    it.each<[string, string, Partial<TableDescription>, string[], string]>([
        ['a table', 'items', {}, [], 'items_copie'],
        ['a table whose copy exists', 'items', {}, ['Items_Copie'], 'items_copie_2'],
        ['a second one', 'items', {}, ['items_copie', 'items_copie_2'], 'items_copie_3'],
        ['the table of a component', 'shop_items', { component: 'shop' }, [], 'items_copie']
    ])('names the copy of %s', (_, name, more, taken, wanted) => {
        expect(copyOf(name, makeTable(more), taken).name).toBe(wanted)
    })

    it('keeps the structure, not what is served, and links the copy to itself', () => {
        const withRoles = {
            ...items,
            roles: { a: 'write' },
            realtime: true
        } satisfies TableDescription
        expect(tableDefinition(copyOf('items', withRoles, ['items', 'tags']))).toEqual({
            problems: [],
            definition: {
                fields: [
                    items.fields[0],
                    { name: 'items', type: 'relation', table: 'items_copie', on_delete: 'empty' },
                    items.fields[2]
                ],
                indexes: items.indexes,
                api: false,
                public: null,
                roles: {},
                realtime: false
            }
        })
    })

    it('keeps the shape and the projection of a geometry', () => {
        const places = makeTable({
            fields: [{ name: 'area', type: 'geometry', shape: 'polygon', srid: 3857 }]
        })
        expect(tableDefinition(copyOf('places', places, [])).definition.fields).toEqual(
            places.fields
        )
    })
})

describe('the duplication of a table', () => {
    let mounted: VueWrapper | undefined

    afterEach(() => {
        mounted?.unmount()
        vi.unstubAllGlobals()
    })

    const open = async (path: string) => {
        const server = serveSchema(makeSchema({ items, tags: makeTable() }), ({ method, url }) => {
            if (method !== 'PUT') return undefined
            return url.includes('dry_run')
                ? jsonResponse({ changes: true, lost: {}, problems: [] })
                : jsonResponse({ version: 9 })
        })
        mounted = (await openPage(path)).wrapper
        return server
    }

    const name = () => {
        const input = byLabel('Nom de la table')
        return input instanceof HTMLInputElement ? input.value : null
    }

    it('fills a new table, and creates nothing until it is saved', async () => {
        const server = await open('/tables/items')
        await pressInMenu('items', 'Dupliquer')
        expect(name()).toBe('items_copie')
        expect(menuItems()).toEqual([])
        expect(server.changes()).toEqual([])
        await press('Enregistrer')

        expect(server.changes().at(-1)?.url).toBe('/api/schema/tables/items_copie')
    })

    it('names no former field when one is renamed in the copy', async () => {
        const server = await open('/tables/tags')
        await pressInMenu('tags', 'Dupliquer')
        await type('Nom du champ', 'label')
        await press('Enregistrer')

        expect(server.changes().at(-1)?.body).toMatchObject({ fields: [{ name: 'label' }] })
        expect(JSON.stringify(server.changes())).not.toContain('"was"')
    })

    it('gives the copy back when what is typed is undone', async () => {
        await open('/tables/items')
        await pressInMenu('items', 'Dupliquer')
        await type('Nom de la table', 'other')
        await press('Annuler les modifications')

        expect(name()).toBe('items_copie')
    })

    it('asks first when the table was changed and not saved', async () => {
        await open('/tables/tags')
        await press('Ajouter un champ')
        await pressInMenu('tags', 'Dupliquer')

        expect(dialog()).not.toBeNull()
    })
})
