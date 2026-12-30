import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import GeometryCopy from '../GeometryCopy.vue'

const GEOJSON = '{"type":"Point","coordinates":[2.35,48.85]}'
const PRECISE = '{"type": "Point", "coordinates": [2.123456789012, 48.856698312]}'
const WKT = 'POINT (2.35 48.85)'
const TRIGGER = 'Copier la géométrie'
const GEOJSON_CHOICE = 'Copier en GeoJSON'
const WKT_CHOICE = 'Copier en WKT'

let mounted: VueWrapper | undefined
let container: HTMLElement
let writeText: ReturnType<typeof vi.fn>

beforeEach(() => {
    container = document.createElement('div')
    document.body.append(container)
    writeText = vi.fn().mockResolvedValue(undefined)
    vi.stubGlobal('navigator', { clipboard: { writeText } })
})

afterEach(() => {
    mounted?.unmount()
    mounted = undefined
    vi.unstubAllGlobals()
    container.remove()
})

const setupCopy = (text: string, srid = 4326) => {
    const wrapper = mount(GeometryCopy, { props: { text, srid }, attachTo: container })
    mounted = wrapper
    return wrapper
}

const triggerOf = (wrapper: VueWrapper) => wrapper.get('button')
const menuOf = (wrapper: VueWrapper) => wrapper.find('[role="group"]')

const open = async (wrapper: VueWrapper) => {
    await triggerOf(wrapper).trigger('click')
    await flushPromises()
}

const choose = async (wrapper: VueWrapper, label: string) => {
    const [choice] = menuOf(wrapper)
        .findAll('button')
        .filter((button) => button.text() === label)
    await choice?.trigger('click')
    await flushPromises()
}

describe('the button', () => {
    it.each([
        ['an empty text', ''],
        ['an unreadable text', 'POINT (1-2)'],
        ['a WKT of another SRID', 'SRID=2154;POINT (1 2)']
    ])('is disabled for %s', (_name, text) => {
        expect(triggerOf(setupCopy(text)).attributes('disabled')).toBeDefined()
    })

    it('is enabled for a geometry', () => {
        expect(triggerOf(setupCopy(GEOJSON)).attributes('disabled')).toBeUndefined()
    })

    it('is labelled and tells whether the menu is open', async () => {
        const wrapper = setupCopy(GEOJSON)

        expect(triggerOf(wrapper).attributes('aria-label')).toBe(TRIGGER)
        expect(triggerOf(wrapper).attributes('aria-expanded')).toBe('false')
        await open(wrapper)
        expect(triggerOf(wrapper).attributes('aria-expanded')).toBe('true')
    })
})

describe('the menu', () => {
    it('offers the GeoJSON and the WKT of the geometry', async () => {
        const wrapper = setupCopy(GEOJSON)

        expect(menuOf(wrapper).exists()).toBe(false)
        await open(wrapper)

        expect(
            menuOf(wrapper)
                .findAll('button')
                .map((button) => button.text())
        ).toEqual([GEOJSON_CHOICE, WKT_CHOICE])
    })
})

describe('the copy', () => {
    it('gives the GeoJSON of the field as written, numbers unrounded', async () => {
        const wrapper = setupCopy(PRECISE)
        await open(wrapper)
        await choose(wrapper, GEOJSON_CHOICE)

        expect(writeText).toHaveBeenCalledWith(PRECISE)
    })

    it('gives the GeoJSON of a WKT not converted yet', async () => {
        const wrapper = setupCopy(WKT)
        await open(wrapper)
        await choose(wrapper, GEOJSON_CHOICE)

        expect(writeText).toHaveBeenCalledWith(GEOJSON)
    })

    it('gives the WKT of a GeoJSON', async () => {
        const wrapper = setupCopy(GEOJSON)
        await open(wrapper)
        await choose(wrapper, WKT_CHOICE)

        expect(writeText).toHaveBeenCalledWith(WKT)
    })

    it('closes the menu and gives the focus back to the button after a choice', async () => {
        const wrapper = setupCopy(GEOJSON)
        await open(wrapper)
        await choose(wrapper, WKT_CHOICE)

        expect(menuOf(wrapper).exists()).toBe(false)
        expect(triggerOf(wrapper).attributes('aria-expanded')).toBe('false')
        expect(document.activeElement).toBe(triggerOf(wrapper).element)
    })
})

describe('dismissal', () => {
    it('closes on Escape, gives the focus back to the button, and does not reach the parent', async () => {
        const parent = vi.fn()
        container.addEventListener('keydown', parent)
        const wrapper = setupCopy(GEOJSON)
        await open(wrapper)
        await menuOf(wrapper).trigger('keydown', { key: 'Escape' })

        expect(menuOf(wrapper).exists()).toBe(false)
        expect(triggerOf(wrapper).attributes('aria-expanded')).toBe('false')
        expect(document.activeElement).toBe(triggerOf(wrapper).element)
        expect(parent).not.toHaveBeenCalled()
    })

    it('closes on a click outside', async () => {
        const wrapper = setupCopy(GEOJSON)
        await open(wrapper)
        document.body.dispatchEvent(new Event('pointerdown', { bubbles: true }))
        await flushPromises()

        expect(menuOf(wrapper).exists()).toBe(false)
    })
})
