import { flushPromises, mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import { createMemoryHistory } from 'vue-router'
import { createAppRouter } from '@/router'
import NotFoundView from '@/views/not-found/NotFoundView.vue'

describe('NotFoundView', () => {
    it('tells that the page is lost, and why', async () => {
        const router = createAppRouter(createMemoryHistory())
        await router.push('/nope')

        const wrapper = mount(NotFoundView, { global: { plugins: [router] } })

        expect(wrapper.text()).toContain('Perdu en mer')
        expect(wrapper.text()).toContain('Cette adresse ne correspond à aucune page.')
    })

    it('links back to the state of the instance', async () => {
        const router = createAppRouter(createMemoryHistory())
        await router.push('/nope')
        const wrapper = mount(NotFoundView, { global: { plugins: [router] } })

        expect(wrapper.get('a').text()).toBe('Revenir à l’état de l’instance')

        await wrapper.get('a').trigger('click')
        await flushPromises()

        expect(router.currentRoute.value.name).toBe('state')
    })
})
