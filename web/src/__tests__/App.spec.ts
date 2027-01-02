import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createMemoryHistory, type Router } from 'vue-router'
import App from '@/App.vue'
import { ApiError, getJson } from '@/api/http'
import type { Session } from '@/api/session'
import BeaconMark from '@/components/BeaconMark.vue'
import { createAppRouter } from '@/router'
import { aList, anArchive } from '@/test/archives'
import {
    administratorSession,
    controlledFetch,
    jsonResponse,
    leafTexts,
    makeStatus,
    serveApi,
    stubMatchMedia
} from '@/test/fixtures'
import { makeSchema, serveSchema } from '@/test/server'

const WIDE = '(min-width: 40rem)'
const PANEL_KEY = 'amer.panel'
const RED = '[--color-beacon:var(--color-error)]'
const SIGNED_OUT: Session = { logged_in: false, authorized: false }
const NOT_ADMINISTRATOR: Session = {
    logged_in: true,
    authorized: false,
    user: { provider: 'github', id: '7' },
    profile: { name: 'Ada' }
}

// The administrator's pages read the jobs, the archives and the schema beside the status.
const serveAdmin = (session: Session = administratorSession) =>
    serveSchema(makeSchema(), ({ url }) => {
        if (url === '/api/auth/session') return jsonResponse(session)
        if (url === '/api/version') return jsonResponse(makeStatus().version)
        if (url === '/api/jobs') return jsonResponse({ jobs: [] })
        if (url === '/api/archives')
            return jsonResponse(aList({ archives: [anArchive({ on_storage: true })] }))
        return undefined
    })

