import type { VueWrapper } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { Schema, TableDescription } from '@/api/schema'
import { jsonResponse } from '@/test/fixtures'
import {
    accept,
    byLabel,
    chooseRow,
    dialog,
    isPlan,
    isShown,
    makeSchema,
    makeTable,
    openSchema,
    press,
    screenText,
    selectOf,
    type,
    type Asked
} from '@/test/server'

const served = (given: Partial<TableDescription> = {}) =>
    makeTable({ api: true, public: { fields: ['title'], where: { title: 'x' } }, ...given })

const status = () => byLabel('État de la diffusion').textContent

describe('ExposureView', () => {
    let mounted: VueWrapper | undefined

    afterEach(() => {
        mounted?.unmount()
        mounted = undefined
        vi.unstubAllGlobals()
    })

    const open = async (
        path: string,
        schema: Schema,
        answer?: Parameters<typeof openSchema>[2]
    ) => {
        const { wrapper, ...server } = await openSchema(path, schema, answer)
        mounted = wrapper
        return server
    }

    const openItems = (table: TableDescription, answer?: Parameters<typeof openSchema>[2]) =>
        open('/channels/tables/items', makeSchema({ items: table }), answer)

    it('lists the tables alone, searched', async () => {
        await open(
            '/channels/tables',
            makeSchema(
                { items: served(), mail_logs: makeTable({ component: 'mail' }) },
                { functions: { contact: { public: true, users: false, roles: [] } } }
            )
        )

        expect(screenText()).toMatch(/items\s*Publique/)
        expect(screenText()).toMatch(/mail_logs\s*Fermée\s*Aucun enregistrement\s*Composant mail/)
        expect(screenText()).not.toContain('contact')
        await type('Chercher une table', 'MAIL')
        expect(screenText()).not.toContain('items')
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
        await press('Servir cette table par l’API')
        await press('Lecture par le public')
        await press('title')
        await press('Ajouter une condition')
        await type('Valeur du champ title', 'x')
        await press('Enregistrer')

        expect(changes()).toEqual(
            ['?dry_run=true', ''].map((query) => ({
                method: 'PUT',
                url: `/api/schema/tables/items${query}`,
                body: {
                    version: 3,
                    fields: table.fields,
                    indexes: table.indexes,
                    api: true,
                    public: { fields: ['title'], where: { title: 'x' } },
                    roles: {},
                    realtime: false
                }
            }))
        )
        expect(screenText()).toContain('Réglages enregistrés.')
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
        await press('Servir cette table par l’API')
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
        await type('Valeur du champ title', 'y')
        await press('Enregistrer')

        expect(screenText()).toContain('Ce n’est pas une valeur du type')
        expect(dialog()).toBeNull()
    })

    it('says the status of what is typed, and what the public reads', async () => {
        await openItems(served({ public: null }))
        expect(status()).toContain('Fermée')

        await press('Lecture par le public')
        expect(status()).toContain('Publique')
        expect(status()).toContain('Tous les enregistrements sont ouverts au public.')

        await press('Ajouter une condition')
        await type('Valeur du champ title', 'x')
        expect(status()).toContain('Tout le monde lit les enregistrements qui passent le filtre.')
    })

    it('checks and unchecks every public field', async () => {
        await openItems(served())
        await press('Tout décocher')
        expect(byLabel('title')).toHaveProperty('checked', false)

        await press('Tout cocher')
        expect(byLabel('title')).toHaveProperty('checked', true)
    })

    it('keeps the Diffusion tab when another table is chosen in the list', async () => {
        const { router } = await open(
            '/channels/tables/items',
            makeSchema({ items: served(), other: served() })
        )
        await chooseRow('other')

        expect(router.currentRoute.value.fullPath).toBe('/channels/tables/other')
        expect(
            byLabel('Vues de la table other').querySelector('[aria-current="page"]')?.textContent
        ).toContain('Diffusion')
    })

    it('has one way back from a table the program lacks', async () => {
        await open('/channels/tables/gone', makeSchema({}))

        expect(document.querySelectorAll('[aria-label="Revenir à la liste"]')).toHaveLength(1)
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
    })

    describe('the file conditions', () => {
        const REPORT = {
            id: 'f1',
            _version: 1,
            name: 'report.pdf',
            type: 'application/pdf',
            size: 10,
            digest: null,
            url: null,
            private: false
        }

        const withFiles = (given: Partial<TableDescription> = {}) =>
            served({
                fields: [
                    { name: 'title', type: 'text' },
                    { name: 'pic', type: 'file' },
                    { name: 'docs', type: 'files' }
                ],
                public: { fields: ['title'], where: {} },
                ...given
            })

        const answerWithFiles = (asked: Asked) =>
            asked.method === 'GET' && asked.url.startsWith('/api/files')
                ? jsonResponse({ items: [REPORT], next: null })
                : accept(asked)

        const pickReport = async () => {
            await press('Ajouter une condition')
            await type('Champ du filtre 1', 'pic')
            await press('Choisir un fichier')
            await press('Choisir report.pdf')
        }

        it('offers a file field as a condition, not the files ones', async () => {
            await openItems(withFiles(), answerWithFiles)
            await press('Ajouter une condition')

            expect([...selectOf('Champ du filtre 1').options].map(({ value }) => value)).toEqual([
                'title',
                'pic'
            ])
        })

        it('shows the name of the file picked, and reopens the picker on it', async () => {
            await openItems(withFiles(), answerWithFiles)
            await pickReport()

            expect(isShown('report.pdf')).toBe(true)
            await press('report.pdf')
            expect(isShown('Choisir report.pdf')).toBe(true)
        })

        it('sends the id of the file picked, as an equality', async () => {
            const { changes } = await openItems(withFiles(), answerWithFiles)
            await pickReport()
            await press('Enregistrer')

            expect(changes().at(-1)?.body).toMatchObject({
                public: { fields: ['title'], where: { pic: 'f1' } }
            })
        })

        it('shows the name of the file a saved condition holds', async () => {
            await openItems(
                withFiles({ public: { fields: ['title'], where: { pic: 'f1' } } }),
                answerWithFiles
            )

            expect(isShown('report.pdf')).toBe(true)
        })

        it('never sorts the example call on a file', async () => {
            await openItems(withFiles({ public: { fields: ['pic', 'title'], where: {} } }))

            expect(screenText()).toContain('sort=-title')
            expect(screenText()).not.toContain('sort=-pic')
        })

        it('gives an example call with no sort when a file is the only public field', async () => {
            await openItems(withFiles({ public: { fields: ['pic'], where: {} } }))

            expect(screenText()).not.toContain('sort=')
        })
    })

    describe('the address', () => {
        it('is copied, with an example', async () => {
            const writeText = vi.fn(() => Promise.resolve())
            vi.stubGlobal('navigator', { clipboard: { writeText } })
            await openItems(served())
            await press('Copier l’adresse')
            await press('Copier l’exemple')

            const address = `${window.location.origin}/api/table/items`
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
            await press('Servir cette table par l’API')

            expect(isShown('Copier l’adresse')).toBe(false)
        })
    })
})
