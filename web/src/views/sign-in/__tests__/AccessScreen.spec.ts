import { mount, type VueWrapper } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import BeaconMark from '@/components/BeaconMark.vue'
import AccessScreen from '@/views/sign-in/AccessScreen.vue'

const RED = '[--color-beacon:var(--color-error)]'

const lightIsRed = (wrapper: VueWrapper) =>
    wrapper.getComponent(BeaconMark).element.parentElement?.classList.contains(RED) ?? false

describe('AccessScreen', () => {
    it('links the Amer wordmark to the application home', () => {
        const wrapper = mount(AccessScreen)
        const home = wrapper.get('[aria-label="Ouvrir l’application"]')

        expect(home.attributes('href')).toBe('/')
        expect(home.attributes('title')).toBe('Ouvrir l’application')
        expect(home.text()).toBe('amer')
    })

    it('lights its light red when the server does not answer', () => {
        const wrapper = mount(AccessScreen, { props: { down: true } })

        expect(lightIsRed(wrapper)).toBe(true)
    })

    it('keeps its light the usual colour otherwise', () => {
        const wrapper = mount(AccessScreen, { props: { down: false } })

        expect(lightIsRed(wrapper)).toBe(false)
    })
})
