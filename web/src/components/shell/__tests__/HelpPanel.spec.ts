import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createMemoryHistory } from 'vue-router'
import BaseModal from '@/components/BaseModal.vue'
import HelpLink from '@/components/HelpLink.vue'
import AdminShell from '@/components/shell/AdminShell.vue'
import { HELP_PANEL_ID } from '@/help/useHelpPanel'
import { t } from '@/i18n/text'
import { createAppRouter } from '@/router'
import { serveApi, stubMatchMedia } from '@/test/fixtures'
import { byLabel, press, screenText } from '@/test/server'

const feed = vi.hoisted(() => ({ fails: false }))

vi.mock('@/help/fr', async (importOriginal) => {
    if (feed.fails) throw new Error('offline')
    return importOriginal()
})

const WIDE = '(min-width: 80rem)'

const JOBS = 'Tâches'
const ARCHIVES = 'Archives'

const panel = () => document.getElementById(HELP_PANEL_ID)
const panelTitle = () => panel()?.querySelector('h2')?.textContent
const paragraph = (id: string) => panel()?.querySelector<HTMLElement>(`[data-section="${id}"]`)
const pageElement = () => document.querySelector('header')?.parentElement
const isInert = () => {
    const value = pageElement()?.getAttribute('inert')
    return value !== null && value !== undefined && value !== 'false'
}
const backdrop = () => document.querySelector<HTMLElement>('[data-testid="help-backdrop"]')
const escape = () =>
    document.body.dispatchEvent(
        new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true })
    )
const aboutTo = (title: string) => t('help.about', { title })

const setupHelp = () => {
    const mounted: { unmount: () => void }[] = []

    beforeEach(() => {
        stubMatchMedia()
        serveApi()
    })
    afterEach(() => {
        mounted.splice(0).forEach((wrapper) => wrapper.unmount())
        vi.unstubAllGlobals()
    })

    return {
        page: async (path: string) => {
            const router = createAppRouter(createMemoryHistory())
            await router.push(path)
            const shell = mount(AdminShell, {
                props: { userName: 'Ada', isSimulated: false },
                attachTo: document.body,
                global: { plugins: [router], stubs: { RouterView: true } }
            })
            mounted.push(shell)
            return router
        },
        link: (topic: 'jobs/run' | 'jobs/failed', title: string) => {
            const wrapper = mount(HelpLink, {
                props: { topic, label: title },
                attachTo: document.body
            })
            mounted.push(wrapper)
        },
        modal: () => {
            const wrapper = mount(BaseModal, {
                props: { isOpen: true, title: 'Confirmer' },
                attachTo: document.body
            })
            mounted.push(wrapper)
        }
    }
}

