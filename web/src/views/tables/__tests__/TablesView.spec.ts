import { flushPromises, type VueWrapper } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { Schema } from '@/api/schema'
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

const NBSP = '\u00a0'
const plan = (given: object = {}) =>
    jsonResponse({ sql: 'ALTER TABLE items;', lost: {}, problems: [], ...given })
const isPlan = ({ url }: Asked) => url.includes('dry_run=true')

describe('TablesView', () => {
    let mounted: VueWrapper | undefined

    afterEach(() => {
        mounted?.unmount()
        mounted = undefined
        vi.unstubAllGlobals()
    })

    const open = async (path: string) => {
        const page = await openPage(path)
        mounted = page.wrapper
        return page
    }

    const items = () => makeSchema({ items: makeTable({ records: 2 }) })

    // Opens a table, renames its field and asks to save.
    const saveRenamed = async (schema: Schema, answer: (asked: Asked) => Response | undefined) => {
        const server = serveSchema(schema, answer)
        const page = await open('/tables/items')
        await type('Nom du champ', 'label')
        await press('Enregistrer')
        return { ...server, ...page }
    }

    describe('the list', () => {
        it('shows the records, what is served and the component, and searches by name', async () => {
            serveSchema(
                makeSchema({
                    items: makeTable({ records: 1234, api: true }),
                    mail_logs: makeTable({ component: 'mail' })
                })
            )
            await open('/tables')

            expect(screenText()).toMatch(/items\s*Servie\s*1.234 enregistrements/)
            expect(screenText()).toMatch(
                /mail_logs\s*Non servie\s*Aucun enregistrement\s*Composant mail/
            )
            await type('Chercher une table', 'MAIL')
            expect(screenText()).not.toContain('items')
        })

        it('says that there is no table yet', async () => {
            serveSchema(makeSchema())
            await open('/tables')

            expect(screenText()).toContain('Aucune table')
        })

        it('shows a failure, and reads again on retry', async () => {
            let fails = true
            serveSchema(items(), ({ url }) =>
                fails && url === '/api/schema' ? jsonResponse({ code: 'internal' }, 500) : undefined
            )
            await open('/tables')
            expect(screenText()).toContain('Le serveur a rencontré une erreur.')

            fails = false
            await press('Réessayer')
            expect(screenText()).toContain('items')
        })

        it('says that the table of the address does not exist', async () => {
            serveSchema(items())
            await open('/tables/b')

            expect(screenText()).toContain('Table introuvable')
        })
    })

    describe('a change', () => {
        it('that takes nothing away is tried, then made at once', async () => {
            const { changes } = await saveRenamed(items(), (asked) => {
                if (asked.method === 'GET') return undefined
                return isPlan(asked) ? plan() : jsonResponse({ version: 4 })
            })

            const body = {
                version: 3,
                fields: [{ name: 'label', was: 'title', type: 'text' }],
                indexes: [],
                api: false,
                public: null
            }
            expect(changes()).toEqual([
                { method: 'PUT', url: '/api/schema/tables/items?dry_run=true', body },
                { method: 'PUT', url: '/api/schema/tables/items', body }
            ])
            expect(dialog()).toBeNull()
            expect(screenText()).toContain('Table enregistrée.')
        })

        it('that loses values waits for the name of the table', async () => {
            const { changes } = await saveRenamed(items(), (asked) => {
                if (asked.method === 'GET') return undefined
                return isPlan(asked) ? plan({ lost: { title: 2 } }) : jsonResponse({ version: 4 })
            })

            expect(dialog()?.textContent).toContain('2 enregistrements perdent leur valeur')
            expect(byLabel('Confirmer')).toHaveProperty('disabled', true)
            await type(
                'Pour confirmer, écrivez le nom de la table : items'.replace(' :', `${NBSP}:`),
                'item'
            )
            expect(byLabel('Confirmer')).toHaveProperty('disabled', true)
            await type(
                'Pour confirmer, écrivez le nom de la table : items'.replace(' :', `${NBSP}:`),
                'items'
            )
            expect(changes()).toHaveLength(1)
            await press('Confirmer')
            expect(changes()[1]?.url).toBe('/api/schema/tables/items')
            expect(dialog()).toBeNull()
            expect(screenText()).toContain('Table enregistrée.')
        })

        it('tells the public fields the API would no longer give', async () => {
            const served = makeTable({ api: true, public: { fields: ['title'], where: {} } })
            const { changes } = await saveRenamed(makeSchema({ items: served }), (asked) =>
                isPlan(asked) ? plan() : undefined
            )

            expect(dialog()?.textContent).toMatch(/ne donnera plus ces champs au public\s*title/)
            expect(changes()).toHaveLength(1)
        })

        it('that changes nothing opens no dialog', async () => {
            await saveRenamed(items(), (asked) => (isPlan(asked) ? plan({ sql: '' }) : undefined))

            expect(dialog()).toBeNull()
            expect(screenText()).toContain('Rien à enregistrer.')
        })

        it.each([
            [
                'the plan',
                () =>
                    plan({
                        problems: [
                            { path: 'fields.label', code: 'required', params: { records: 2 } }
                        ]
                    }),
                '2 enregistrements ne le respectent pas.'
            ],
            [
                'the server',
                () =>
                    jsonResponse(
                        {
                            code: 'invalid',
                            params: { problems: [{ path: 'public.where.gone', code: 'unknown' }] }
                        },
                        400
                    ),
                'changez d’abord le filtre.'
            ]
        ])(
            'refused by %s is told beside its cause and keeps the form',
            async (_by, answer, text) => {
                await saveRenamed(items(), (asked) => (isPlan(asked) ? answer() : undefined))

                expect(dialog()).toBeNull()
                expect(screenText()).toContain(text)
                expect(byLabel('Nom du champ')).toHaveProperty('value', 'label')
            }
        )

        it('made from a schema that changed offers to read it again', async () => {
            const { served } = await saveRenamed(items(), (asked) =>
                isPlan(asked)
                    ? jsonResponse({ code: 'conflict', params: { version: 4 } }, 409)
                    : undefined
            )
            served.schema = makeSchema(
                { items: makeTable({ fields: [{ name: 'other', type: 'text' }] }) },
                { version: 4 }
            )

            await press('Relire le schéma')
            expect(byLabel('Nom du champ')).toHaveProperty('value', 'other')
            expect(screenText()).not.toContain('a changé entre-temps')
        })

        it.each([
            [{ code: 'by_hand', params: { table: 'items', field: 'title' } }, 'du champ «'],
            [{ code: 'by_hand', params: { table: 'items' } }, 'de la table «'],
            [{ code: 'migrations_changed', params: { file: '0002_x.sql' } }, '0002_x.sql'],
            [{ code: 'schema_read_only' }, 'lecture seule']
        ])('that cannot be made here says why: %j', async (failure, text) => {
            await saveRenamed(items(), (asked) =>
                isPlan(asked) ? jsonResponse(failure, 409) : undefined
            )

            expect(screenText()).toContain(text)
        })
    })

    it('creates a table, then shows it at its address', async () => {
        const { changes, served } = serveSchema(items(), (asked) => {
            if (asked.method === 'GET') return undefined
            return isPlan(asked) ? plan() : jsonResponse({ version: 4 })
        })
        const { router } = await open('/tables')
        await press('Créer une table')
        await press('Enregistrer')
        expect(screenText()).toContain('Obligatoire.')
        expect(changes()).toEqual([])

        await type('Nom de la table', 'b')
        await press('Ajouter un champ')
        await type('Nom du champ', 'title')
        served.schema = makeSchema({ b: makeTable() }, { version: 4 })
        await press('Enregistrer')

        expect(changes()[1]?.body).toEqual({
            version: 3,
            fields: [{ name: 'title', type: 'text' }],
            indexes: [],
            api: false,
            public: null
        })
        expect(router.currentRoute.value.fullPath).toBe('/tables/b')
        expect(dialog()).toBeNull()
    })

    it('drops a table, then shows the list', async () => {
        const { changes, served } = serveSchema(items(), (asked) => {
            if (asked.method === 'GET') return undefined
            return isPlan(asked) ? plan() : jsonResponse({ version: 4 })
        })
        const { router } = await open('/tables/items')
        await press('Supprimer')
        expect(dialog()?.textContent).toContain('est vide.')
        expect(changes()).toHaveLength(1)
        served.schema = makeSchema({}, { version: 4 })
        await press('Confirmer')

        expect(changes().map(({ method, url }) => `${method} ${url}`)).toEqual([
            'DELETE /api/schema/tables/items?version=3&dry_run=true',
            'DELETE /api/schema/tables/items?version=3'
        ])
        expect(router.currentRoute.value.fullPath).toBe('/tables')
    })

    it('asks before leaving a change that is not saved', async () => {
        serveSchema(items())
        const { router } = await open('/tables/items')
        await type('Nom du champ', 'label')

        void router.push('/')
        await flushPromises()
        expect(dialog()?.textContent).toContain('Les abandonner')
        await press('Annuler')
        expect(router.currentRoute.value.fullPath).toBe('/tables/items')

        void router.push('/')
        await flushPromises()
        await press('Confirmer')
        expect(router.currentRoute.value.fullPath).toBe('/')
    })

    it.each([
        ['no_directory', 'n’a pas de répertoire de migrations'],
        ['not_writable', 'ne peut pas être modifié']
    ] as const)('says why the schema is read only: %s', async (read_only, text) => {
        serveSchema(makeSchema({ items: makeTable() }, { read_only }))
        await open('/tables/items')

        expect(screenText()).toContain(text)
        expect(screenText()).toContain('title')
        expect(['Créer une table', 'Enregistrer', 'Supprimer', 'Nom du champ'].some(isShown)).toBe(
            false
        )
    })

    it('shows the table of a component without changing it', async () => {
        serveSchema(makeSchema({ mail_logs: makeTable({ component: 'mail' }) }))
        await open('/tables/mail_logs')

        expect(screenText()).toContain('seules les migrations de ce composant')
        expect(['Enregistrer', 'Supprimer', 'Nom du champ'].some(isShown)).toBe(false)
    })
})
