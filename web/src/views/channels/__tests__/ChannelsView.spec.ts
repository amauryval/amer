import type { VueWrapper } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { Schema, TableDescription } from '@/api/schema'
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
    type,
    type Asked
} from '@/test/server'

const isPlan = ({ url }: Asked) => url.includes('dry_run=true')
const accept = (asked: Asked) => {
    if (asked.method === 'GET') return undefined
    return jsonResponse(
        isPlan(asked) ? { sql: '/* amer */', lost: {}, problems: [] } : { version: 4 }
    )
}
const page = (given: object = {}) =>
    jsonResponse({ items: [{ id: 'a', title: 'x' }], next: null, ...given })

const served = (given: Partial<TableDescription> = {}) =>
    makeTable({ api: true, public: { fields: ['title'], where: { title: 'x' } }, ...given })

describe('ChannelsView', () => {
    let mounted: VueWrapper | undefined

    afterEach(() => {
        mounted?.unmount()
        mounted = undefined
        vi.unstubAllGlobals()
    })

    const open = async (
        path: string,
        schema: Schema,
        answer: Parameters<typeof serveSchema>[1] = accept
    ) => {
        const server = serveSchema(schema, answer)
        const { router, wrapper } = await openPage(path)
        mounted = wrapper
        return { ...server, router }
    }

    const openItems = (table: TableDescription, answer?: Parameters<typeof serveSchema>[1]) =>
        open('/channels/tables/items', makeSchema({ items: table }), answer)

    it('lists the tables and the functions, searched together', async () => {
        const functions = { contact: { public: true }, gone: { public: true, missing: true } }
        await open('/channels', makeSchema({ items: served() }, { functions }))

        expect(screenText()).toMatch(/items\s*Servie/)
        expect(screenText()).toMatch(/contact\s*Publique/)
        expect(screenText()).toMatch(/gone\s*Publique\s*Absente de ce programme/)
        await type('Chercher une table ou une fonction', 'cont')
        expect(screenText()).not.toContain('items')
        expect(screenText()).toContain('contact')
    })

    it.each<[string, Partial<TableDescription>, string]>([
        ['not served', { api: false }, 'seul l’administrateur lit cette table'],
        ['served without public reading', { public: null }, 'à l’administrateur seul'],
        [
            'without a filter',
            { public: { fields: ['title'], where: {} } },
            'Tous les enregistrements'
        ],
        ['without a field', { public: { fields: [], where: { title: 'x' } } }, 'Aucun champ public']
    ])('says in words what a table %s opens', async (_name, table, text) => {
        await openItems(served(table))

        expect(screenText()).toContain(text)
    })

    it('switches a table on, its fields and indexes untouched', async () => {
        const table = makeTable({ indexes: [{ fields: ['title'] }], component: 'mail' })
        const { changes } = await openItems(table)
        await press('API REST')
        await press('Lecture par le public')
        await press('title')
        await press('Ajouter une condition')
        await type('Valeur du champ title', 'x')
        await press('Enregistrer')
        await press('Confirmer')

        expect(changes()).toEqual(
            ['?dry_run=true', ''].map((query) => ({
                method: 'PUT',
                url: `/api/schema/tables/items${query}`,
                body: {
                    version: 3,
                    fields: table.fields,
                    indexes: table.indexes,
                    api: true,
                    public: { fields: ['title'], where: { title: 'x' } }
                }
            }))
        )
        expect(screenText()).toContain('Réglages enregistrés.')
        expect(screenText()).toContain('pas encore dans les fichiers du projet')
    })

    it('does not send a condition without a value', async () => {
        const { changes } = await openItems(served({ public: { fields: [], where: {} } }))
        await press('Ajouter une condition')
        await press('Enregistrer')

        expect(screenText()).toContain('Obligatoire.')
        expect(changes()).toEqual([])
    })

    it('tells the fields no longer given when the API is switched off', async () => {
        await openItems(served())
        await press('API REST')
        await press('Enregistrer')

        expect(dialog()?.textContent).toMatch(/ne donnera plus ces champs au public\s*title/)
    })

    it('brings back what was typed when the public reading comes back', async () => {
        await openItems(served())
        await press('Lecture par le public')
        expect(isShown('Valeur du champ title')).toBe(false)
        await press('Lecture par le public')

        expect(byLabel('Valeur du champ title')).toHaveProperty('value', 'x')
        expect(byLabel('title')).toHaveProperty('checked', true)
    })

    it('shows a refusal beside its cause', async () => {
        const problems = [{ path: 'public.where.title', code: 'type', params: { type: 'text' } }]
        await openItems(served(), (asked) =>
            isPlan(asked) ? jsonResponse({ code: 'invalid', params: { problems } }, 400) : undefined
        )
        await press('Enregistrer')

        expect(screenText()).toContain('Ce n’est pas une valeur du type')
        expect(dialog()).toBeNull()
    })

    describe('the preview', () => {
        it('shows the answer for the rules typed, until they change', async () => {
            const { changes } = await openItems(served(), ({ url }) =>
                url.endsWith('/visitor')
                    ? new Response('{"items":[{"id":"a","n":9007199254740993}],"next":"c"}')
                    : undefined
            )
            await type('Valeur du champ title', 'y')
            await press('Voir la réponse au public')

            expect(changes()).toEqual([
                {
                    method: 'POST',
                    url: '/api/schema/tables/items/visitor',
                    body: { public: { fields: ['title'], where: { title: 'y' } } }
                }
            ])
            expect(screenText()).toContain('9007199254740993')
            expect(screenText()).toContain('1 enregistrement')
            expect(screenText()).toContain('D’autres enregistrements suivent.')
            await type('Valeur du champ title', 'z')
            expect(screenText()).not.toContain('9007199254740993')
        })

        it('stays offered where the schema is read only, and nothing else', async () => {
            const schema = makeSchema({ items: served() }, { read_only: 'no_directory' })
            await open('/channels/tables/items', schema, ({ method }) =>
                method === 'POST' ? page() : undefined
            )
            await press('Voir la réponse au public')

            expect(screenText()).toContain('"title": "x"')
            expect(isShown('Enregistrer')).toBe(false)
            expect(byLabel('API REST').matches(':disabled')).toBe(true)
        })
    })

    describe('the address', () => {
        it('is copied, with an example', async () => {
            const writeText = vi.fn(() => Promise.resolve())
            vi.stubGlobal('navigator', { clipboard: { writeText } })
            await openItems(served())
            await press('Copier l’adresse')
            await press('Copier l’exemple')

            const address = `${window.location.origin}/api/t/items`
            expect(writeText.mock.calls).toEqual([[address], [`curl '${address}?sort=-title'`]])
            expect(screenText()).toContain('Copié.')
        })

        it('says when it could not be copied', async () => {
            vi.stubGlobal('navigator', {})
            await openItems(served())
            await press('Copier l’adresse')

            expect(screenText()).toContain('La copie a échoué')
        })

        it('is not given while what is saved is not served', async () => {
            await openItems(served({ api: false }))
            await press('API REST')

            expect(isShown('Copier l’adresse')).toBe(false)
        })
    })

    describe('a function', () => {
        it('is opened to the public', async () => {
            const { changes } = await open(
                '/channels/functions/contact',
                makeSchema({}, { functions: { contact: { public: false } } })
            )
            await press('Ouverte au public')
            await press('Enregistrer')
            await press('Confirmer')

            expect(changes()).toEqual(
                ['?dry_run=true', ''].map((query) => ({
                    method: 'PUT',
                    url: `/api/schema/functions/contact${query}`,
                    body: { version: 3, public: true }
                }))
            )
        })

        it('the program lacks is closed, then leaves the list', async () => {
            const { served: state, router } = await open(
                '/channels/functions/gone',
                makeSchema({}, { functions: { gone: { public: true, missing: true } } })
            )
            expect(screenText()).toContain('vous pouvez seulement la fermer')
            await press('Ouverte au public')
            await press('Enregistrer')
            state.schema = makeSchema()
            await press('Confirmer')

            expect(router.currentRoute.value.fullPath).toBe('/channels')
        })
    })
})
