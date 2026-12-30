import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { Release } from '@/changelog/types'
import { t } from '@/i18n/text'
import { makeStatus, serveApi } from '@/test/fixtures'

const chunk = vi.hoisted(() => ({ releases: [] as Release[], fails: false }))

vi.mock('@/changelog/releases', () => ({
    get default() {
        if (chunk.fails) throw new Error('offline')
        return chunk.releases
    }
}))

const release = (overrides: Partial<Release>): Release => ({
    version: '1.2.3',
    date: '2026-12-27',
    added: [],
    changed: [],
    fixed: [],
    ...overrides
})

const serveVersion = (version: string) => {
    const status = makeStatus()
    return serveApi({ ...status, version: { ...status.version, version } })
}

const titles = (wrapper: VueWrapper, selector: 'h2' | 'h3') =>
    wrapper.findAll(selector).map((heading) => heading.text())

const mountPage = async () => {
    vi.resetModules()
    const { default: ChangelogView } = await import('@/views/changelog/ChangelogView.vue')
    const wrapper = mount(ChangelogView)
    await flushPromises()
    return wrapper
}

describe('ChangelogView', () => {
    beforeEach(() => {
        chunk.releases = []
        chunk.fails = false
        serveApi()
    })

    afterEach(() => {
        vi.unstubAllGlobals()
    })

    it('lists the releases in the order given, Unreleased first', async () => {
        chunk.releases = [
            release({ version: null, date: null, added: ['a'] }),
            release({ version: '1.2.3', added: ['b'] }),
            release({ version: '1.2.2', added: ['c'] })
        ]
        const wrapper = await mountPage()

        expect(titles(wrapper, 'h2')).toEqual([
            'Unreleased',
            expect.stringContaining('1.2.3'),
            expect.stringContaining('1.2.2')
        ])
    })

    it('leaves out an empty group', async () => {
        chunk.releases = [release({ added: ['a'], fixed: ['b'] })]
        const wrapper = await mountPage()

        expect(titles(wrapper, 'h3')).toEqual(['Added', 'Fixed'])
    })

    it('leaves out an Unreleased with three empty lists', async () => {
        chunk.releases = [
            release({ version: null, date: null }),
            release({ version: '1.2.3', added: ['a'] })
        ]
        const wrapper = await mountPage()

        expect(titles(wrapper, 'h2')).toEqual([expect.stringContaining('1.2.3')])
    })

    it('says so for a published release that brings nothing visible', async () => {
        chunk.releases = [release({ version: '1.2.2' })]
        const wrapper = await mountPage()

        expect(wrapper.get('section p').text()).toBe('No visible change.')
    })

    it('gives each published release its ISO date, and none to what is not published', async () => {
        chunk.releases = [
            release({ version: null, date: null, added: ['a'] }),
            release({ version: '1.2.3', date: '2026-12-27', added: ['b'] })
        ]
        const wrapper = await mountPage()

        const dates = wrapper.findAll('time')
        expect(dates).toHaveLength(1)
        expect(dates[0].attributes('datetime')).toBe('2026-12-27')
        expect(dates[0].text()).toBe('2026-12-27')
    })

    it('marks its content as English for the browser', async () => {
        chunk.releases = [release({ added: ['a'] })]
        const wrapper = await mountPage()

        expect(wrapper.get('[lang="en"]').findAll('section')).toHaveLength(1)
    })

    it.each([
        ['1.2.3', '1.2.3'],
        ['v1.2.3', '1.2.3'],
        ['1.2.3', 'v1.2.3']
    ])('marks the release served as Installed: release %s, served %s', async (version, served) => {
        serveVersion(served)
        chunk.releases = [
            release({ version, added: ['a'] }),
            release({ version: '1.2.2', added: ['b'] })
        ]
        const wrapper = await mountPage()

        const installed = wrapper
            .findAll('section')
            .filter((section) => section.text().includes('Installed'))
        expect(installed).toHaveLength(1)
        expect(installed[0].get('h2').text()).toContain('1.2.3')
    })

    it('marks nothing as Installed for a development build', async () => {
        serveVersion('dev')
        chunk.releases = [release({ added: ['a'] })]
        const wrapper = await mountPage()

        expect(wrapper.text()).not.toContain('Installed')
    })

    it('marks nothing as Installed when the version cannot be read', async () => {
        vi.stubGlobal(
            'fetch',
            vi.fn(() => Promise.resolve(new Response('', { status: 500 })))
        )
        chunk.releases = [release({ added: ['a'] })]
        const wrapper = await mountPage()

        expect(wrapper.text()).not.toContain('Installed')
    })

    it('says a failed loading, and loads again when asked', async () => {
        chunk.fails = true
        chunk.releases = [release({ added: ['a'] })]
        const wrapper = await mountPage()

        expect(wrapper.text()).toContain(t('changelog.failed'))

        chunk.fails = false
        await wrapper.get('[aria-label="Réessayer"]').trigger('click')
        await flushPromises()

        expect(wrapper.text()).not.toContain(t('changelog.failed'))
        expect(titles(wrapper, 'h2')).toHaveLength(1)
    })
})
