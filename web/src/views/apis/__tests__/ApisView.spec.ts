import { describe, expect, it } from 'vitest'
import { chooseRow, isShown, NBSP, pick, press, screenText, selectOf, type } from '@/test/server'
import {
    aMainApi,
    aNamedApi,
    anApiList,
    aVersion,
    listWith,
    openTable,
    rowNames,
    rowOf,
    servedField,
    servedTable,
    setupApisPage,
    stubClipboard,
    valueOf,
    withShop
} from '@/test/apis'

const TABLES = ['archive', 'comments', 'items']
const NOT_SAVED = 'Des modifications ne sont pas enregistrées.'

const optionsOf = (label: string) =>
    [...selectOf(label).options].map((option) => option.textContent.trim())

describe('the APIs page', () => {
    const openApis = setupApisPage()

    describe('the list', () => {
        it('lists the main API first, then the named ones', async () => {
            await openApis('/apis', [withShop()])

            expect(screenText().indexOf('API principale')).toBeLessThan(
                screenText().indexOf('shop')
            )
            expect(rowOf('API principale')).not.toBe('')
            expect(rowOf('shop')).not.toBe('')
        })

        it('tells each API its address, its current version, its tables and its former versions', async () => {
            await openApis('/apis', [
                anApiList([
                    aMainApi({
                        current: 'v3',
                        versions: [aVersion({ name: 'v1' }), aVersion({ name: 'v2' })]
                    }),
                    aNamedApi()
                ])
            ])

            expect(rowOf('API principale')).toContain('/api/v3')
            expect(rowOf('API principale')).toContain('2 tables')
            expect(rowOf('API principale')).toContain('2 anciennes versions')
            expect(rowOf('shop')).toContain('/shop/api/v2')
            expect(rowOf('shop')).toContain('1 table')
            expect(rowOf('shop')).not.toContain('ancienne')
        })

        it('tells the last use of the current version of each API', async () => {
            await openApis('/apis', [
                anApiList([aMainApi({ current_used_at: '2026-12-28T10:00:00Z' }), aNamedApi()])
            ])

            expect(rowOf('API principale')).toContain('Dernier usage')
            expect(rowOf('shop')).toContain('Jamais utilisée')
        })

        it('lists no former version on the list', async () => {
            await openApis('/apis', [anApiList([aMainApi({ versions: [aVersion()] })])])

            expect(rowNames()).toEqual([])
            expect(screenText()).not.toContain('Versions figées')
        })

        it('searches the APIs by their name', async () => {
            await openApis('/apis', [withShop()])
            await type('Chercher une API…', 'sho')

            expect(rowOf('API principale')).toBe('')
            expect(rowOf('shop')).not.toBe('')
        })

        it('says that no API matches the search', async () => {
            await openApis('/apis', [withShop()])
            await type('Chercher une API…', 'zzz')

            expect(screenText()).toContain('Aucune API ne correspond.')
            expect(rowOf('API principale')).toBe('')
        })

        it('asks for an API to be chosen when none is opened', async () => {
            await openApis('/apis', [anApiList()])

            expect(screenText()).toContain('Choisissez une API dans la liste.')
        })
    })

    describe('an API opened', () => {
        it('shows the main API at its page, with a link to the tables', async () => {
            const { router } = await openApis('/apis/main', [
                anApiList([aMainApi({ versions: [] })])
            ])

            expect(screenText()).toContain(
                `v2 est la version actuelle${NBSP}: elle suit les tables.`
            )
            await press('Ouvrir la page Tables')

            expect(router.currentRoute.value.path).toBe('/tables')
        })

        it('says how an application reads the main API when no version is frozen', async () => {
            await openApis('/apis/main', [anApiList([aMainApi({ versions: [] })])])

            expect(screenText()).toContain(
                `Une application installée lit /api/v2. Avant de renommer ou de retirer un champ, passez à v3${NBSP}: v2 gardera les noms que l’application connaît.`
            )
            expect(screenText()).not.toContain('Versions figées')
        })

        it('says how an application reads a named API when no version is frozen', async () => {
            await openApis('/apis/shop', [withShop({ versions: [] })])

            expect(screenText()).toContain(
                `Une application installée lit /shop/api/v2. Avant de changer ce que sert cette API, passez à v3${NBSP}: v2 restera tel quel.`
            )
        })

        it('shows the former versions on the API page only, the latest first', async () => {
            await openApis('/apis/main', [
                anApiList([
                    aMainApi({
                        current: 'v3',
                        versions: [aVersion({ name: 'v1' }), aVersion({ name: 'v2' })]
                    })
                ])
            ])

            expect(rowNames()).toEqual(['v2', 'v1'])
            expect(screenText()).toContain('Versions figées')
        })

        it('tells whether a former version is on, its address, its tables and its last use', async () => {
            await openApis('/apis/main', [
                anApiList([
                    aMainApi({
                        current: 'v3',
                        versions: [
                            aVersion({ name: 'v1', on: false }),
                            aVersion({
                                name: 'v2',
                                tables: [servedTable('items'), servedTable('comments')],
                                last_used_at: '2026-12-28T10:00:00Z'
                            })
                        ]
                    })
                ])
            ])

            expect(rowOf('v1')).toContain('Éteinte')
            expect(rowOf('v1')).toContain('/api/v1')
            expect(rowOf('v1')).toContain('Aucune table')
            expect(rowOf('v1')).toContain('Jamais utilisée')
            expect(rowOf('v2')).toContain('Active')
            expect(rowOf('v2')).toContain('2 tables')
            expect(rowOf('v2')).toContain('Dernier usage')
        })

        it('shows the current version first, with its address and the tables it serves', async () => {
            await openApis('/apis/main', [anApiList()])

            const text = screenText()
            expect(text).toContain('Actuelle')
            expect(text).toContain('/api/v2')
            expect(text).toContain('2 tables')
            expect(text).not.toContain('3 tables')
            expect(text).toContain('Suit les tables')
            expect(text.indexOf('/api/v2')).toBeLessThan(text.indexOf('/api/v1'))
        })

        it('tells the last use of the current version', async () => {
            await openApis('/apis/main', [
                anApiList([aMainApi({ current_used_at: '2026-12-28T10:00:00Z', versions: [] })])
            ])

            expect(screenText()).toContain('Dernier usage')
            expect(screenText()).not.toContain('Jamais utilisée')
        })

        it('opens the current version by its address at the page of its API', async () => {
            const { router } = await openApis('/apis/main/v2', [
                anApiList([aMainApi({ versions: [] })])
            ])

            expect(router.currentRoute.value.path).toBe('/apis/main')
            expect(screenText()).toContain(
                `v2 est la version actuelle${NBSP}: elle suit les tables.`
            )
        })

        it('says an API missing from the address is missing, with a way back', async () => {
            await openApis('/apis/nope', [anApiList()])

            expect(screenText()).toContain('API introuvable')
            expect(screenText()).toContain('Aucune API ne porte ce nom.')
            expect(isShown('Revenir')).toBe(true)
        })

        it('says a version missing from the address is missing', async () => {
            await openApis('/apis/main/v9', [anApiList()])

            expect(screenText()).toContain('Version introuvable')
            expect(screenText()).toContain('Aucune version ne porte ce nom.')
        })
    })

    describe('a version opened', () => {
        it('shows the address and the switch of the version', async () => {
            await openApis('/apis/main/v1', [listWith()])

            expect(screenText()).toContain('/api/v1')
            expect(isShown('Active')).toBe(true)
        })

        it('folds each table under the name given, the real one when it differs', async () => {
            await openApis('/apis/main/v1', [
                listWith([servedTable('items', [servedField('titre')], 'articles')])
            ])

            expect(screenText()).toContain('articles')
            expect(screenText()).toContain('table items')
            expect(screenText()).toContain(`Non servi${NBSP}: 1 champ`)
            expect(isShown('Nom donné à la table items')).toBe(false)
        })

        it('opens a table, its name given and its fields served or not', async () => {
            await openApis('/apis/main/v1', [
                listWith([servedTable('items', [servedField('titre', 'title')], 'articles')])
            ])
            await openTable('articles')

            expect(valueOf('Nom donné à la table items')).toBe('articles')
            expect(valueOf('Nom donné au champ titre')).toBe('title')
            expect(isShown('Nom donné au champ nom')).toBe(false)
            expect(isShown('Servir le champ nom')).toBe(true)
        })

        it('serves a field when its switch is turned on, and names it', async () => {
            await openApis('/apis/main/v1', [
                listWith([servedTable('items', [servedField('titre')])])
            ])
            await openTable('items')
            await press('Servir le champ nom')
            await type('Nom donné au champ nom', 'nom_court')

            expect(valueOf('Nom donné au champ nom')).toBe('nom_court')
        })

        it('shows the tables not served, and offers to add one', async () => {
            await openApis('/apis/main/v1', [listWith([servedTable('items')])])

            expect(screenText()).toContain(`Tables non servies${NBSP}: archive, comments`)
            expect(optionsOf('Table à ajouter')).toEqual(['archive', 'comments'])
        })

        it('adds a table with all its fields, under their own names', async () => {
            await openApis('/apis/main/v1', [listWith()])
            await pick('Table à ajouter', 'comments')
            await press('Ajouter la table')

            expect(valueOf('Nom donné à la table comments')).toBe('comments')
            expect(valueOf('Nom donné au champ texte')).toBe('texte')
            expect(valueOf('Nom donné au champ statut')).toBe('statut')
        })

        it('removes a table, which is offered again to add', async () => {
            await openApis('/apis/main/v1', [listWith([servedTable('items')])])
            await press('Retirer la table items')

            expect(isShown('Retirer la table items')).toBe(false)
            expect(optionsOf('Table à ajouter')).toEqual(TABLES)
        })

        it('says the API of a table is off', async () => {
            await openApis('/apis/main/v1', [
                listWith([servedTable('archive', [servedField('titre')])])
            ])

            expect(screenText()).toContain(
                `L’API de cette table est désactivée${NBSP}: la version la donne comme absente.`
            )
        })

        it('warns a required field without default that is left out', async () => {
            await openApis('/apis/main/v1', [
                listWith([servedTable('items', [servedField('nom')])])
            ])

            expect(screenText()).toContain(
                `Cette version ne peut pas créer dans cette table${NBSP}: elle ne sert pas «${NBSP}titre${NBSP}», obligatoire et sans valeur par défaut.`
            )
        })

        it('does not warn a required field that has a default', async () => {
            await openApis('/apis/main/v1', [
                listWith([servedTable('comments', [servedField('texte')])])
            ])

            expect(screenText()).not.toContain('ne peut pas créer')
        })

        it('asks before leaving changes not saved, and stays when cancelled', async () => {
            const { router } = await openApis('/apis/main/v1', [
                anApiList([
                    aMainApi({
                        current: 'v3',
                        versions: [
                            aVersion({
                                name: 'v1',
                                tables: [servedTable('items', [servedField('titre')])]
                            }),
                            aVersion({ name: 'v2' })
                        ]
                    })
                ])
            ])
            await openTable('items')
            await press('Servir le champ nom')
            await chooseRow('API principale')

            expect(screenText()).toContain(NOT_SAVED)
            await press('Annuler')
            expect(router.currentRoute.value.path).toBe('/apis/main/v1')

            await chooseRow('API principale')
            await press('Confirmer')
            expect(router.currentRoute.value.path).toBe('/apis/main')
        })
    })

    describe('the way back from a version', () => {
        it('goes back to the main API from one of its versions', async () => {
            const { router } = await openApis('/apis/main/v1', [listWith()])
            await press('Revenir à l’API principale')

            expect(router.currentRoute.value.path).toBe('/apis/main')
        })

        it('goes back to a named API from one of its versions', async () => {
            const { router } = await openApis('/apis/shop/v1', [
                withShop({ versions: [aVersion()] })
            ])
            await press('Revenir à l’API shop')

            expect(router.currentRoute.value.path).toBe('/apis/shop')
        })
    })

    describe('the copy of an address', () => {
        it('copies the whole address of the main API, from the list', async () => {
            const writeText = stubClipboard()
            await openApis('/apis', [anApiList()])
            await press('Copier l’adresse de API principale')

            expect(writeText.mock.calls).toEqual([[`${window.location.origin}/api/v2`]])
            expect(screenText()).toContain('/api/v2')
            expect(screenText()).not.toContain(window.location.origin)
        })

        it('copies the whole address of a named API, its prefix included', async () => {
            const writeText = stubClipboard()
            await openApis('/apis', [withShop()])
            await press('Copier l’adresse de shop')

            expect(writeText.mock.calls).toEqual([[`${window.location.origin}/shop/api/v2`]])
            expect(screenText()).toContain('/shop/api/v2')
            expect(screenText()).not.toContain(window.location.origin)
        })

        it('copies the whole address of a former version, from its API page', async () => {
            const writeText = stubClipboard()
            await openApis('/apis/main', [anApiList([aMainApi({ versions: [aVersion()] })])])
            await press('Copier l’adresse de v1')

            expect(writeText.mock.calls).toEqual([[`${window.location.origin}/api/v1`]])
            expect(screenText()).toContain('/api/v1')
            expect(screenText()).not.toContain(window.location.origin)
        })

        it('copies the whole address of the version opened, from its page', async () => {
            const writeText = stubClipboard()
            await openApis('/apis/main/v1', [anApiList([aMainApi({ versions: [aVersion()] })])])
            await type('Chercher une API…', 'zzz')
            await press('Copier l’adresse de v1')

            expect(writeText.mock.calls).toEqual([[`${window.location.origin}/api/v1`]])
            expect(screenText()).toContain('/api/v1')
            expect(screenText()).not.toContain(window.location.origin)
        })
    })
})
