import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { usePanel } from '@/components/shell/usePanel'

const KEY = 'amer.panel'

describe('usePanel', () => {
    beforeEach(() => {
        localStorage.clear()
    })

    afterEach(() => {
        vi.restoreAllMocks()
    })

    it('is reduced when the reduced panel is stored', () => {
        localStorage.setItem(KEY, 'reduced')

        expect(usePanel().isReduced.value).toBe(true)
    })

    it.each([
        ['absent', null],
        ['unknown', 'huge']
    ])('is wide when the stored choice is %s', (_case, stored) => {
        if (stored !== null) localStorage.setItem(KEY, stored)

        expect(usePanel().isReduced.value).toBe(false)
    })

    it('is wide when the storage refuses to be read, and still toggles', () => {
        vi.spyOn(Storage.prototype, 'getItem').mockImplementation(() => {
            throw new Error('denied')
        })
        const { isReduced, toggle } = usePanel()

        toggle()

        expect(isReduced.value).toBe(true)
    })

    it('stores reduced then wide at each toggle', () => {
        const { isReduced, toggle } = usePanel()

        toggle()
        expect(isReduced.value).toBe(true)
        expect(localStorage.getItem(KEY)).toBe('reduced')

        toggle()
        expect(isReduced.value).toBe(false)
        expect(localStorage.getItem(KEY)).toBe('wide')
    })

    it('toggles when the storage refuses the write', () => {
        vi.spyOn(Storage.prototype, 'setItem').mockImplementation(() => {
            throw new Error('full')
        })
        const { isReduced, toggle } = usePanel()

        toggle()

        expect(isReduced.value).toBe(true)
    })
})
