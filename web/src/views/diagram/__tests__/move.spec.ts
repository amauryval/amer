import { flushPromises, type VueWrapper } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { Places } from '@/api/diagram'
import { jsonResponse } from '@/test/fixtures'
import { byLabel, makeSchema, makeTable, openPage, screenText, serveSchema } from '@/test/server'

const KEPT: Places = { items: { x: 40, y: 40 } }
const NOT_KEPT = 'La place des cartes n’a pas pu être gardée.'

type Answer = Parameters<typeof serveSchema>[1]

const pointer = (name: string, x: number, y: number, pointerId = 1) =>
    Object.assign(new MouseEvent(name, { bubbles: true, clientX: x, clientY: y }), { pointerId })

const at = (selector: string) => {
    const found = document.querySelector(selector)
    if (!found) throw new Error(`nothing matches ${selector}`)
    return found
}

const header = () => at('[data-table="items"] > header')

const name = () => at('[data-table="items"] header h2 a')

const styleOf = (property: 'left' | 'top') => {
    const card = at('[data-table="items"]')
    return card instanceof HTMLElement ? card.style[property] : ''
}

describe('moving the cards', () => {
    let mounted: VueWrapper | undefined

    beforeEach(() => {
        Object.defineProperty(document, 'elementFromPoint', {
            configurable: true,
            value: () => null
        })
    })

    afterEach(() => {
        mounted?.unmount()
        mounted = undefined
        localStorage.clear()
        vi.useRealTimers()
        vi.unstubAllGlobals()
        Reflect.deleteProperty(document, 'elementFromPoint')
    })

    const setup = async (cards: Places = KEPT, answer?: Answer) => {
        const server = serveSchema(makeSchema({ items: makeTable(), tags: makeTable() }), answer)
        server.served.cards = cards
        const page = await openPage('/diagram')
        mounted = page.wrapper
        return { server, router: page.router }
    }

    const drag = (source: Element, distance: number) => {
        source.dispatchEvent(pointer('pointerdown', 100, 100))
        window.dispatchEvent(pointer('pointermove', 100 + distance, 100))
        window.dispatchEvent(pointer('pointerup', 100 + distance, 100))
    }

    const keyOn = (key: string, init: KeyboardEventInit = {}) => {
        const event = new KeyboardEvent('keydown', {
            key,
            bubbles: true,
            cancelable: true,
            ...init
        })
        name().dispatchEvent(event)
        return event
    }

    it('moves a card by the distance snapped to 8, then sends every card', async () => {
        const { server } = await setup()
        drag(header(), 13)
        await flushPromises()

        expect(styleOf('left')).toBe('56px')
        expect(server.changes()).toMatchObject([
            {
                method: 'PUT',
                url: '/api/diagram',
                body: { cards: { items: { x: 56, y: 40 }, tags: expect.any(Object) } }
            }
        ])
    })

    it('moves nothing under 5 px', async () => {
        const { server } = await setup()
        drag(header(), 4)
        await flushPromises()

        expect(styleOf('left')).toBe('40px')
        expect(server.changes()).toEqual([])
    })

    it.each(['Modifier items', 'Créer une clé étrangère depuis items'])(
        'does not start a move from the button « %s »',
        async (label) => {
            const { server } = await setup()
            drag(byLabel(label), 13)
            await flushPromises()

            expect(styleOf('left')).toBe('40px')
            expect(server.changes()).toEqual([])
        }
    )

    it('never moves a card to a negative place', async () => {
        const { server } = await setup()
        drag(header(), -200)
        await flushPromises()

        expect(styleOf('left')).toBe('0px')
        expect(server.changes()).toMatchObject([{ body: { cards: { items: { x: 0 } } } }])
    })

    it.each([
        ['1', '56px'],
        ['0.5', '64px']
    ])('moves by the distance over the zoom %s', async (zoom, left) => {
        localStorage.setItem('amer.diagram.zoom', zoom)
        await setup()
        drag(header(), 12)
        await flushPromises()

        expect(styleOf('left')).toBe(left)
    })

    it.each([
        [
            'Escape',
            () =>
                document.dispatchEvent(
                    new KeyboardEvent('keydown', { key: 'Escape', bubbles: true })
                )
        ],
        ['pointercancel', () => window.dispatchEvent(pointer('pointercancel', 113, 100))]
    ])('puts the card back when %s interrupts the move, with no PUT', async (_, interrupt) => {
        const { server } = await setup()
        header().dispatchEvent(pointer('pointerdown', 100, 100))
        window.dispatchEvent(pointer('pointermove', 113, 100))
        await flushPromises()
        expect(styleOf('left')).toBe('56px')

        interrupt()
        await flushPromises()

        expect(styleOf('left')).toBe('40px')
        expect(server.changes()).toEqual([])
    })

    it('does not open the table when a move ends on its name', async () => {
        const { server, router } = await setup()
        drag(name(), 13)
        name().dispatchEvent(new MouseEvent('click', { bubbles: true, cancelable: true }))
        await flushPromises()

        expect(router.currentRoute.value.fullPath).toBe('/diagram')
        expect(server.changes()).toHaveLength(1)
    })

    it.each([
        ['ArrowRight', '56px', '40px'],
        ['ArrowLeft', '24px', '40px'],
        ['ArrowDown', '40px', '56px'],
        ['ArrowUp', '40px', '24px']
    ])(
        'moves a card by 16 with %s from its name, and prevents the scroll',
        async (key, left, top) => {
            await setup()
            const event = keyOn(key)
            await flushPromises()

            expect(event.defaultPrevented).toBe(true)
            expect(styleOf('left')).toBe(left)
            expect(styleOf('top')).toBe(top)
        }
    )

    it('sends one PUT 500 ms after the last arrow', async () => {
        const { server } = await setup()
        vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] })
        keyOn('ArrowRight')
        vi.advanceTimersByTime(300)
        keyOn('ArrowRight')
        await flushPromises()

        expect(styleOf('left')).toBe('72px')
        vi.advanceTimersByTime(499)
        expect(server.changes()).toEqual([])
        vi.advanceTimersByTime(1)
        await flushPromises()
        expect(server.changes()).toMatchObject([{ body: { cards: { items: { x: 72, y: 40 } } } }])
    })

    it('sends the arrangement at once when the page is left', async () => {
        const { server } = await setup()
        vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] })
        keyOn('ArrowRight')
        mounted?.unmount()
        mounted = undefined
        await flushPromises()

        expect(server.changes()).toMatchObject([{ body: { cards: { items: { x: 56, y: 40 } } } }])
    })

    it.each([{ ctrlKey: true }, { metaKey: true }, { altKey: true }, { shiftKey: true }])(
        'ignores an arrow held with %o',
        async (modifier) => {
            const { server } = await setup()
            const event = keyOn('ArrowRight', modifier)
            await flushPromises()

            expect(event.defaultPrevented).toBe(false)
            expect(styleOf('left')).toBe('40px')
            expect(server.changes()).toEqual([])
        }
    )

    it('never moves a card under 0 with the arrows', async () => {
        await setup()
        keyOn('ArrowLeft')
        keyOn('ArrowLeft')
        keyOn('ArrowLeft')
        keyOn('ArrowLeft')
        await flushPromises()

        expect(styleOf('left')).toBe('0px')
    })

    it('says the move is not kept, and leaves the card where it was put, when the PUT fails', async () => {
        await setup(KEPT, ({ method }) =>
            method === 'PUT' ? jsonResponse({ code: 'unavailable' }, 500) : undefined
        )
        drag(header(), 13)
        await flushPromises()

        expect(screenText()).toContain(NOT_KEPT)
        expect(styleOf('left')).toBe('56px')
    })

    it('does not move a card while the cards cannot be read', async () => {
        const { server } = await setup(KEPT, ({ method, url }) =>
            method === 'GET' && url === '/api/diagram'
                ? jsonResponse({ code: 'unavailable' }, 500)
                : undefined
        )
        const before = styleOf('left')
        drag(header(), 13)
        await flushPromises()

        expect(styleOf('left')).toBe(before)
        expect(server.changes()).toEqual([])
    })
})
