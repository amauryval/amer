import { flushPromises, type VueWrapper } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { jsonResponse } from '@/test/fixtures'
import {
    byLabel,
    dialog,
    makeSchema,
    makeTable,
    openPage,
    press,
    screenText,
    serveSchema,
    type
} from '@/test/server'

describe('the links of a table', () => {
    let mounted: VueWrapper | undefined

    afterEach(() => {
        mounted?.unmount()
        mounted = undefined
        vi.unstubAllGlobals()
    })

    const open = async (path: string, problems: object[] = []) => {
        const tags = makeTable()
        const items = makeTable({
            fields: [
                { name: 'title', type: 'text' },
                { name: 'tag', type: 'relation', table: 'tags', on_delete: 'refuse' }
            ]
        })
        const server = serveSchema(makeSchema({ items, tags }), ({ method }) =>
            method === 'PUT' ? jsonResponse({ sql: '/* amer */', lost: {}, problems }) : undefined
        )
        const page = await openPage(path)
        mounted = page.wrapper
        return server
    }

    const sentFields = (server: Awaited<ReturnType<typeof open>>) => {
        const body = server.changes()[0]?.body
        return typeof body === 'object' && body !== null && 'fields' in body ? body.fields : null
    }

    it('are apart from the fields, and optional', async () => {
        await open('/tables/tags')

        expect(screenText()).toContain('Une table n’a pas besoin d’en avoir.')
        const types = [...byLabel('Type').querySelectorAll('option')].map(({ value }) => value)
        expect(types).not.toContain('relation')
        expect(types).not.toContain('relations')
    })

    it('are named after their table, and said in a sentence', async () => {
        const server = await open('/tables/tags')
        await press('Ajouter un lien')
        await type('Relier à la table', 'items')
        expect(screenText()).toContain('pointe vers un seul enregistrement de')
        await type('Combien d’enregistrements\u00a0?', 'relations')
        expect(screenText()).toContain('pointe vers une liste d’enregistrements de')
        await press('Enregistrer')

        expect(sentFields(server)).toEqual([
            { name: 'title', type: 'text' },
            { name: 'items', type: 'relations', table: 'items', on_delete: 'refuse' }
        ])
    })

    it('keep the name of a link in place when its table changes', async () => {
        const server = await open('/tables/items')
        await type('Relier à la table', 'items')
        await press('Enregistrer')

        expect(sentFields(server)).toMatchObject([{}, { name: 'tag', table: 'items' }])
    })

    it('follow the name of a new table linked to itself', async () => {
        const server = await open('/tables')
        await press('Créer une table')
        await type('Nom de la table', 'a')
        await press('Ajouter un lien')
        await type('Relier à la table', 'a')
        await type('Nom de la table', 'ab')
        await press('Enregistrer')

        expect(sentFields(server)).toMatchObject([{ name: 'ab', table: 'ab' }])
    })

    it('are listed on the table they point at', async () => {
        await open('/tables/tags')

        expect(screenText()).toMatch(
            /Tables qui pointent vers celle-ci\s*items\s*par le champ «\u00a0tag\u00a0»/
        )
    })

    it('tell what is missing until it is chosen', async () => {
        await open('/tables/tags', [{ path: 'fields.items.table', code: 'required' }])
        await press('Ajouter un lien')
        await type('Nom du champ', 'items', byLabel('Supprimer le lien').closest('li') ?? document)
        await press('Enregistrer')
        expect(screenText()).toContain('Choisissez la table à relier')
        expect(dialog()).toBeNull()

        await type('Relier à la table', 'items')
        await flushPromises()
        expect(screenText()).not.toContain('Choisissez la table à relier')
    })
})
