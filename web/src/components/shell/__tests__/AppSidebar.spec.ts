import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { createMemoryHistory } from 'vue-router'
import AppSidebar from '@/components/shell/AppSidebar.vue'
import { createAppRouter } from '@/router'
import { serveApi } from '@/test/fixtures'

const mountSidebar = async (isReduced: boolean) => {
    const router = createAppRouter(createMemoryHistory())
    await router.push('/')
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

    it('ends with the version', async () => {
        const api = serveApi()
        const wrapper = await mountSidebar(false)
        await flushPromises()

        expect(api).toHaveBeenCalledTimes(1)
        expect(wrapper.get('#sidebar').element.lastElementChild?.textContent).toContain('1.2.3')
    })
})
