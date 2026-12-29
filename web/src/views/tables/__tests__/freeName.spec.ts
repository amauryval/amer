import { describe, expect, it } from 'vitest'
import { freeName } from '@/views/tables/freeName'

describe('freeName', () => {
    it('gives the base when no table takes it', () => {
        expect(freeName('items', ['comments'])).toBe('items')
    })

    it('numbers it from 2 when a table takes it', () => {
        expect(freeName('items', ['items'])).toBe('items_2')
    })

    it('goes on to 3 when 2 is taken too', () => {
        expect(freeName('items', ['items', 'items_2'])).toBe('items_3')
    })

    it('counts a name taken whatever its case', () => {
        expect(freeName('items', ['ITEMS'])).toBe('items_2')
        expect(freeName('Items', ['items_2', 'ITEMS'])).toBe('Items_3')
    })
})
