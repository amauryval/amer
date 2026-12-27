import { mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import { defineComponent, markRaw } from 'vue'
import IconButton from '@/components/IconButton.vue'

const icon = markRaw(defineComponent({ render: () => null }))

describe('IconButton', () => {
    it('gives its label as title and aria-label, with no text', () => {
        const wrapper = mount(IconButton, {
            props: { icon, tone: 'move', label: 'Ouvrir le menu' }
        })

        expect(wrapper.attributes('title')).toBe('Ouvrir le menu')
        expect(wrapper.attributes('aria-label')).toBe('Ouvrir le menu')
        expect(wrapper.text()).toBe('')
    })

    it.each([
        ['create', 'btn-success'],
        ['save', 'btn-primary'],
        ['remove', 'btn-error'],
        ['danger', 'btn-error'],
        ['open', 'btn-info'],
        ['move', 'btn-accent']
    ] as const)('has the colour of what it does: %s', (tone, colour) => {
        const wrapper = mount(IconButton, { props: { icon, tone, label: 'Réessayer' } })

        expect(wrapper.classes()).toContain(colour)
    })

    it('emits its click to the listener of the parent', async () => {
        const onClick = vi.fn()
        const wrapper = mount(IconButton, {
            props: { icon, tone: 'open', label: 'Réessayer' },
            attrs: { onClick }
        })

        await wrapper.trigger('click')

        expect(onClick).toHaveBeenCalledTimes(1)
    })
})
