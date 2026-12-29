import { afterEach, describe, expect, it, vi } from 'vitest'
import { useStoredMap } from '../storedMap'

const isNumber = (value: unknown): value is number => typeof value === 'number'

describe('useStoredMap', () => {
    afterEach(() => {
        localStorage.clear()
        vi.restoreAllMocks()
    })

    it('reads back what was set under its key, once remounted', () => {
        useStoredMap('k', isNumber).set('a', 3)

        expect(useStoredMap('k', isNumber).get('a')).toBe(3)
        expect(useStoredMap('other', isNumber).get('a')).toBeUndefined()
    })

    it.each(['not json', 'null', '[1, 2]', '3'])('starts empty from the stored %s', (text) => {
        localStorage.setItem('k', text)

        expect(useStoredMap('k', isNumber).get('a')).toBeUndefined()
    })

    it('leaves out the entries the check refuses', () => {
        localStorage.setItem('k', JSON.stringify({ a: 1, b: 'x', c: null }))
        const map = useStoredMap('k', isNumber)

        expect([map.get('a'), map.get('b'), map.get('c')]).toEqual([1, undefined, undefined])
    })

    it('removes one entry and clears all, both kept on the device', () => {
        const map = useStoredMap('k', isNumber)
        map.set('a', 1)
        map.set('b', 2)
        map.remove('a')

        expect(JSON.parse(localStorage.getItem('k') ?? '')).toEqual({ b: 2 })
        map.clear()
        expect(JSON.parse(localStorage.getItem('k') ?? '')).toEqual({})
        expect(map.get('b')).toBeUndefined()
    })

    it('works without a storage: a value lasts the visit', () => {
        vi.spyOn(Storage.prototype, 'getItem').mockImplementation(() => {
            throw new Error('denied')
        })
        vi.spyOn(Storage.prototype, 'setItem').mockImplementation(() => {
            throw new Error('denied')
        })
        const map = useStoredMap('k', isNumber)
        map.set('a', 4)

        expect(map.get('a')).toBe(4)
    })
})
