import { describe, expect, it, vi } from 'vitest'
import { isShown, NBSP, press, screenText, type } from '@/test/server'
import {
    aMainApi,
    aNamedApi,
    anApiList,
    aVersion,
    listWith,
    rowNames,
    rowOf,
    servedTable,
    setupApisPage,
    stubClipboard,
    withShop
} from '@/test/apis'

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

            await vi.waitFor(() => expect(router.currentRoute.value.path).toBe('/tables'))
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
