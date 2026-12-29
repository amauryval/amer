import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { createMemoryHistory, RouterView } from 'vue-router'
import { createAppRouter } from '@/router'
import { aReply, serveArchives } from '@/test/archives'
import { leafTexts } from '@/test/fixtures'

describe('router', () => {
    let mounted: VueWrapper | undefined

    afterEach(() => {
        mounted?.unmount()
        mounted = undefined
        vi.unstubAllGlobals()
    })

    const open = async (path: string) => {
        serveArchives([aReply()])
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

    it.each([
        ['/', 'state'],
        ['/tables', 'tables'],
        ['/tables/items', 'table'],
        ['/diagram', 'diagram'],
        ['/records', 'records'],
        ['/records/items', 'records-table'],
        ['/records/items/a1', 'record'],
        ['/new-record/items', 'record-new'],
        ['/channels/tables', 'channel-tables'],
        ['/channels/tables/items', 'channel-table'],
        ['/channels', 'channels'],
        ['/channels/functions/contact', 'channel-function'],
        ['/versions', 'versions'],
        ['/versions/v1', 'version'],
        ['/jobs', 'jobs'],
        ['/archives', 'archives'],
        ['/migrations', 'migrations'],
        ['/settings', 'settings']
    ])('routes %s to the page %s, at the same path', (path, name) => {
        const resolved = createAppRouter(createMemoryHistory()).resolve(path)

        expect([resolved.name, resolved.path]).toEqual([name, path])
    })

    it.each([
        ['/tables', 'Tables · Amer'],
        ['/tables/items', 'items · Tables · Amer'],
        ['/records/items', 'items · Tables · Amer'],
        ['/channels/tables', 'Tables · Amer'],
        ['/channels/tables/items', 'items · Tables · Amer'],
        ['/channels', 'Fonctions · Amer'],
        ['/channels/functions/contact', 'contact · Fonctions · Amer'],
        ['/diagram', 'Schéma · Amer'],
        ['/migrations', 'Migrations · Amer'],
        ['/versions', 'Versions d’API · Amer'],
        ['/versions/v1', 'v1 · Versions d’API · Amer']
    ])('titles %s as %s', async (path, title) => {
        const router = createAppRouter(createMemoryHistory())
        await router.push(path)

        expect(document.title).toBe(title)
    })
})
