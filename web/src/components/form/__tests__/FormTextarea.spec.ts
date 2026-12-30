import { mount, type VueWrapper } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import FormTextarea from '../FormTextarea.vue'

const setupTextarea = (props: { hint?: string; errors?: string[] } = {}) =>
    mount(FormTextarea, { props: { label: 'Forme', modelValue: '', ...props } })

const describedIds = (wrapper: VueWrapper): string[] =>
    (wrapper.find('textarea').attributes('aria-describedby') ?? '').split(' ').filter(Boolean)

const textOf = (wrapper: VueWrapper, id: string): string => wrapper.find(`[id="${id}"]`).text()

describe('FormTextarea', () => {
    it('ties its hint to the textarea', () => {
        const wrapper = setupTextarea({ hint: 'GeoJSON attendu.' })
        const ids = describedIds(wrapper)

        expect(ids).toHaveLength(1)
        expect(textOf(wrapper, ids[0])).toBe('GeoJSON attendu.')
    })

    it('ties its errors to the textarea after the hint', () => {
        const wrapper = setupTextarea({ hint: 'GeoJSON attendu.', errors: ['Forme invalide.'] })
        const [hint, errors] = describedIds(wrapper)

        expect(textOf(wrapper, hint)).toBe('GeoJSON attendu.')
        expect(textOf(wrapper, errors)).toContain('Forme invalide.')
    })

    it('ties its errors alone when there is no hint', () => {
        const wrapper = setupTextarea({ errors: ['Forme invalide.'] })
        const ids = describedIds(wrapper)

        expect(ids).toHaveLength(1)
        expect(textOf(wrapper, ids[0])).toContain('Forme invalide.')
    })

    it('ties nothing when there is neither hint nor error', () => {
        expect(setupTextarea().find('textarea').attributes('aria-describedby')).toBeUndefined()
    })
})
