import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { FieldDefinition } from '@/api/schema'
import { controlledFetch, jsonResponse } from '@/test/fixtures'
import GeometryMeasures from '../GeometryMeasures.vue'

const LABEL = 'Informations sur la géométrie'
const HINT = 'Écrivez un GeoJSON ou un WKT.'
const URL = '/api/geometry/measure'
const POINT = '{"type":"Point","coordinates":[2.35,48.85]}'
const OTHER = '{"type":"Point","coordinates":[3,47]}'
const PLACE: FieldDefinition = { name: 'place', type: 'geometry', shape: 'point', srid: 4326 }
const UNSET: FieldDefinition = { name: 'place', type: 'geometry', shape: 'point' }
const MEASURES = { length: null, area: null, perimeter: null, position: [2.35, 48.85] }
const NOTHING = { length: null, area: null, perimeter: null, position: null }

const bodyOf = (srid: number, text: string) => JSON.stringify({ srid, geometry: JSON.parse(text) })

let mounted: VueWrapper | undefined
let container: HTMLElement

beforeEach(() => {
    container = document.createElement('div')
    document.body.append(container)
})

afterEach(() => {
    mounted?.unmount()
    mounted = undefined
    vi.unstubAllGlobals()
    container.remove()
})

const setupMeasures = (text = POINT, field: FieldDefinition = PLACE, hint?: string) => {
    const wrapper = mount(GeometryMeasures, { props: { text, field, hint }, attachTo: container })
    mounted = wrapper
    return wrapper
}

const button = (wrapper: VueWrapper) => wrapper.find('button')
const panelOf = (wrapper: VueWrapper) => wrapper.find('[data-geometry-measures]')

const toggle = async (wrapper: VueWrapper) => {
    await button(wrapper).trigger('click')
    await flushPromises()
}

const linesOf = (wrapper: VueWrapper) =>
    [...wrapper.element.querySelectorAll('dt')].map((term) => [
        term.textContent,
        term.nextElementSibling?.textContent
    ])

describe('the button', () => {
    it.each([
        ['an empty text', ''],
        ['an unreadable text', 'POINT (1-2)']
    ])('is disabled for %s', (_name, text) => {
        expect(button(setupMeasures(text)).attributes('disabled')).toBeDefined()
    })

    it('is enabled for a geometry', () => {
        expect(button(setupMeasures()).attributes('disabled')).toBeUndefined()
    })

    it('is labelled and tells whether the panel is open', async () => {
        controlledFetch()
        const wrapper = setupMeasures()

        expect(button(wrapper).attributes('aria-label')).toBe(LABEL)
        expect(button(wrapper).attributes('aria-expanded')).toBe('false')
        await toggle(wrapper)
        expect(button(wrapper).attributes('aria-expanded')).toBe('true')
    })
})

describe('the request', () => {
    it('asks nothing of the server while the panel is closed', async () => {
        const { mock } = controlledFetch()
        setupMeasures()
        await flushPromises()

        expect(mock).not.toHaveBeenCalled()
    })

    it.each<[string, FieldDefinition, number]>([
        ['the srid of the field', { ...PLACE, srid: 2154 }, 2154],
        ['4326 when the field has none', UNSET, 4326]
    ])('asks with %s', async (_name, field, srid) => {
        const { mock } = controlledFetch()
        const wrapper = setupMeasures(POINT, field)
        await toggle(wrapper)

        expect(mock).toHaveBeenCalledWith(
            URL,
            expect.objectContaining({ method: 'POST', body: bodyOf(srid, POINT) })
        )
    })

    it('shows loading, then the figures and the counts', async () => {
        const { answer } = controlledFetch()
        const wrapper = setupMeasures()
        await toggle(wrapper)

        expect(wrapper.find('[role="status"]').text()).toBe('Chargement…')
        answer(jsonResponse(MEASURES))
        await flushPromises()

        expect(linesOf(wrapper)).toEqual([
            ['Longitude', '2,350000'],
            ['Latitude', '48,850000'],
            ['Sommets', '1']
        ])
    })
})

