import { defineComponent } from 'vue'
import { mount, type VueWrapper } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { controlledFetch, jsonResponse, settle } from '@/test/fixtures'
import { item } from '@/test/records'
import { projectionOf } from '../../projecting'
import { useAround } from '../useAround'
import { fakeMap } from './editing'

const ASKED = { table: 'items', field: 'place', recordId: () => 'a' }
const POINT = (coordinates: number[]) => ({ type: 'Point', coordinates })
const CORNERS: [number, number][] = [
    [2, 48],
    [3, 48],
    [3, 49],
    [2, 49]
]

const urlOf = (mock: { mock: { calls: unknown[][] } }, index = 0) =>
    new URL(String(mock.mock.calls[index]?.[0]), 'http://localhost')

const bboxOf = (url: URL) =>
    (url.searchParams.get('filter[place][bbox]') ?? '').split(',').map(Number)

describe('useAround', () => {
    let pages: VueWrapper[] = []

    beforeEach(() => {
        vi.useFakeTimers()
    })

    afterEach(() => {
        pages.forEach((page) => page.unmount())
        pages = []
        vi.useRealTimers()
        vi.unstubAllGlobals()
    })

    const mounted = (projection = projectionOf(4326)) => {
        let around!: ReturnType<typeof useAround>
        pages.push(
            mount(
                defineComponent({
                    setup() {
                        around = useAround(ASKED, projection)
                        return () => null
                    }
                })
            )
        )
        return around
    }

    const readAfterLook = async (around: ReturnType<typeof useAround>, map = fakeMap().map) => {
        around.look(map)
        await vi.advanceTimersByTimeAsync(300)
    }

    it('reads once, 300 ms after the last look, the records of the rectangle in view', async () => {
        const { mock } = controlledFetch()
        const around = mounted()
        const map = fakeMap().map

        around.look(map)
        await vi.advanceTimersByTimeAsync(200)
        around.look(map)
        await vi.advanceTimersByTimeAsync(299)
        expect(mock).not.toHaveBeenCalled()

        await vi.advanceTimersByTimeAsync(1)

        expect(mock).toHaveBeenCalledTimes(1)
        const url = urlOf(mock)
        expect(url.pathname).toBe('/api/table/items')
        expect(url.searchParams.get('limit')).toBe('2000')
        expect(bboxOf(url)).toEqual([2, 48, 3, 49])
    })

    it('aborts the former request when the view is looked at again', async () => {
        const { mock, requests } = controlledFetch()
        const around = mounted()

        await readAfterLook(around)
        around.look(fakeMap().map)
        expect(requests[0]?.signal?.aborted).toBe(true)

        await readAfterLook(around)
        expect(mock).toHaveBeenCalledTimes(2)
        expect(requests[1]?.signal?.aborted).toBe(false)
    })

    it('leaves out the record itself and the records without geometry', async () => {
        const { answer } = controlledFetch()
        const around = mounted()
        await readAfterLook(around)

        answer(
            jsonResponse({
                items: [
                    item({ place: POINT([2.5, 48.5]) }),
                    item({ id: 'b', place: POINT([2.6, 48.6]) }),
                    item({ id: 'c' })
                ],
                next: null
            })
        )
        await settle()

        expect(around.records.value).toEqual([
            { id: 'b', version: 1, geometry: POINT([2.6, 48.6]) }
        ])
        expect(around.status.value).toBe('read')
    })

    it('says many, with no record, when there is a next page', async () => {
        const { answer } = controlledFetch()
        const around = mounted()
        await readAfterLook(around)

        answer(
            jsonResponse({
                items: [item({ id: 'b', place: POINT([2.6, 48.6]) })],
                next: 'more'
            })
        )
        await settle()

        expect(around.status.value).toBe('many')
        expect(around.records.value).toEqual([])
    })

    it('says failed, with no record, when the read is refused', async () => {
        const { answer } = controlledFetch()
        const around = mounted()
        await readAfterLook(around)

        answer(jsonResponse({ code: 'internal' }, 500))
        await settle()

        expect(around.status.value).toBe('failed')
        expect(around.records.value).toEqual([])
    })

    it('reads a rectangle in metres in srid 2154, which holds the four corners', async () => {
        const { mock } = controlledFetch()
        const projection = projectionOf(2154)
        const around = mounted(projection)

        await readAfterLook(around)

        const [xmin, ymin, xmax, ymax] = bboxOf(urlOf(mock))
        expect(xmin).toBeGreaterThan(1e5)
        expect(ymin).toBeGreaterThan(1e5)
        for (const [x, y] of CORNERS.map((corner) => projection?.fromMap(corner) ?? [NaN, NaN])) {
            expect(x).toBeGreaterThanOrEqual(xmin)
            expect(x).toBeLessThanOrEqual(xmax)
            expect(y).toBeGreaterThanOrEqual(ymin)
            expect(y).toBeLessThanOrEqual(ymax)
        }
    })

    it('covers nothing before the first answer', () => {
        const around = mounted()

        expect(around.covers([2.5, 48.5])).toBe(false)
    })

    it('covers the rectangle of the last answer, while another one is read', async () => {
        const { answer } = controlledFetch()
        const around = mounted()
        await readAfterLook(around)
        answer(jsonResponse({ items: [], next: null }))
        await settle()

        expect(around.covers([2.5, 48.5])).toBe(true)
        expect(around.covers([5, 5])).toBe(false)

        around.look(fakeMap().map)

        expect(around.status.value).toBe('reading')
        expect(around.covers([2.5, 48.5])).toBe(true)
    })

    it.each([
        ['many records', () => jsonResponse({ items: [], next: 'more' })],
        ['a failure', () => jsonResponse({ code: 'internal' }, 500)]
    ])('covers nothing after %s', async (_, outcome) => {
        const { answer } = controlledFetch()
        const around = mounted()
        await readAfterLook(around)
        answer(jsonResponse({ items: [], next: null }))
        await settle()
        await readAfterLook(around)

        answer(outcome())
        await settle()

        expect(around.covers([2.5, 48.5])).toBe(false)
    })
})
