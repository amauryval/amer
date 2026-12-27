import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import SidebarVersion from '@/components/shell/SidebarVersion.vue'
import { leafTexts, serveApi } from '@/test/fixtures'

describe('SidebarVersion', () => {
    afterEach(() => {
        vi.unstubAllGlobals()
    })

    it('reads the version once and titles it with its commit and build date', async () => {
        const api = serveApi()
        const wrapper = mount(SidebarVersion, { props: { reduced: false } })
        await flushPromises()

        expect(api).toHaveBeenCalledTimes(1)
        expect(api).toHaveBeenCalledWith('/api/version', expect.anything())
        expect(leafTexts(wrapper)).toContain('1.2.3')
        expect(wrapper.get('[title="Commit abc1234 du 27/12/2026"]').exists()).toBe(true)
    })

    it('titles the version whole, with its commit and build date, when reduced', async () => {
        serveApi()
        const wrapper = mount(SidebarVersion, { props: { reduced: true } })
        await flushPromises()

        expect(wrapper.get('[title="1.2.3 · Commit abc1234 du 27/12/2026"]').exists()).toBe(true)
    })

    it('shows a dash and no title when the read fails', async () => {
        vi.stubGlobal(
            'fetch',
            vi.fn(() => Promise.resolve(new Response('', { status: 500 })))
        )
        const wrapper = mount(SidebarVersion, { props: { reduced: false } })
        await flushPromises()

        expect(leafTexts(wrapper)).toContain('—')
        expect(wrapper.find('[title]').exists()).toBe(false)
    })
})
