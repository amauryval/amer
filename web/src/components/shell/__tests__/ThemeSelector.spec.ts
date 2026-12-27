import { mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import ThemeSelector from '@/components/shell/ThemeSelector.vue'
import { startTheme } from '@/components/shell/useTheme'
import { stubMatchMedia } from '@/test/fixtures'

const attribute = () => document.documentElement.getAttribute('data-theme')

describe('ThemeSelector', () => {
    beforeEach(() => {
        localStorage.clear()
        stubMatchMedia()
        startTheme()
    })

    afterEach(() => {
        vi.unstubAllGlobals()
    })

    it('offers the light, dark and system themes, the system one chosen at first', () => {
        const wrapper = mount(ThemeSelector)

        expect(wrapper.get('[role="group"]').attributes('aria-label')).toBe('Thème')
        expect(wrapper.get('[aria-label="Système"]').attributes('aria-pressed')).toBe('true')
        expect(wrapper.get('[aria-label="Sombre"]').attributes('aria-pressed')).toBe('false')
    })

    it('applies and keeps the theme chosen', async () => {
        const wrapper = mount(ThemeSelector)

        await wrapper.get('[aria-label="Sombre"]').trigger('click')

        expect(attribute()).toBe('ink')
        expect(localStorage.getItem('amer.theme')).toBe('dark')
        expect(wrapper.get('[aria-label="Sombre"]').attributes('aria-pressed')).toBe('true')
    })
})
