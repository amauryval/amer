import { flushPromises, type VueWrapper } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { makeSchema, makeTable, openPage, press, serveSchema } from '@/test/server'

const KEY = 'amer.diagram.zoom'
const STEPS = ['25%', '33%', '50%', '67%', '80%', '90%', '100%', '110%', '125%', '150%']

describe('the zoom of the diagram', () => {
    let mounted: VueWrapper | undefined

    afterEach(() => {
        mounted?.unmount()
        mounted = undefined
        localStorage.clear()
        vi.unstubAllGlobals()
    })

    const setup = async (stored?: string) => {
        if (stored !== undefined) localStorage.setItem(KEY, stored)
        serveSchema(makeSchema({ items: makeTable(), tags: makeTable() }))
        mounted = (await openPage('/diagram')).wrapper
    }

    const resetButton = () =>
        document.querySelector<HTMLElement>('button[aria-label*="revenir à 100"]')

    const percent = () => (resetButton()?.textContent ?? '').replace(/\s/g, '')

    const wheel = (init: WheelEventInit) => {
        const event = new WheelEvent('wheel', { bubbles: true, cancelable: true, ...init })
        document.querySelector('[data-table="items"]')?.dispatchEvent(event)
        return event
    }

    it('goes up through the steps with « Agrandir », and stops at the largest', async () => {
        await setup('0.25')
        expect(percent()).toBe('25%')

        for (const expected of STEPS.slice(1)) {
            await press('Agrandir')
            expect(percent()).toBe(expected)
        }
        await press('Agrandir')
        expect(percent()).toBe('150%')
    })

    it('goes down through the steps with « Réduire », and stops at the smallest', async () => {
        await setup('1.5')
        expect(percent()).toBe('150%')

        for (const expected of STEPS.slice(0, -1).reverse()) {
            await press('Réduire')
            expect(percent()).toBe(expected)
        }
        await press('Réduire')
        expect(percent()).toBe('25%')
    })

    it('goes back to 100 % with the percent button', async () => {
        await setup('0.5')
        expect(percent()).toBe('50%')

        resetButton()?.click()
        await flushPromises()

        expect(percent()).toBe('100%')
    })

    it.each([
        ['up', -100, (value: number) => value > 100],
        ['down', 100, (value: number) => value < 100]
    ])(
        'zooms with Ctrl and the wheel %s, and prevents the page from scrolling',
        async (_, deltaY, moved) => {
            await setup()
            const event = wheel({ deltaY, ctrlKey: true })
            await flushPromises()

            expect(event.defaultPrevented).toBe(true)
            expect(moved(parseInt(percent()))).toBe(true)
        }
    )

    it('ignores the plain wheel', async () => {
        await setup()
        const event = wheel({ deltaY: -100 })
        await flushPromises()

        expect(event.defaultPrevented).toBe(false)
        expect(percent()).toBe('100%')
    })

    it('keeps the zoom from one visit to the next', async () => {
        await setup()
        await press('Agrandir')
        expect(localStorage.getItem(KEY)).toBe('1.1')

        mounted?.unmount()
        await setup()

        expect(percent()).toBe('110%')
    })

    it.each(['abc', '0', '-2', ''])(
        'starts at 100 %% when the stored zoom is "%s"',
        async (stored) => {
            await setup(stored)

            expect(percent()).toBe('100%')
        }
    )
})
