import { describe, expect, it, vi } from 'vitest'
import { formatDate, formatDuration, formatSize } from '@/i18n/formats'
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
