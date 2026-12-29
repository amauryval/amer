import { mount, type VueWrapper } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import ToastContainer from '@/components/ToastContainer.vue'
import { useToast } from '@/components/composables/useToast'

describe('ToastContainer', () => {
    const { toasts, pushToast, removeToast } = useToast()
    let mounted: VueWrapper | undefined

    const showToasts = () => {
        mounted = mount(ToastContainer)
        return mounted
    }

    beforeEach(() => {
        vi.useFakeTimers()
    })

    afterEach(() => {
        mounted?.unmount()
        mounted = undefined
        for (const { id } of toasts.value) removeToast(id)
        vi.useRealTimers()
    })

    it('shows a finished message as a polite alert, in the calm colour', () => {
        pushToast('Réglages enregistrés.', 'done')
        const wrapper = showToasts()

        expect(wrapper.get('[role="alert"]').text()).toContain('Réglages enregistrés.')
        expect(wrapper.get('[role="alert"] p').classes()).not.toContain('text-error')
        expect(wrapper.get('[aria-live="polite"]').exists()).toBe(true)
    })

    it('shows a failed message in the error colour', () => {
        pushToast('L’envoi a échoué.', 'failed')
        const wrapper = showToasts()

        expect(wrapper.get('[role="alert"] p').text()).toBe('L’envoi a échoué.')
        expect(wrapper.get('[role="alert"] p').classes()).toContain('text-error')
        expect(wrapper.get('[role="alert"]').classes()).toContain('border-error')
    })

    it('shows the messages in the order they were pushed', () => {
        pushToast('Premier.')
        pushToast('Second.', 'failed')
        const wrapper = showToasts()

        expect(wrapper.findAll('[role="alert"] p').map((message) => message.text())).toEqual([
            'Premier.',
            'Second.'
        ])
    })

    it('closes a message with its button', async () => {
        pushToast('Réglages enregistrés.')
        const wrapper = showToasts()

        await wrapper.get('[aria-label="Fermer"]').trigger('click')

        expect(wrapper.find('[role="alert"]').exists()).toBe(false)
    })
})
