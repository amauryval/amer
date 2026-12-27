import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { createMemoryHistory, RouterView } from 'vue-router'
import { createAppRouter } from '@/router'
import { leafTexts, serveApi } from '@/test/fixtures'

describe('router', () => {
    let mounted: VueWrapper | undefined

    afterEach(() => {
        mounted?.unmount()
        mounted = undefined
        vi.unstubAllGlobals()
    })

    const open = async (path: string) => {
        serveApi()
        const router = createAppRouter(createMemoryHistory())
        await router.push(path)
        const wrapper = mount(RouterView, { global: { plugins: [router] } })
        mounted = wrapper
        return { router, wrapper }
    }

    it('titles the state page', async () => {
        await open('/')

        expect(document.title).toBe('État · Amer')
    })

    it('titles the not found page of an unknown address, and links back to the state page', async () => {
        const { wrapper } = await open('/nope')

        expect(document.title).toBe('Page introuvable · Amer')
        expect(leafTexts(wrapper)).toContain('Cette adresse ne correspond à aucune page.')
        expect(wrapper.get('a').attributes('href')).toBe('/')
        expect(wrapper.get('a').attributes('aria-label')).toBe('Revenir à l’état de l’instance')
    })

    it('goes back to the state page from the not found page', async () => {
        const { router, wrapper } = await open('/nope')

        await wrapper.get('[aria-label="Revenir à l’état de l’instance"]').trigger('click')
        await flushPromises()

        expect(router.currentRoute.value.name).toBe('state')
        expect(document.title).toBe('État · Amer')
    })
})
