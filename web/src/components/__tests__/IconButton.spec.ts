import { mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import { defineComponent, markRaw } from 'vue'
import IconButton from '@/components/IconButton.vue'

const icon = markRaw(defineComponent({ render: () => null }))

describe('IconButton', () => {
    it('gives its label as title and aria-label, with no text', () => {
        const wrapper = mount(IconButton, { props: { icon, label: 'Ouvrir le menu' } })

        expect(wrapper.attributes('title')).toBe('Ouvrir le menu')
        expect(wrapper.attributes('aria-label')).toBe('Ouvrir le menu')
        expect(wrapper.text()).toBe('')
    })

    it('is neutral by default and ghost on request', () => {
        const neutral = mount(IconButton, { props: { icon, label: 'Réessayer' } })
        const ghost = mount(IconButton, { props: { icon, label: 'Réessayer', variant: 'ghost' } })

        expect(neutral.classes()).toContain('btn-neutral')
        expect(ghost.classes()).toContain('btn-ghost')
    })

    it('emits its click to the listener of the parent', async () => {
        const onClick = vi.fn()
        const wrapper = mount(IconButton, {
            props: { icon, label: 'Réessayer' },
            attrs: { onClick }
        })

        await wrapper.trigger('click')

        expect(onClick).toHaveBeenCalledTimes(1)
    })
})