describe('App', () => {
    let media: ReturnType<typeof stubMatchMedia>
    let mounted: VueWrapper | undefined
    let router: Router

    beforeEach(() => {
        localStorage.clear()
        media = stubMatchMedia()
        serveAdmin()
    })

    afterEach(() => {
        mounted?.unmount()
        mounted = undefined
        vi.restoreAllMocks()
        vi.unstubAllGlobals()
    })

    const mountApp = async (path = '/', previous?: string) => {
        router = createAppRouter(createMemoryHistory('/admin/'))
        if (previous) await router.push(previous)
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

    const accountButton = (wrapper: VueWrapper) => wrapper.get('[aria-label="Compte"]')
    const accountPanel = (wrapper: VueWrapper) => wrapper.get('#account-panel')

    const openAccount = async (wrapper: VueWrapper) => {
        await clickAndSettle(accountButton(wrapper))
    }

    const signInLink = (wrapper: VueWrapper) => wrapper.get('a[href^="/api/auth/login"]')
    const alert = (wrapper: VueWrapper) => wrapper.get('[role="alert"]')
    const retryButton = (wrapper: VueWrapper) =>
        wrapper.get('[role="alert"] [aria-label="Réessayer"]')
    const lightIsRed = (wrapper: VueWrapper) =>
        wrapper.getComponent(BeaconMark).element.parentElement?.classList.contains(RED) ?? false

    const failingCall = async (status: number, code: string) => {
        vi.stubGlobal(
            'fetch',
            vi.fn(() => Promise.resolve(jsonResponse({ code }, status)))
        )
        await expect(getJson('/api/x')).rejects.toEqual(new ApiError(status, code))
        await flushPromises()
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

            await openAccount(wrapper)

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

    describe('starting', () => {
        it('shows the title and the loading message only, while the session is asked', async () => {
            const reads = controlledFetch()

            const wrapper = await mountApp()

            expect(wrapper.get('h1').text()).toBe('amer')
            expect(leafTexts(wrapper)).toContain('Chargement…')
            expect(wrapper.find('#sidebar').exists()).toBe(false)
            expect(wrapper.find('header').exists()).toBe(false)
            expect(reads.mock).toHaveBeenCalledTimes(1)
            expect(reads.mock).toHaveBeenCalledWith('/api/auth/session', expect.anything())
        })

        it('offers the sign-in to a visitor, the link focused, and nothing else', async () => {
            const mock = serveApi(makeStatus(), SIGNED_OUT)

            const wrapper = await mountApp()

            expect(wrapper.get('h1').text()).toBe('amer')
            expect(leafTexts(wrapper)).toContain('Connectez-vous pour administrer cette instance.')
            expect(signInLink(wrapper).text()).toBe('Se connecter')
            expect(document.activeElement).toBe(signInLink(wrapper).element)
            expect(wrapper.find('#sidebar').exists()).toBe(false)
            expect(wrapper.find('header').exists()).toBe(false)
            expect(mock).toHaveBeenCalledTimes(1)
        })

        it('greets a signed-in visitor who is not the administrator, with the sign-out only', async () => {
            const mock = serveApi(makeStatus(), NOT_ADMINISTRATOR)

            const wrapper = await mountApp()

            expect(leafTexts(wrapper)).toContain('Vous êtes connecté en tant que Ada.')
            expect(leafTexts(wrapper)).toContain('Ce compte n’est pas celui de l’administrateur.')
            expect(wrapper.get('form[action="/api/auth/logout"]').attributes('method')).toBe('post')
            expect(wrapper.find('#sidebar').exists()).toBe(false)
            expect(wrapper.find('header').exists()).toBe(false)
            expect(mock).toHaveBeenCalledTimes(1)
        })

        it('shows the unavailable message in a polite live region, with a retry button and no red light, on a 503', async () => {
            const reads = controlledFetch()
            const wrapper = await mountApp()

            reads.answer(jsonResponse({ code: 'unavailable' }, 503))
            await flushPromises()

            expect(alert(wrapper).get('p').text()).toBe(
                'Connexion impossible pour le moment\u00a0: le service qui vérifie les comptes ne répond pas.'
            )
            expect(alert(wrapper).element.closest('[aria-live="polite"]')).not.toBeNull()
            expect(retryButton(wrapper).exists()).toBe(true)
            expect(lightIsRed(wrapper)).toBe(false)
        })

        it('shows the server does not answer, with the light red, when the session request fails', async () => {
            const reads = controlledFetch()
            const wrapper = await mountApp()

            reads.answer(new TypeError('Failed to fetch'))
            await flushPromises()

            expect(alert(wrapper).get('p').text()).toBe('Le serveur ne répond pas.')
            expect(retryButton(wrapper).exists()).toBe(true)
            expect(lightIsRed(wrapper)).toBe(true)
        })

        it('asks again on retry, showing the loading message meanwhile', async () => {
            const reads = controlledFetch()
            const wrapper = await mountApp()
            reads.answer(jsonResponse({ code: 'unavailable' }, 503))
            await flushPromises()

            await clickAndSettle(retryButton(wrapper))

            expect(leafTexts(wrapper)).toContain('Chargement…')
            expect(reads.mock).toHaveBeenCalledTimes(2)

            reads.answer(jsonResponse(SIGNED_OUT))
            await flushPromises()
            expect(signInLink(wrapper).text()).toBe('Se connecter')
        })
    })

    describe('return address', () => {
        it('gives the address of the page asked, with its base and query, to the sign-in', async () => {
            serveApi(makeStatus(), SIGNED_OUT)

            const wrapper = await mountApp('/nope?a=1')

            expect(signInLink(wrapper).attributes('href')).toBe(
                '/api/auth/login?return_to=%2Fadmin%2Fnope%3Fa%3D1'
            )
            expect(router.currentRoute.value.fullPath).toBe('/nope?a=1')
        })

        it('shows the page asked, with its query, once signed in as the administrator', async () => {
            const wrapper = await mountApp('/nope?a=1')

            expect(wrapper.get('h1').text()).toBe('Page introuvable')
            expect(router.currentRoute.value.fullPath).toBe('/nope?a=1')
        })
    })

    describe('failed sign-in', () => {
        beforeEach(() => {
            serveApi(makeStatus(), SIGNED_OUT)
        })

        it.each([
            ['expired', 'La connexion a pris trop de temps. Recommencez.'],
            ['refused', 'La connexion a été refusée.'],
            ['failed', 'La connexion a échoué. Réessayez.']
        ])(
            'tells that the sign-in failed, %s, and removes the reason from the address',
            async (reason, message) => {
                const wrapper = await mountApp(`/?sign_in=${reason}`)

                expect(alert(wrapper).text()).toBe(message)
                expect(router.currentRoute.value.query).toEqual({})
                expect(signInLink(wrapper).attributes('href')).toBe(
                    '/api/auth/login?return_to=%2Fadmin%2F'
                )
            }
        )

        it('keeps the other keys and the hash of the address', async () => {
            const wrapper = await mountApp('/?sign_in=refused&a=1#top')

            expect(router.currentRoute.value.query).toEqual({ a: '1' })
            expect(router.currentRoute.value.hash).toBe('#top')
            expect(alert(wrapper).text()).toBe('La connexion a été refusée.')
        })

        it('replaces the address rather than adding an entry to the history', async () => {
            await mountApp('/?sign_in=failed', '/other')

            await router.back()
            await flushPromises()

            expect(router.currentRoute.value.fullPath).toBe('/other')
        })

        it('removes an unknown reason without an alert', async () => {
            const wrapper = await mountApp('/?sign_in=nope')

            expect(wrapper.find('[role="alert"]').exists()).toBe(false)
            expect(router.currentRoute.value.query).toEqual({})
        })
    })

    describe('account', () => {
        it('names the administrator in the header, with the full title', async () => {
            const wrapper = await mountApp()

            await openAccount(wrapper)

            expect(
                accountPanel(wrapper)
                    .get('[title="Vous êtes connecté en tant que demo-admin."]')
                    .text()
            ).toBe('demo-admin')
        })

        it.each([
            ['demo', true],
            ['github', false]
        ])(
            'marks the sign-in as simulated only for the demo provider, %s',
            async (provider, simulated) => {
                serveAdmin({ ...administratorSession, user: { provider, id: '1' } })

                const wrapper = await mountApp()

                await openAccount(wrapper)

                expect(accountPanel(wrapper).text().includes('connexion simulée')).toBe(simulated)
            }
        )

        it('signs out through a post form to the logout address', async () => {
            const wrapper = await mountApp()

            await openAccount(wrapper)

            const form = accountPanel(wrapper).get('form')
            expect(form.attributes('method')).toBe('post')
            expect(form.attributes('action')).toBe('/api/auth/logout')
            expect(form.get('[aria-label="Se déconnecter"]').attributes('type')).toBe('submit')
        })
    })

    describe('access lost while a page is open', () => {
        it('shows the sign-in screen at once when a call answers 401, the address unchanged', async () => {
            const wrapper = await mountApp('/nope?a=1')

            await failingCall(401, 'unauthenticated')

            expect(signInLink(wrapper).text()).toBe('Se connecter')
            expect(wrapper.find('#sidebar').exists()).toBe(false)
            expect(router.currentRoute.value.fullPath).toBe('/nope?a=1')
        })

        it('shows the not-administrator screen with the same name when a call answers 403 forbidden', async () => {
            const wrapper = await mountApp()

            await failingCall(403, 'forbidden')

            expect(leafTexts(wrapper)).toContain('Vous êtes connecté en tant que demo-admin.')
            expect(leafTexts(wrapper)).toContain('Ce compte n’est pas celui de l’administrateur.')
            expect(wrapper.find('#sidebar').exists()).toBe(false)
        })

        it.each([
            [403, 'host_refused'],
            [503, 'unavailable']
        ])('keeps the page when a call answers %i %s', async (status, code) => {
            const wrapper = await mountApp()

            await failingCall(status, code)

            expect(wrapper.find('#sidebar').exists()).toBe(true)
        })
    })
})
