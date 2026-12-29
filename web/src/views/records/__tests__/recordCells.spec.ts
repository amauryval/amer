import { describe, expect, it } from 'vitest'
import { exactText } from '../recordCells'

describe('exactText', () => {
    it('writes a decimal with a decimal comma', () => {
        expect(exactText('12.5')).toBe('12,5')
    })

    it('keeps every digit of a large whole number', () => {
        expect(exactText('90071992547409931').replace(/\D/g, '')).toBe('90071992547409931')
    })

    it('keeps the sign and the decimals as they are', () => {
        expect(exactText('-1234.50')).toMatch(/^-1\s?234,50$/)
    })

    it('leaves a text that is not a number as it is', () => {
        expect(exactText('abc')).toBe('abc')
    })
})
