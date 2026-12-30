import { describe, expect, it, vi } from 'vitest'
import {
    exactText,
    formatAgo,
    formatDate,
    formatDuration,
    formatElapsed,
    formatSize
} from '@/i18n/formats'
import { setupParisClock } from '@/test/fixtures'

describe('formatSize', () => {
    it.each([
        [0, '0\u00a0Ko'],
        [512, '0,5\u00a0Ko'],
        [1536, '1,5\u00a0Ko'],
        [1048575, '1\u00a0Mo'],
        [1048576, '1\u00a0Mo'],
        [1073741824, '1\u00a0Go']
    ])('formats %i bytes as %s', (bytes, text) => {
        expect(formatSize(bytes)).toBe(text)
    })

    it('keeps the gigabytes beyond the terabyte', () => {
        expect(formatSize(5 * 1024 ** 4)).toMatch(/^5\s?120\u00a0Go$/)
    })
})

describe('formatDuration', () => {
    it('gives milliseconds with two decimals at most', () => {
        expect(formatDuration(1.234)).toBe('1,23\u00a0ms')
    })
})

describe('formatElapsed', () => {
    it.each([
        [192000, '3\u00a0min 12\u00a0s'],
        [180000, '3\u00a0min'],
        [0, '0\u00a0s'],
        [7500000, '2\u00a0h 5\u00a0min'],
        [7200000, '2\u00a0h']
    ])('formats %i milliseconds as %s', (milliseconds, text) => {
        expect(formatElapsed(milliseconds)).toBe(text)
    })
})

describe('formatAgo', () => {
    setupParisClock()

    const before = (seconds: number) => new Date(Date.now() - seconds * 1000).toISOString()

    it.each([
        [0, 'à l’instant'],
        [59, 'à l’instant'],
        [60, 'il y a 1 minute'],
        [3599, 'il y a 59 minutes'],
        [3600, 'il y a 1 heure'],
        [86399, 'il y a 23 heures'],
        [3 * 86400 + 43200, 'il y a 3 jours'],
        [2592000, 'il y a 1 mois'],
        [31536000, 'il y a 1 an'],
        [2 * 31536000 + 1, 'il y a 2 ans']
    ])('gives the largest unit filled, rounded down, for %i seconds ago: %s', (seconds, text) => {
        expect(formatAgo(before(seconds))).toBe(text)
    })

    it('gives a dash for an unknown date', () => {
        expect(formatAgo('unknown')).toBe('—')
    })
})

describe('formatDate', () => {
    setupParisClock()

    it('gives a dash for an unknown date', () => {
        expect(formatDate('unknown')).toBe('—')
    })

    it('gives the time of a date in the local time zone', () => {
        expect(formatDate('2026-12-27T13:32:05Z', 'time')).toBe('14:32:05')
    })

    it('gives the UTC day of a date, whatever the time zone', () => {
        vi.stubEnv('TZ', 'America/Los_Angeles')

        expect(formatDate('2026-12-27', 'dayUtc')).toBe('27/12/2026')
    })
})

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
