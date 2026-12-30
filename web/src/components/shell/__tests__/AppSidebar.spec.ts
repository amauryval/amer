import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { createMemoryHistory } from 'vue-router'
import AppSidebar from '@/components/shell/AppSidebar.vue'
import { createAppRouter } from '@/router'
import { serveApi } from '@/test/fixtures'

const mountSidebar = async (isReduced: boolean, path = '/') => {
    const router = createAppRouter(createMemoryHistory())
    await router.push(path)
    return mount(AppSidebar, {
        props: { isOpen: false, isReduced },
        global: { plugins: [router] }
    })
}

describe('AppSidebar', () => {
    afterEach(() => {
        vi.unstubAllGlobals()
    })

    it('is 56 units wide from a tablet up when wide, and 16 when reduced', async () => {
        const wide = await mountSidebar(false)
        const reduced = await mountSidebar(true)

        expect(wide.get('#sidebar').classes()).toEqual(expect.arrayContaining(['w-64', 'sm:w-56']))
        expect(wide.get('#sidebar').classes()).not.toContain('sm:w-16')
        expect(reduced.get('#sidebar').classes()).toEqual(
            expect.arrayContaining(['w-64', 'sm:w-16'])
        )
        expect(reduced.get('#sidebar').classes()).not.toContain('sm:w-56')
    })

    it('lists the État entry with its text, titled only when reduced', async () => {
        const wide = await mountSidebar(false)
        const reduced = await mountSidebar(true)

        expect(wide.get('#sidebar').get('a').text()).toBe('État')
        expect(wide.get('#sidebar').get('a').attributes('title')).toBeUndefined()
        expect(wide.get('#sidebar').get('a span').classes()).not.toContain('sm:sr-only')
        expect(reduced.get('#sidebar').get('a').attributes('title')).toBe('État')
        expect(reduced.get('#sidebar').get('a span').text()).toBe('État')
        expect(reduced.get('#sidebar').get('a span').classes()).toContain('sm:sr-only')
    })

    it('lists État alone, then the groups Données and Instance, then Documentation, each entry to its page', async () => {
        const wrapper = await mountSidebar(false)
        const navigation = wrapper.get('nav').element

        const groups = [...navigation.children].map((group) => ({
            heading: group.querySelector('p')?.textContent ?? null,
            entries: [...group.querySelectorAll('a')].map((link) => link.textContent)
        }))
        expect(groups).toEqual([
            { heading: null, entries: ['État'] },
            { heading: 'Données', entries: ['Tables', 'Schéma'] },
            {
                heading: 'Instance',
                entries: ['Fonctions', 'API', 'Tâches', 'Archives', 'Migrations', 'Réglages']
            },
            { heading: null, entries: ['Documentation'] }
        ])
        expect(
            [...navigation.querySelectorAll('a')].map((link) => link.getAttribute('href'))
        ).toEqual([
            '/',
            '/records',
            '/diagram',
            '/channels',
            '/apis',
            '/jobs',
            '/archives',
            '/migrations',
            '/settings',
            '/help'
        ])
    })

    it('marks the open page alone with aria-current', async () => {
        const wrapper = await mountSidebar(false, '/jobs')

        const current = wrapper
            .findAll('nav a')
            .filter((link) => link.attributes('aria-current') === 'page')
            .map((link) => link.text())
        expect(current).toEqual(['Tâches'])
    })

    it('ends with the version', async () => {
        const api = serveApi()
        const wrapper = await mountSidebar(false)
        await flushPromises()

        expect(api).toHaveBeenCalledTimes(1)
        expect(wrapper.get('#sidebar').element.lastElementChild?.textContent).toContain('1.2.3')
    })

    it('closes when the version is followed', async () => {
        serveApi()
        const wrapper = await mountSidebar(false)

        await wrapper.get('a[href="/changelog"]').trigger('click')

        expect(wrapper.emitted('close')).toHaveLength(1)
    })
})
