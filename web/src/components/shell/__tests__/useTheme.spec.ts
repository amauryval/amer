import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { startTheme, useTheme } from '@/components/shell/useTheme'
import { stubMatchMedia } from '@/test/fixtures'

const DARK = '(prefers-color-scheme: dark)'
const STORAGE_KEY = 'amer.theme'
const attribute = () => document.documentElement.getAttribute('data-theme')

describe('useTheme', () => {
    beforeEach(() => {
        localStorage.clear()
    })

    afterEach(() => {
        vi.restoreAllMocks()
        vi.unstubAllGlobals()
    })

    it('applies the light theme and keeps the choice', () => {
        const { setTheme, choice } = useTheme()

        setTheme('light')

        expect(attribute()).toBe('paper')
        expect(choice.value).toBe('light')
        expect(localStorage.getItem(STORAGE_KEY)).toBe('light')
    })

    it('applies the dark theme and keeps the choice', () => {
        const { setTheme } = useTheme()

        setTheme('dark')

        expect(attribute()).toBe('ink')
        expect(localStorage.getItem(STORAGE_KEY)).toBe('dark')
    })

    it('follows the system scheme and its later changes', () => {
        const media = stubMatchMedia({ [DARK]: false })
        startTheme()

        expect(attribute()).toBe('paper')
        media.change(DARK, true)
        expect(attribute()).toBe('ink')
        media.change(DARK, false)
        expect(attribute()).toBe('paper')
    })

    it('restores the stored choice at start', () => {
        localStorage.setItem(STORAGE_KEY, 'dark')
        stubMatchMedia({ [DARK]: false })

        startTheme()

        expect(attribute()).toBe('ink')
        expect(useTheme().choice.value).toBe('dark')
    })

    it('means system for an unknown stored value', () => {
        localStorage.setItem(STORAGE_KEY, 'pink')
        stubMatchMedia({ [DARK]: true })

        startTheme()

        expect(attribute()).toBe('ink')
        expect(useTheme().choice.value).toBe('system')
    })

    it('means system when the storage cannot be read', () => {
        vi.spyOn(Storage.prototype, 'getItem').mockImplementation(() => {
            throw new Error('denied')
        })
        stubMatchMedia({ [DARK]: true })

        startTheme()

        expect(attribute()).toBe('ink')
        expect(useTheme().choice.value).toBe('system')
    })

    it('applies the theme when the storage refuses the write', () => {
        vi.spyOn(Storage.prototype, 'setItem').mockImplementation(() => {
            throw new Error('full')
        })
        const { setTheme } = useTheme()

        setTheme('dark')

        expect(attribute()).toBe('ink')
    })
})
