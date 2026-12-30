import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

const setupChanges = async () => {
    vi.resetModules()
    return import('../recentChanges')
}

beforeEach(() => {
    vi.useFakeTimers()
    vi.setSystemTime(new Date('2026-01-01T00:00:00Z'))
})

afterEach(() => {
    vi.useRealTimers()
})

describe('recentChanges', () => {
    it('lists a change until 6 s after it', async () => {
        const { noteChange, recentChanges } = await setupChanges()
        noteChange('items', 'a')

        vi.advanceTimersByTime(5999)
        expect(recentChanges('items').ids).toEqual(['a'])

        vi.advanceTimersByTime(1)
        expect(recentChanges('items').ids).toEqual([])
    })

    it('gives the time left until no change is late, 0 when none is', async () => {
        const { noteChange, recentChanges } = await setupChanges()
        expect(recentChanges('items')).toEqual({ ids: [], wait: 0 })

        noteChange('items', 'a')
        vi.advanceTimersByTime(2000)
        noteChange('items', 'b')
        vi.advanceTimersByTime(500)
        expect(recentChanges('items')).toEqual({ ids: ['a', 'b'], wait: 5500 })

        vi.advanceTimersByTime(3500)
        expect(recentChanges('items')).toEqual({ ids: ['b'], wait: 2000 })

        vi.advanceTimersByTime(2000)
        expect(recentChanges('items')).toEqual({ ids: [], wait: 0 })
    })

    it('lists a record once, its last change counting', async () => {
        const { noteChange, recentChanges } = await setupChanges()
        noteChange('items', 'a')
        vi.advanceTimersByTime(4000)
        noteChange('items', 'a')
        vi.advanceTimersByTime(3000)

        expect(recentChanges('items')).toEqual({ ids: ['a'], wait: 3000 })
    })

    it('lists only the changes of its own table', async () => {
        const { noteChange, recentChanges } = await setupChanges()
        noteChange('items', 'a')
        noteChange('other', 'a')

        expect(recentChanges('items').ids).toEqual(['a'])
        expect(recentChanges('other').ids).toEqual(['a'])
    })
})
