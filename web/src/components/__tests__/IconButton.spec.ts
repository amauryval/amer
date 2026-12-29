import { mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import { defineComponent, markRaw } from 'vue'
import IconButton from '@/components/IconButton.vue'

const icon = markRaw(defineComponent({ render: () => null }))

describe('IconButton', () => {
    it('gives its label as title and aria-label, with no text', () => {
        const wrapper = mount(IconButton, {
            props: { icon, tone: 'plain', label: 'Ouvrir le menu' }
        })

        expect(wrapper.attributes('title')).toBe('Ouvrir le menu')
        expect(wrapper.attributes('aria-label')).toBe('Ouvrir le menu')
        expect(wrapper.text()).toBe('')
    })

    it('shows its label beside the icon when named', () => {
        const wrapper = mount(IconButton, {
            props: { icon, tone: 'main', label: 'Faire une archive maintenant', named: true }
        })

        expect(wrapper.text()).toBe('Faire une archive maintenant')
        expect(wrapper.attributes('aria-label')).toBe('Faire une archive maintenant')
    })

    it.each([
        ['main', 'btn-primary'],
        ['danger', 'btn-error'],
        ['remove', 'hover:bg-error/10'],
        ['plain', 'hover:bg-base-content/8']
    ] as const)('has the look of its tone: %s', (tone, look) => {
        const wrapper = mount(IconButton, { props: { icon, tone, label: 'Réessayer' } })

        expect(wrapper.classes().join(' ')).toContain(look)
    })

    it('emits its click to the listener of the parent', async () => {
        const onClick = vi.fn()
        const wrapper = mount(IconButton, {
            props: { icon, tone: 'plain', label: 'Réessayer' },
            attrs: { onClick }
        })

        await wrapper.trigger('click')

        expect(onClick).toHaveBeenCalledTimes(1)
    })
})
