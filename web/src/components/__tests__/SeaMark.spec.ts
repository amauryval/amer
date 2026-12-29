import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import type { Access } from '@/components/access'
import SeaMark from '@/components/SeaMark.vue'

describe('SeaMark', () => {
    it.each<[Access, string, string]>([
        ['closed', 'Fermée', 'Lue par l’administrateur seul'],
        ['roles', 'Réservée', 'Lue par des rôles ou des personnes connectées'],
        ['public', 'Publique', 'Lue par tout le monde']
    ])('reads the word of the %s access, its hint as title', (access, word, hint) => {
        const wrapper = mount(SeaMark, { props: { access } })

        expect(wrapper.text()).toBe(word)
        expect(wrapper.attributes('title')).toBe(hint)
    })

    it('keeps the word for the screen readers only, unless named', () => {
        const wrapper = mount(SeaMark, { props: { access: 'public' } })

        expect(wrapper.get('span > span').classes()).toContain('sr-only')
    })

    it('shows the word when named', () => {
        const wrapper = mount(SeaMark, { props: { access: 'public', named: true } })

        expect(wrapper.get('span > span').classes()).not.toContain('sr-only')
    })
})