describe('closing', () => {
    it('aborts the request, and does not show its late answer', async () => {
        const { mock, requests, answer } = controlledFetch()
        const wrapper = setupMeasures()
        await toggle(wrapper)
        await toggle(wrapper)

        expect(requests[0]?.signal?.aborted).toBe(true)
        answer(jsonResponse(MEASURES))
        await flushPromises()

        expect(panelOf(wrapper).exists()).toBe(false)
        expect(mock).toHaveBeenCalledTimes(1)
    })

    it('asks for the new geometry when opened again after the text changed', async () => {
        const { mock, answer } = controlledFetch()
        const wrapper = setupMeasures()
        await toggle(wrapper)
        answer(jsonResponse(MEASURES))
        await flushPromises()
        await toggle(wrapper)
        await wrapper.setProps({ text: OTHER })
        await toggle(wrapper)

        expect(mock).toHaveBeenCalledTimes(2)
        expect(mock).toHaveBeenLastCalledWith(
            URL,
            expect.objectContaining({ method: 'POST', body: bodyOf(4326, OTHER) })
        )
    })
})

describe('the hint', () => {
    it.each([
        ['an empty text', ''],
        ['an unreadable text', 'POINT (1-2)']
    ])('opens on the hint alone, without asking, for %s', async (_name, text) => {
        const { mock } = controlledFetch()
        const wrapper = setupMeasures(text, PLACE, HINT)
        await toggle(wrapper)

        expect(button(wrapper).attributes('disabled')).toBeUndefined()
        expect(mock).not.toHaveBeenCalled()
        expect(panelOf(wrapper).text()).toBe(HINT)
    })

    it('shows the hint after the figures', async () => {
        const { answer } = controlledFetch()
        const wrapper = setupMeasures(POINT, PLACE, HINT)
        await toggle(wrapper)
        answer(jsonResponse(MEASURES))
        await flushPromises()

        expect(panelOf(wrapper).element.lastElementChild?.textContent).toBe(HINT)
    })
})

describe('failures', () => {
    it('says the server does not know the srid, and keeps the counts', async () => {
        const { answer } = controlledFetch()
        const wrapper = setupMeasures(POINT, { ...PLACE, srid: 2154 })
        await toggle(wrapper)
        answer(jsonResponse({ code: 'unknown_srid', params: { srid: 2154 } }, 422))
        await flushPromises()

        expect(wrapper.find('[role="alert"]').text()).toBe(
            'Le code EPSG 2154 n’est pas connu du serveur.'
        )
        expect(linesOf(wrapper)).toEqual([['Sommets', '1']])
    })

    it('says the service is unavailable, and keeps the counts', async () => {
        const { answer } = controlledFetch()
        const wrapper = setupMeasures()
        await toggle(wrapper)
        answer(jsonResponse({ code: 'unavailable' }, 503))
        await flushPromises()

        expect(wrapper.find('[role="alert"]').text()).toBe(
            'Le service ne répond pas pour le moment.'
        )
        expect(linesOf(wrapper)).toEqual([['Sommets', '1']])
    })

    it('says the geometry cannot be measured when every figure is null', async () => {
        const { answer } = controlledFetch()
        const wrapper = setupMeasures()
        await toggle(wrapper)
        answer(jsonResponse(NOTHING))
        await flushPromises()

        expect(wrapper.find('[role="status"]').text()).toBe(
            'Cette géométrie ne peut pas être mesurée.'
        )
        expect(linesOf(wrapper)).toEqual([['Sommets', '1']])
    })
})

describe('dismissal', () => {
    it('closes on Escape, gives the focus back to the button, and does not reach the parent', async () => {
        const { answer } = controlledFetch()
        const parent = vi.fn()
        container.addEventListener('keydown', parent)
        const wrapper = setupMeasures()
        await toggle(wrapper)
        answer(jsonResponse(MEASURES))
        await flushPromises()
        await button(wrapper).trigger('keydown', { key: 'Escape' })

        expect(panelOf(wrapper).exists()).toBe(false)
        expect(button(wrapper).attributes('aria-expanded')).toBe('false')
        expect(document.activeElement).toBe(button(wrapper).element)
        expect(parent).not.toHaveBeenCalled()
    })

    it('closes on a click outside', async () => {
        const { answer } = controlledFetch()
        const wrapper = setupMeasures()
        await toggle(wrapper)
        answer(jsonResponse(MEASURES))
        await flushPromises()
        document.body.dispatchEvent(new Event('pointerdown', { bubbles: true }))
        await flushPromises()

        expect(panelOf(wrapper).exists()).toBe(false)
    })
})
