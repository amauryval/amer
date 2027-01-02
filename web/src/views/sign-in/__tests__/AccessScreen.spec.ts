import { mount, type VueWrapper } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import BeaconMark from '@/components/BeaconMark.vue'
import AccessScreen from '@/views/sign-in/AccessScreen.vue'

const RED = '[--color-beacon:var(--color-error)]'

const lightIsRed = (wrapper: VueWrapper) =>
    wrapper.getComponent(BeaconMark).element.parentElement?.classList.contains(RED) ?? false

describe('AccessScreen', () => {
    it('keeps the Amer wordmark as a heading on the signed-out screen', () => {
        const wrapper = mount(AccessScreen)

        expect(wrapper.get('h1').text()).toBe('amer')
        expect(wrapper.find('h1 a').exists()).toBe(false)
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
