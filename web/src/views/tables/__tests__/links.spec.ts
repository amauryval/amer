import { flushPromises, type VueWrapper } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { jsonResponse } from '@/test/fixtures'
import {
    byLabel,
    dialog,
    isShown,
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

    it('are foreign keys, apart from the fields, and optional', async () => {
        await open('/tables/tags')

        expect(screenText()).toMatch(/id\s*Clé primaire/)
        expect(screenText()).toContain('Aucune clé étrangère.')
        const types = [...byLabel('Type').querySelectorAll('option')].map(({ value }) => value)
        expect(types).not.toContain('relation')
        expect(types).not.toContain('relations')
    })

    it('are named after their table, their settings folded', async () => {
        const server = await open('/tables/tags')
        await press('Ajouter une clé étrangère')
        await type('Table référencée', 'items')
        expect(isShown('Cardinalité')).toBe(false)
        await press('Réglages de la clé')
        await type('Cardinalité', 'relations')
        await press('Enregistrer')

        expect(sentFields(server)).toEqual([
            { name: 'title', type: 'text' },
            { name: 'items', type: 'relations', table: 'items', on_delete: 'refuse' }
        ])
    })

    it('keep the name of a link in place when its table changes', async () => {
        const server = await open('/tables/items')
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

        expect(sentFields(server)).toMatchObject([{ name: 'ab', table: 'ab' }])
    })

    it('are listed on the table they point at', async () => {
        await open('/tables/tags')

        expect(screenText()).toMatch(/Référencée par\s*items\.tag → tags\.id/)
    })

    it('tell what is missing until it is chosen', async () => {
        await open('/tables/tags', [{ path: 'fields.items.table', code: 'required' }])
        await press('Ajouter une clé étrangère')
        await type(
            'Nom du champ',
            'items',
            byLabel('Supprimer la clé étrangère').closest('li') ?? document
        )
        await press('Enregistrer')
        expect(screenText()).toContain('Choisissez la table référencée')
        expect(dialog()).toBeNull()

        await type('Table référencée', 'items')
        await flushPromises()
        expect(screenText()).not.toContain('Choisissez la table référencée')
    })
})
