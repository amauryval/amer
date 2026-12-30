import { describe, expect, it } from 'vitest'
import releases from '@/changelog/releases'

describe('releases', () => {
    it('has each published version once', () => {
        const published = releases.flatMap(({ version }) => (version === null ? [] : [version]))

        expect(new Set(published).size).toBe(published.length)
    })

    it('has at most one release without a version, and it is the first', () => {
        const unpublished = releases.filter(({ version }) => version === null)

        expect(unpublished.length).toBeLessThanOrEqual(1)
        expect(releases.slice(1).every(({ version }) => version !== null)).toBe(true)
    })

    it('has no empty line', () => {
        const lines = releases.flatMap(({ added, changed, fixed }) => [
            ...added,
            ...changed,
            ...fixed
        ])

        expect(lines.filter((line) => line.trim() === '')).toEqual([])
    })
})
