import type { VueWrapper } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { TableDescription } from '@/api/schema'
import { jsonResponse } from '@/test/fixtures'
import {
    byLabel,
    dialog,
    makeSchema,
    makeTable,
    openPage,
    press,
    pressInMenu,
    screenText,
    serveSchema,
    type
} from '@/test/server'

describe('the renaming of a table', () => {
    let mounted: VueWrapper | undefined

    afterEach(() => {
        mounted?.unmount()
        vi.unstubAllGlobals()
    })

    const open = async (table: Partial<TableDescription> = {}, lost = {}) => {
        const items = makeTable({
            fields: [
                { name: 'title', type: 'text' },
                { name: 'parent', type: 'relation', table: 'items', on_delete: 'refuse' }
            ],
            ...table
        })
        const server = serveSchema(makeSchema({ items, tags: makeTable() }), ({ method, url }) => {
            if (method === 'GET') return undefined
            if (url.includes('dry_run')) {
                return jsonResponse({ changes: true, lost, problems: [] })
            }
            if (method === 'PUT') {
                server.served.schema = makeSchema({ things: items, tags: makeTable() })
            }
            return jsonResponse({ version: 9 })
        })
        const page = await openPage('/tables/items')
        mounted = page.wrapper
        return { server, router: page.router }
    }

    it('sends its former name, then shows it at its new address', async () => {
        const { server, router } = await open()
        await type('Nom de la table', 'things')
        await press('Enregistrer')

        const { url, body } = server.changes().at(-1) ?? {}
        expect(url).toBe('/api/schema/tables/things')
        expect(body).toMatchObject({ was: 'items', fields: [{}, { table: 'things' }] })
        expect(router.currentRoute.value.path).toBe('/tables/things')
        expect(dialog()).toBeNull()
    })

    it('says no former name when it keeps its own', async () => {
        const { server } = await open()
        await press('Ajouter un champ')
        await press('Enregistrer')

        expect(server.changes().at(-1)?.body).not.toHaveProperty('was')
    })

    it('says first which address stops answering when it is served', async () => {
        const { server } = await open({ api: true })
        await type('Nom de la table', 'things')
        await press('Enregistrer')
        expect(dialog()?.textContent).toContain('/api/table/items → /api/table/things')
        expect(server.changes()).toHaveLength(1)
        await press('Confirmer')

        expect(server.changes()).toHaveLength(2)
    })

    it('is confirmed by the name in place when values are lost', async () => {
        await open({}, { title: 2 })
        await type('Nom de la table', 'things')
        await press('Enregistrer')

        expect(dialog()?.textContent).toContain('items')
        expect(dialog()?.textContent).not.toContain('things')
    })

    it('refuses the name of another table before asking the server', async () => {
        const { server } = await open()
        await type('Nom de la table', 'Tags')
        await press('Enregistrer')

        expect(server.changes()).toEqual([])
        expect(byLabel('Nom de la table').getAttribute('aria-invalid')).toBe('true')
    })

    it('does not change which table is deleted', async () => {
        const { server } = await open()
        await type('Nom de la table', 'tags')
        await pressInMenu('items', 'Supprimer')
        await press('Confirmer')

        expect(server.changes()[0]?.url).toMatch(/^\/api\/schema\/tables\/items\?/)
        expect(screenText()).toContain('items')
    })
})