describe('HelpPanel', () => {
    const { page, link, modal } = setupHelp()

    describe('a failed load', () => {
        it('says the documentation did not load, and offers to try again', async () => {
            feed.fails = true
            await page('/jobs')
            await press(t('help.open'))

            expect(screenText()).toContain(t('help.failed'))

            feed.fails = false
            await press(t('common.retry'))

            await vi.waitFor(() => expect(panelTitle()).toBe(JOBS))
        })
    })

    describe('the header button', () => {
        it('opens the panel at the chapter of the page, with aria-expanded', async () => {
            await page('/jobs')
            expect(byLabel(t('help.open')).hasAttribute('aria-controls')).toBe(false)
            await press(t('help.open'))

            await vi.waitFor(() => expect(panelTitle()).toBe(JOBS))
            expect(byLabel(t('help.open')).getAttribute('aria-expanded')).toBe('true')
            expect(byLabel(t('help.open')).getAttribute('aria-controls')).toBe(HELP_PANEL_ID)
        })

        it('closes with a second click, and says so', async () => {
            await page('/jobs')
            await press(t('help.open'))
            await press(t('help.open'))

            expect(panel()).toBeNull()
            expect(byLabel(t('help.open')).getAttribute('aria-expanded')).toBe('false')
            expect(byLabel(t('help.open')).hasAttribute('aria-controls')).toBe(false)
        })

        it('follows the page while open', async () => {
            const router = await page('/jobs')
            await press(t('help.open'))
            await router.push('/archives')
            await flushPromises()

            await vi.waitFor(() => expect(panelTitle()).toBe(ARCHIVES))
        })

        it('does not open by itself', async () => {
            const router = await page('/jobs')
            await router.push('/archives')
            await flushPromises()

            expect(panel()).toBeNull()
        })
    })

    describe('a small button beside a title', () => {
        it('opens the panel at its paragraph, marked, and opens it again when asked again', async () => {
            await page('/jobs')
            link('jobs/run', 'Tâches')
            await press(aboutTo('Tâches'))

            await vi.waitFor(() => expect(panelTitle()).toBe(JOBS))
            expect(paragraph('run')?.getAttribute('aria-current')).toBe('true')
            expect(paragraph('overview')?.hasAttribute('aria-current')).toBe(false)

            await press(t('help.close'))
            await press(aboutTo('Tâches'))

            expect(paragraph('run')?.getAttribute('aria-current')).toBe('true')
        })

        it('moves to the paragraph asked when the panel is already open', async () => {
            await page('/jobs')
            link('jobs/run', 'Tâches')
            link('jobs/failed', 'Échecs')
            await press(aboutTo('Tâches'))
            await press(aboutTo('Échecs'))

            await vi.waitFor(() =>
                expect(paragraph('failed')?.getAttribute('aria-current')).toBe('true')
            )
            expect(paragraph('run')?.hasAttribute('aria-current')).toBe(false)
        })
    })

    describe('the layout', () => {
        it('on a wide screen, holds the page beside it: no dialog, the page free, no backdrop', async () => {
            stubMatchMedia({ [WIDE]: true })
            await page('/jobs')
            await press(t('help.open'))

            expect(panel()?.getAttribute('role')).toBeNull()
            expect(isInert()).toBe(false)
            expect(backdrop()).toBeNull()
        })

        it('otherwise is a dialog over the page, which is inert, and a backdrop closes it', async () => {
            await page('/jobs')
            await press(t('help.open'))

            expect(panel()?.getAttribute('role')).toBe('dialog')
            expect(isInert()).toBe(true)
            expect(backdrop()).not.toBeNull()

            backdrop()?.click()
            await flushPromises()

            expect(panel()).toBeNull()
        })
    })

    describe('closing', () => {
        it('closes with Escape and gives the focus back to the button that opened it', async () => {
            await page('/jobs')
            await press(t('help.open'))
            escape()
            await flushPromises()

            expect(panel()).toBeNull()
            expect(document.activeElement).toBe(byLabel(t('help.open')))
        })

        it('closes with « Fermer l’aide » and gives the focus back to the button that opened it', async () => {
            await page('/jobs')
            await press(t('help.open'))
            await press(t('help.close'))

            expect(panel()).toBeNull()
            expect(document.activeElement).toBe(byLabel(t('help.open')))
        })

        it('stays open when a dialog takes Escape', async () => {
            await page('/jobs')
            await press(t('help.open'))
            modal()
            escape()
            await flushPromises()

            expect(panel()).not.toBeNull()
        })

        it('stays open when the account menu takes Escape', async () => {
            await page('/jobs')
            await press(t('help.open'))
            await press('Compte')
            escape()
            await flushPromises()

            expect(document.getElementById('account-panel')).toBeNull()
            expect(panel()).not.toBeNull()
        })
    })

    describe('the page', () => {
        it('« Ouvrir dans la page Documentation » leads to the paragraph and closes the panel', async () => {
            const router = await page('/jobs')
            link('jobs/run', 'Tâches')
            await press(aboutTo('Tâches'))
            await press(t('help.toPage'))

            await vi.waitFor(() =>
                expect(router.currentRoute.value.fullPath).toBe('/help/jobs#run')
            )
            expect(panel()).toBeNull()
        })
    })
})
