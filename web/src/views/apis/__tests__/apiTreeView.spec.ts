import { describe, expect, it, vi } from 'vitest'
import { flushPromises } from '@vue/test-utils'
import { byLabel, makeSchema, makeTable, press, screenText } from '@/test/server'
import { aMainApi, aNamedApi, anApiList, aVersion, servedTable, setupApisPage } from '@/test/apis'

const PUBLIC = { fields: ['titre'], where: {} }
const readable = makeSchema({
    items: makeTable({ api: true, public: PUBLIC }),
    comments: makeTable({ api: true, public: PUBLIC })
})
const TWO_DAYS_AGO = '2026-12-28T10:00:00Z'

const named = (selector: 'a' | 'button', text: string) => {
    const found = [...document.querySelectorAll(selector)].find(
        (element) => element.textContent.trim() === text
    )
    if (!found) throw new Error(`no ${selector} ${text}`)
    return found
}

const follow = async (text: string) => {
    named('a', text).click()
    await flushPromises()
}

describe('the APIs as a tree', () => {
    const openApis = setupApisPage()

    describe('the switch', () => {
        it('shows the tree at the address view=tree, and the list when it is switched back', async () => {
            const { router } = await openApis('/apis', [anApiList()])
            await press('Vue d’ensemble')

            expect(router.currentRoute.value.query).toEqual({ view: 'tree' })
            expect(byLabel('Vue d’ensemble').getAttribute('aria-pressed')).toBe('true')

            await press('Liste')

            expect(router.currentRoute.value.query).toEqual({})
        })

        it('sends no request but GET when the view changes', async () => {
            const { changes } = await openApis('/apis', [anApiList()])
            await press('Vue d’ensemble')

            expect(changes()).toEqual([])
        })
    })

    describe('the tree', () => {
        it('shows the main API first and leaves named API cards folded', async () => {
            await openApis('/apis?view=tree', [anApiList([aMainApi(), aNamedApi()])])

            expect(screenText().indexOf('API principale')).toBeLessThan(
                screenText().indexOf('shop')
            )
            expect(byLabel('Replier API principale').getAttribute('aria-expanded')).toBe('true')
            expect(byLabel('Déplier shop').getAttribute('aria-expanded')).toBe('false')
        })

        it('shows version summaries and opens their tables on demand', async () => {
            await openApis('/apis?view=tree', [
                anApiList([
                    aMainApi({
                        tables: [servedTable('items')],
                        versions: [aVersion({ name: 'v1', tables: [servedTable('comments')] })]
                    })
                ])
            ])

            expect(byLabel('Déplier v2').getAttribute('aria-expanded')).toBe('false')
            expect(screenText()).not.toContain('items')
            await press('Déplier v2')
            expect(screenText()).toContain('items')
            expect(byLabel('Déplier v1').getAttribute('aria-expanded')).toBe('false')
            expect(screenText()).not.toContain('comments')

            await press('Déplier v1')

            expect(byLabel('Replier v1').getAttribute('aria-expanded')).toBe('true')
            expect(screenText()).toContain('comments')
        })

        it('folds an API and hides its versions', async () => {
            await openApis('/apis?view=tree', [anApiList([aMainApi({ versions: [aVersion()] })])])
            await press('Replier API principale')

            expect(byLabel('Déplier API principale').getAttribute('aria-expanded')).toBe('false')
            expect(screenText()).not.toContain('Actuelle')
        })
    })

    describe('the links', () => {
        it('leads an API to its page', async () => {
            const { router } = await openApis('/apis?view=tree', [
                anApiList([aMainApi({ versions: [] })])
            ])
            await follow('API principale')

            expect(router.currentRoute.value).toMatchObject({
                name: 'api',
                params: { api: 'main' }
            })
        })

        it('leads the current version to the page of its API', async () => {
            const { router } = await openApis('/apis?view=tree', [
                anApiList([aMainApi({ versions: [] })])
            ])
            await follow('v2')

            expect(router.currentRoute.value).toMatchObject({
                name: 'api',
                params: { api: 'main' }
            })
        })

        it('leads a former version to its own page', async () => {
            const { router } = await openApis('/apis?view=tree', [
                anApiList([aMainApi({ versions: [aVersion()] })])
            ])
            await follow('v1')

            expect(router.currentRoute.value).toMatchObject({
                name: 'api-version',
                params: { api: 'main', version: 'v1' }
            })
        })

        it('leads a table to its page', async () => {
            const { router } = await openApis('/apis?view=tree', [
                anApiList([
                    aMainApi({
                        tables: [servedTable('items')],
                        versions: [aVersion({ name: 'v1', tables: [servedTable('comments')] })]
                    })
                ])
            ])
            await press('Déplier v1')
            await follow('comments')

            await vi.waitFor(() =>
                expect(router.currentRoute.value).toMatchObject({
                    name: 'table',
                    params: { table: 'comments' }
                })
            )
        })
    })

    describe('the warnings', () => {
        it('says a version switched off, and a table whose API is off', async () => {
            await openApis('/apis?view=tree', [
                anApiList([
                    aMainApi({
                        current: 'v3',
                        tables: [servedTable('archive')],
                        versions: [aVersion({ name: 'v1', on: false })]
                    })
                ])
            ])

            expect(screenText()).toContain('Éteinte')
            await press('Déplier v3')
            expect(screenText()).toContain('API de la table désactivée')
        })

        it('says nothing to report when nothing asks for attention', async () => {
            await openApis(
                '/apis?view=tree',
                [anApiList([aMainApi({ current_used_at: TWO_DAYS_AGO, versions: [] })])],
                undefined,
                readable
            )

            expect(screenText()).toContain('Rien à signaler.')
        })

        it('counts a table once however many versions serve it', async () => {
            await openApis('/apis?view=tree', [
                anApiList([
                    aMainApi({
                        current: 'v3',
                        current_used_at: TWO_DAYS_AGO,
                        tables: [],
                        versions: [
                            aVersion({
                                name: 'v1',
                                last_used_at: TWO_DAYS_AGO,
                                tables: [servedTable('comments')]
                            }),
                            aVersion({
                                name: 'v2',
                                last_used_at: TWO_DAYS_AGO,
                                tables: [servedTable('comments')]
                            })
                        ]
                    })
                ])
            ])

            expect(screenText()).toContain('1 table que personne ne peut lire')
            expect(screenText()).not.toContain('2 tables que personne ne peut lire')
        })

        it('says a named API never used once, on the API and not on its versions', async () => {
            await openApis('/apis?view=tree', [
                anApiList([
                    aMainApi({ current_used_at: TWO_DAYS_AGO, versions: [] }),
                    aNamedApi({ versions: [aVersion()] })
                ])
            ])

            expect(screenText()).toContain('1 version ou API jamais utilisée')
        })

        it('unfolds and focuses the first concerned by a click on a warning', async () => {
            await openApis('/apis?view=tree', [
                anApiList([
                    aMainApi({
                        current: 'v3',
                        current_used_at: TWO_DAYS_AGO,
                        tables: [],
                        versions: [
                            aVersion({
                                name: 'v1',
                                last_used_at: TWO_DAYS_AGO,
                                tables: [servedTable('comments')]
                            })
                        ]
                    })
                ])
            ])
            named('button', '1 table que personne ne peut lire').click()
            await flushPromises()

            expect(byLabel('Replier v1').getAttribute('aria-expanded')).toBe('true')
            expect(document.activeElement?.textContent).toContain('Personne ne peut la lire')
        })
    })
})
