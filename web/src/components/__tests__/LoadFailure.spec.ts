import { mount, type VueWrapper } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import AlertMessage from '@/components/AlertMessage.vue'
import BeaconMark from '@/components/BeaconMark.vue'
import LoadFailure from '@/components/LoadFailure.vue'

const RED = '[--color-beacon:var(--color-error)]'
const RETRY = '[aria-label="Réessayer"]'

const mountFailure = (code: string) => mount(LoadFailure, { props: { code } })

const lightIsRed = (wrapper: VueWrapper) =>
    wrapper.getComponent(BeaconMark).element.parentElement?.classList.contains(RED) ?? false

describe('LoadFailure', () => {
    it('shows the server does not answer in an alert, under a lighthouse lit in the error red', () => {
        const wrapper = mountFailure('unreachable')

        expect(wrapper.get('[role="alert"] p').text()).toBe('Le serveur ne répond pas.')
        expect(wrapper.getComponent(BeaconMark).props('lit')).toBe(true)
        expect(lightIsRed(wrapper)).toBe(true)
        expect(wrapper.findComponent(AlertMessage).exists()).toBe(false)
    })

    it('emits retry once per click on the retry button of a server that does not answer', async () => {
        const wrapper = mountFailure('unreachable')

        await wrapper.get(`[role="alert"] ${RETRY}`).trigger('click')

        expect(wrapper.emitted('retry')).toHaveLength(1)
    })

    it.each([
        ['internal', 'Le serveur a rencontré une erreur.'],
        ['unavailable', 'Le service ne répond pas pour le moment.']
    ])(
        'shows the usual error message of %s with its retry button, and no lighthouse',
        async (code, message) => {
            const wrapper = mountFailure(code)

            expect(wrapper.findComponent(AlertMessage).text()).toContain(message)
            expect(wrapper.findComponent(BeaconMark).exists()).toBe(false)

            await wrapper.get(RETRY).trigger('click')

            expect(wrapper.emitted('retry')).toHaveLength(1)
        }
    )
})
