import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { createMemoryHistory } from 'vue-router'
import SidebarVersion from '@/components/shell/SidebarVersion.vue'
import { createAppRouter } from '@/router'
import { leafTexts, serveApi } from '@/test/fixtures'

const mountVersion = async (reduced: boolean) => {
    const router = createAppRouter(createMemoryHistory())
    await router.push('/')
    return mount(SidebarVersion, { props: { reduced }, global: { plugins: [router] } })
}

describe('SidebarVersion', () => {
    afterEach(() => {
        vi.unstubAllGlobals()
    })

    it('reads the version once and titles it with its commit and build date', async () => {
        const api = serveApi()
        const wrapper = await mountVersion(false)
        await flushPromises()

        expect(api).toHaveBeenCalledTimes(1)
        expect(api).toHaveBeenCalledWith('/api/version', expect.anything())
        expect(leafTexts(wrapper)).toContain('1.2.3')
        expect(wrapper.get('[title="Commit abc1234 du 27/12/2026"]').exists()).toBe(true)
    })

    it('titles the version whole, with its commit and build date, when reduced', async () => {
        serveApi()
        const wrapper = await mountVersion(true)
        await flushPromises()

        expect(wrapper.get('[title="1.2.3 · Commit abc1234 du 27/12/2026"]').exists()).toBe(true)
    })

    it('shows a dash and no title when the read fails', async () => {
        vi.stubGlobal(
            'fetch',
            vi.fn(() => Promise.resolve(new Response('', { status: 500 })))
        )
        const wrapper = await mountVersion(false)
        await flushPromises()

        expect(leafTexts(wrapper)).toContain('—')
        expect(wrapper.find('[title]').exists()).toBe(false)
        expect(wrapper.get('a').attributes('href')).toBe('/changelog')
    })

    it('links to the changelog, named Ouvrir le changelog', async () => {
        serveApi()
        const wrapper = await mountVersion(false)
        await flushPromises()

        expect(wrapper.get('a').attributes('href')).toBe('/changelog')
        expect(wrapper.get('a').text()).toContain('Ouvrir le changelog')
    })
})
