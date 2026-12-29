import { flushPromises, type VueWrapper } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { FieldDefinition, TableDescription } from '@/api/schema'
import {
    byLabel,
    enter,
    isShown,
    makeSchema,
    makeTable,
    openSchema,
    optionOf,
    press,
    refusedBy,
    screenText,
    type,
    type Asked
} from '@/test/server'

const title: FieldDefinition = { name: 'title', type: 'text' }

const sentFields = (changes: () => Asked[]) =>
    (changes().at(-1)?.body as { fields: unknown[] }).fields

const leave = async (label: string) => {
    byLabel(label).dispatchEvent(new Event('blur'))
    await flushPromises()
}

const paste = async (label: string, text: string) => {
    const event = Object.assign(new Event('paste', { bubbles: true, cancelable: true }), {
        clipboardData: { getData: () => text }
    })
    byLabel(label).dispatchEvent(event)
    await flushPromises()
}

const linesShown = () =>
    [...document.querySelectorAll<HTMLInputElement>('input[aria-label^="Choix"]')].map(
        (input) => input.value
    )

const iconNamed = (name: string) =>
    [...document.querySelectorAll('[role="img"]')].some(
        (icon) => icon.getAttribute('aria-label') === name
    )

const boundsOpen = () => {
    const summary = [...document.querySelectorAll('summary')].find(
        (found) => found.textContent.trim() === 'Format et longueur'
    )
    const details = summary?.closest('details')
    if (!details) throw new Error('no format and length')
    return details.open
}

describe('the lists of choices', () => {
    let mounted: VueWrapper | undefined

    afterEach(() => {
        mounted?.unmount()
        mounted = undefined
        vi.unstubAllGlobals()
    })

    const open = async (
        table: Partial<TableDescription> = {},
        answer?: (asked: Asked) => Response | undefined
    ) => {
        const page = await openSchema(
            '/tables/items',
            makeSchema({ items: makeTable({ fields: [title], ...table }) }),
            answer
        )
        mounted = page.wrapper
        return page
    }

    it('are sent as a text with the values, exactly as typed', async () => {
        const { changes } = await open()
        await type('Type', 'choices')
        await type('Choix 1', 'Oui')
        await press('Ajouter un choix')
        await type('Choix 2', ' Non ')
        await press('Enregistrer')

        expect(sentFields(changes)).toEqual([
            { name: 'title', type: 'text', values: ['Oui', ' Non '] }
        ])
    })

    it('take a line on Enter', async () => {
        const { changes } = await open()
        await type('Type', 'choices')
        await type('Choix 1', 'a')
        await enter('Choix 1')
        await type('Choix 2', 'b')
        await press('Enregistrer')

        expect(sentFields(changes)).toEqual([{ name: 'title', type: 'text', values: ['a', 'b'] }])
    })

    it('take a paste as one line each, the blank lines left out', async () => {
        const { changes } = await open()
        await type('Type', 'choices')
        await paste('Choix 1', 'a\nb\n c\n')
        await press('Enregistrer')

        expect(sentFields(changes)).toEqual([
            { name: 'title', type: 'text', values: ['a', 'b', ' c'] }
        ])
    })

    it('move a choice up, and remove one', async () => {
        const { changes } = await open({
            fields: [{ name: 'title', type: 'text', values: ['a', 'b', 'c'] }]
        })
        await press('Réglages du champ')
        await press('Monter le choix 3')

        expect(linesShown()).toEqual(['a', 'c', 'b'])
        expect(byLabel('Monter le choix 1').hasAttribute('disabled')).toBe(true)
        await press('Descendre le choix 1')
        expect(linesShown()).toEqual(['c', 'a', 'b'])
        await press('Retirer le choix 1')
        await press('Enregistrer')

        expect(sentFields(changes)).toEqual([{ name: 'title', type: 'text', values: ['a', 'b'] }])
    })

    it('refuse an empty choice once left, and save nothing', async () => {
        const { changes } = await open()
        await type('Type', 'choices')
        await leave('Choix 1')

        expect(screenText()).toContain('Choix vide.')
        await press('Enregistrer')
        expect(changes()).toHaveLength(0)
    })

    it('refuse a choice twice, and save nothing', async () => {
        const { changes } = await open()
        await type('Type', 'choices')
        await type('Choix 1', 'a')
        await press('Ajouter un choix')
        await type('Choix 2', 'a')

        expect(screenText()).toContain('Ce choix est déjà dans la liste.')
        await press('Enregistrer')
        expect(changes()).toHaveLength(0)
    })

    it('need one choice at least, and save nothing without one', async () => {
        const { changes } = await open({
            fields: [{ name: 'title', type: 'text', values: ['a'] }]
        })
        await press('Réglages du champ')
        await press('Retirer le choix 1')

        expect(screenText()).toContain('Une liste a au moins un choix.')
        await press('Enregistrer')
        expect(changes()).toHaveLength(0)
    })

    it('drop the values of a text made plain, and keep its format and lengths', async () => {
        const { changes } = await open({
            fields: [
                {
                    name: 'title',
                    type: 'text',
                    values: ['a', 'b'],
                    pattern: '[a-z]+',
                    min: 1,
                    max: 5
                }
            ]
        })
        await type('Type', 'text')
        await press('Enregistrer')

        expect(sentFields(changes)).toEqual([
            { name: 'title', type: 'text', pattern: '[a-z]+', min: 1, max: 5 }
        ])
    })

    it('give an integer its values with the same editor', async () => {
        const { changes } = await open({ fields: [{ name: 'level', type: 'integer' }] })
        await press('Réglages du champ')
        await press('Ajouter un choix')
        await type('Choix 1', '3')
        await press('Ajouter un choix')
        await type('Choix 2', '4')
        await press('Enregistrer')

        expect(sentFields(changes)).toEqual([{ name: 'level', type: 'integer', values: [3, 4] }])
    })

    it('keep the format and the lengths of a list folded when none is set', async () => {
        await open({ fields: [{ name: 'title', type: 'text', values: ['a'] }] })
        await press('Réglages du champ')

        expect(boundsOpen()).toBe(false)
    })

    it('open the format and the lengths of a list when one is set', async () => {
        await open({ fields: [{ name: 'title', type: 'text', values: ['a'], pattern: '[a-z]+' }] })
        await press('Réglages du champ')

        expect(boundsOpen()).toBe(true)
    })

    it('open the format and the lengths of a list when the server refuses one', async () => {
        await open(
            { fields: [{ name: 'title', type: 'text', values: ['a'] }] },
            refusedBy([{ path: 'fields.title.pattern', code: 'pattern', params: {} }])
        )
        await press('Réglages du champ')
        await type('Choix 1', 'b')
        await press('Enregistrer')

        expect(boundsOpen()).toBe(true)
    })

    it('is named Liste de choix in the grid and in the form', async () => {
        await open({ fields: [{ name: 'title', type: 'text', values: ['a'] }] })

        expect(iconNamed('Liste de choix')).toBe(true)
        expect(optionOf('Type', 'Liste de choix').selected).toBe(true)
    })

    it('is named Liste de choix in the structure of a table of a component', async () => {
        const page = await openSchema(
            '/tables/shop_orders',
            makeSchema({
                shop_orders: makeTable({
                    component: 'shop',
                    fields: [{ name: 'level', type: 'text', values: ['a'] }]
                })
            })
        )

        mounted = page.wrapper

        expect(iconNamed('Liste de choix')).toBe(true)
    })

    it('show no list of choices for a text without values', async () => {
        await open()

        expect(iconNamed('Liste de choix')).toBe(false)
        expect(isShown('Choix 1')).toBe(false)
    })
})
