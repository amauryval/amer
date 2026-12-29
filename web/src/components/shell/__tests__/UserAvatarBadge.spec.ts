import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import UserAvatarBadge from '@/components/shell/UserAvatarBadge.vue'

describe('UserAvatarBadge', () => {
    it.each([
        ['demo-admin', 'D'],
        ['  ada', 'A'],
        ['élodie', 'É'],
        ['', '']
    ])('shows the capital initial of the name %s', (name, initial) => {
        const wrapper = mount(UserAvatarBadge, { props: { name } })

        expect(wrapper.text()).toBe(initial)
    })
})
