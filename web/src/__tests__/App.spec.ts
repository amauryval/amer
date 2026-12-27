import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createMemoryHistory } from 'vue-router'
import App from '@/App.vue'
import { createAppRouter } from '@/router'
import { serveApi, stubMatchMedia } from '@/test/fixtures'

const WIDE = '(min-width: 40rem)'
const PANEL_KEY = 'amer.panel'

describe('App', () => {
    let media: ReturnType<typeof stubMatchMedia>
    let mounted: VueWrapper | undefined

    beforeEach(() => {
        localStorage.clear()
        media = stubMatchMedia()
        serveApi()
    })

    afterEach(() => {
        mounted?.unmount()
        mounted = undefined
        vi.restoreAllMocks()
        vi.unstubAllGlobals()
    })

    const mountApp = async (path = '/') => {
        const router = createAppRouter(createMemoryHistory())
        await router.push(path)
        const wrapper = mount(App, { attachTo: document.body, global: { plugins: [router] } })
        mounted = wrapper
        await flushPromises()
        return wrapper
    }

    const menuButton = (wrapper: VueWrapper) => wrapper.get('[aria-label="Ouvrir le menu"]')
    const panelButton = (wrapper: VueWrapper) =>
        wrapper.get('[aria-label="Réduire le panneau"], [aria-label="Agrandir le panneau"]')
    const sidebar = (wrapper: VueWrapper) => wrapper.get('#sidebar')

    const clickAndSettle = async (button: { trigger: (event: string) => Promise<void> }) => {
        await button.trigger('click')
        await flushPromises()
    }

    const openMenu = async (wrapper: VueWrapper) => {
        await clickAndSettle(menuButton(wrapper))
    }

    describe('header', () => {
        it('titles the state page with the only h1', async () => {
            const wrapper = await mountApp('/')

            expect(wrapper.findAll('h1').map((title) => title.text())).toEqual(['État'])
        })

        it('titles the not found page with the only h1', async () => {
            const wrapper = await mountApp('/nope')

            expect(wrapper.findAll('h1').map((title) => title.text())).toEqual(['Page introuvable'])
        })

        it('holds the theme choice in the header, not in the sidebar', async () => {
            const wrapper = await mountApp()

            expect(wrapper.get('header [role="group"]').attributes('aria-label')).toBe('Thème')
            expect(sidebar(wrapper).findAll('[role="group"]')).toHaveLength(0)
        })
    })

    describe('panel', () => {
        it('opens wide, with the sidebar 56 units wide', async () => {
            const wrapper = await mountApp()

            expect(panelButton(wrapper).attributes('aria-label')).toBe('Réduire le panneau')
            expect(panelButton(wrapper).attributes('aria-expanded')).toBe('true')
            expect(sidebar(wrapper).classes()).toContain('sm:w-56')
        })

        it('reduces then widens at each click, keeping the choice', async () => {
            const wrapper = await mountApp()

            await clickAndSettle(panelButton(wrapper))
            expect(panelButton(wrapper).attributes('aria-label')).toBe('Agrandir le panneau')
            expect(panelButton(wrapper).attributes('aria-expanded')).toBe('false')
            expect(sidebar(wrapper).classes()).toContain('sm:w-16')
            expect(localStorage.getItem(PANEL_KEY)).toBe('reduced')

            await clickAndSettle(panelButton(wrapper))
            expect(panelButton(wrapper).attributes('aria-label')).toBe('Réduire le panneau')
            expect(sidebar(wrapper).classes()).toContain('sm:w-56')
            expect(localStorage.getItem(PANEL_KEY)).toBe('wide')
        })

        it('starts reduced when the reduced panel is stored', async () => {
            localStorage.setItem(PANEL_KEY, 'reduced')

            const wrapper = await mountApp()

            expect(sidebar(wrapper).classes()).toContain('sm:w-16')
            expect(panelButton(wrapper).attributes('aria-label')).toBe('Agrandir le panneau')
        })

        it('starts wide when the storage refuses to be read, and the button still works', async () => {
            vi.spyOn(Storage.prototype, 'getItem').mockImplementation(() => {
                throw new Error('denied')
            })
            vi.spyOn(Storage.prototype, 'setItem').mockImplementation(() => {
                throw new Error('full')
            })

            const wrapper = await mountApp()
            expect(sidebar(wrapper).classes()).toContain('sm:w-56')

            await clickAndSettle(panelButton(wrapper))
            expect(sidebar(wrapper).classes()).toContain('sm:w-16')
        })

        it('titles the entry only when the panel is reduced', async () => {
            const wrapper = await mountApp()
            expect(sidebar(wrapper).get('a').attributes('title')).toBeUndefined()

            await clickAndSettle(panelButton(wrapper))

            expect(sidebar(wrapper).get('a').attributes('title')).toBe('État')
            expect(sidebar(wrapper).get('a span').classes()).toContain('sm:sr-only')
        })
    })

    describe('drawer', () => {
        it('opens from the menu button, inerting the content, and focuses the first entry', async () => {
            const wrapper = await mountApp()

            await openMenu(wrapper)

            expect(menuButton(wrapper).attributes('aria-expanded')).toBe('true')
            expect(wrapper.get('[data-testid="backdrop"]').exists()).toBe(true)
            expect(wrapper.get('main').element.parentElement?.hasAttribute('inert')).toBe(true)
            expect(document.activeElement).toBe(sidebar(wrapper).get('a').element)
        })

        it('closes on Escape and gives the focus back to the menu button', async () => {
            const wrapper = await mountApp()
            await openMenu(wrapper)

            document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))
            await flushPromises()

            expect(menuButton(wrapper).attributes('aria-expanded')).toBe('false')
            expect(document.activeElement).toBe(menuButton(wrapper).element)
        })

        it('closes on a click on the backdrop and gives the focus back to the menu button', async () => {
            const wrapper = await mountApp()
            await openMenu(wrapper)

            await clickAndSettle(wrapper.get('[data-testid="backdrop"]'))

            expect(menuButton(wrapper).attributes('aria-expanded')).toBe('false')
            expect(document.activeElement).toBe(menuButton(wrapper).element)
        })

        it('closes when an entry is followed, and gives the focus back to the menu button', async () => {
            const wrapper = await mountApp()
            await openMenu(wrapper)

            await clickAndSettle(sidebar(wrapper).get('a'))

            expect(menuButton(wrapper).attributes('aria-expanded')).toBe('false')
            expect(document.activeElement).toBe(menuButton(wrapper).element)
        })

        it('closes when the screen starts to match the wide layout', async () => {
            const wrapper = await mountApp()
            await openMenu(wrapper)

            media.change(WIDE, true)
            await flushPromises()

            expect(menuButton(wrapper).attributes('aria-expanded')).toBe('false')
        })
    })
})
