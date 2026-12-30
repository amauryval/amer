import { afterEach, describe, expect, it, vi } from 'vitest'
import { forgetChoices, moveChoices } from '../tableChoices'

const setupChoices = (
    table: string,
    columns: string | null = 'title',
    widths: string | null = '160'
) => {
    if (columns !== null) localStorage.setItem(`amer.columns.${table}`, columns)
    if (widths !== null) localStorage.setItem(`amer.widths.${table}`, widths)
}

const choicesOf = (table: string) => ({
    columns: localStorage.getItem(`amer.columns.${table}`),
    widths: localStorage.getItem(`amer.widths.${table}`)
})

describe('the choices of a table', () => {
    afterEach(() => {
        localStorage.clear()
        vi.restoreAllMocks()
    })

    it('moves both choices to the new name and removes the former ones', () => {
        setupChoices('items')

        moveChoices('items', 'things')

        expect(choicesOf('things')).toEqual({ columns: 'title', widths: '160' })
        expect(choicesOf('items')).toEqual({ columns: null, widths: null })
    })

    it('replaces what was under the new name, where the former table had no choice', () => {
        setupChoices('things', 'kind', '200')

        moveChoices('items', 'things')

        expect(choicesOf('things')).toEqual({ columns: null, widths: null })
    })

    it('replaces what was under the new name, where the former table had one choice', () => {
        setupChoices('things', 'kind', '200')
        setupChoices('items', 'title', null)

        moveChoices('items', 'things')

        expect(choicesOf('things')).toEqual({ columns: 'title', widths: null })
        expect(choicesOf('items')).toEqual({ columns: null, widths: null })
    })

    it('forgets both choices of a table, and none of another', () => {
        setupChoices('items')
        setupChoices('tags', 'kind', '200')

        forgetChoices('items')

        expect(choicesOf('items')).toEqual({ columns: null, widths: null })
        expect(choicesOf('tags')).toEqual({ columns: 'kind', widths: '200' })
    })

    it('breaks nothing when the storage refuses', () => {
        for (const method of ['getItem', 'setItem', 'removeItem'] as const) {
            vi.spyOn(Storage.prototype, method).mockImplementation(() => {
                throw new Error('denied')
            })
        }

        expect(() => moveChoices('items', 'things')).not.toThrow()
        expect(() => forgetChoices('items')).not.toThrow()
    })
})
