import { afterEach, describe, expect, it } from 'vitest'
import { MIN_WIDTH, useColumnWidths } from '../useColumnWidths'

describe('useColumnWidths', () => {
    afterEach(() => {
        localStorage.clear()
    })

    it('shows a column at its own size until the user gives it one', () => {
        expect(useColumnWidths('k').widthOf('a', 120)).toBe(120)
    })

    it('rounds a width to the pixel and never goes under the minimum', () => {
        const widths = useColumnWidths('k')
        widths.resize('a', 100.4)
        expect(widths.widthOf('a', 120)).toBe(100)
        widths.resize('a', 59.6)
        expect(widths.widthOf('a', 120)).toBe(MIN_WIDTH)
        widths.resize('a', -20)
        expect(widths.widthOf('a', 120)).toBe(MIN_WIDTH)
    })

    it('keeps the widths per key, and puts a column back at its size on reset', () => {
        const widths = useColumnWidths('k')
        widths.resize('a', 150)
        widths.resize('b', 180)
        widths.reset('a')

        expect(useColumnWidths('k').widthOf('a', 120)).toBe(120)
        expect(useColumnWidths('k').widthOf('b', 120)).toBe(180)
        expect(useColumnWidths('other').widthOf('b', 120)).toBe(120)
    })

    it('puts all the columns back at their size on resetAll', () => {
        const widths = useColumnWidths('k')
        widths.resize('a', 150)
        widths.resetAll()

        expect(useColumnWidths('k').widthOf('a', 120)).toBe(120)
    })

    it.each([
        ['a text', '"wide"'],
        ['a width under the minimum', String(MIN_WIDTH - 1)],
        ['null', 'null']
    ])('ignores a stored width that is %s', (_name, stored) => {
        localStorage.setItem('k', `{"a":${stored}}`)

        expect(useColumnWidths('k').widthOf('a', 120)).toBe(120)
    })
})
