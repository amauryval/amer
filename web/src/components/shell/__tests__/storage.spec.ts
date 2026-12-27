import { afterEach, describe, expect, it, vi } from 'vitest'
import { readStored, writeStored } from '@/components/shell/storage'

const KEY = 'amer.test'

describe('readStored', () => {
    afterEach(() => {
        vi.restoreAllMocks()
        localStorage.clear()
    })

    it('gives the stored value, or null when absent', () => {
        localStorage.setItem(KEY, 'wide')

        expect(readStored(KEY)).toBe('wide')
        expect(readStored('amer.absent')).toBeNull()
    })

    it('gives null when the storage refuses to be read', () => {
        vi.spyOn(Storage.prototype, 'getItem').mockImplementation(() => {
            throw new Error('denied')
        })

        expect(readStored(KEY)).toBeNull()
    })
})

describe('writeStored', () => {
    afterEach(() => {
        vi.restoreAllMocks()
        localStorage.clear()
    })

    it('keeps the value', () => {
        writeStored(KEY, 'reduced')

        expect(localStorage.getItem(KEY)).toBe('reduced')
    })

    it('does not throw when the storage refuses the write', () => {
        vi.spyOn(Storage.prototype, 'setItem').mockImplementation(() => {
            throw new Error('full')
        })

        expect(() => writeStored(KEY, 'reduced')).not.toThrow()
    })
})
