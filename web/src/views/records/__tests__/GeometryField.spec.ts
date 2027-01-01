import { mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { nextTick } from 'vue'
import type { FieldDefinition, Shape } from '@/api/schema'
import GeometryField from '../GeometryField.vue'

const GEOJSON = '{"type":"Point","coordinates":[2.35,48.85]}'

const geometry = (shape: Shape = 'point'): FieldDefinition => ({
    name: 'place',
    type: 'geometry',
    shape,
    srid: 4326
})

const setupField = (field: FieldDefinition, modelValue = '', errors: string[] = []) =>
    mount(GeometryField, { props: { field, label: 'Lieu', errors, modelValue } })

type Field = ReturnType<typeof setupField>

const area = (wrapper: Field) => wrapper.find('textarea')

const describedIds = (wrapper: Field): string[] =>
    (area(wrapper).attributes('aria-describedby') ?? '').split(' ').filter(Boolean)

const errorsOf = (wrapper: Field): string => {
    const [errors] = describedIds(wrapper)
    return wrapper.find(`[id="${errors}"]`).text()
}

const setText = (wrapper: Field, text: string): HTMLTextAreaElement => {
    const element = area(wrapper).element as HTMLTextAreaElement
    element.value = text
    return element
}

const typeText = (wrapper: Field, text: string) => {
    setText(wrapper, text)
    return area(wrapper).trigger('input')
}

const leave = (wrapper: Field) => area(wrapper).trigger('change')

const paste = async (wrapper: Field, text: string) => {
    const event = new InputEvent('input', { bubbles: true })
    Object.defineProperty(event, 'inputType', { value: 'insertFromPaste' })
    setText(wrapper, text).dispatchEvent(event)
    await nextTick()
}

const lastModel = (wrapper: Field) => wrapper.emitted('update:modelValue')?.at(-1)

const isDisabled = (wrapper: Field): boolean =>
    wrapper.get('button[aria-label="Copier la géométrie"]').attributes('disabled') !== undefined

describe('GeometryField', () => {
    it('becomes GeoJSON in the model when a WKT is typed then left', async () => {
        const wrapper = setupField(geometry())

        await typeText(wrapper, 'POINT (2.35 48.85)')
        await leave(wrapper)

        expect(lastModel(wrapper)).toEqual([GEOJSON])
    })

    it('becomes GeoJSON in the model when a WKT is pasted', async () => {
        const wrapper = setupField(geometry())

        await paste(wrapper, 'SRID=4326;POINT (2.35 48.85)')

        expect(lastModel(wrapper)).toEqual([GEOJSON])
    })

    it.each([
        ['POINT (1-2)', 'Ce WKT ne se lit pas.'],
        ['POINT M (1 2 3)', 'Les mesures (M) d’un WKT ne sont pas prises.'],
        ['SRID=2154;POINT (1 2)', 'Ce WKT est en EPSG:2154, le champ en EPSG:4326.']
    ])('keeps %j as typed and tells why', async (text, message) => {
        const wrapper = setupField(geometry())

        await typeText(wrapper, text)
        await leave(wrapper)

        expect(lastModel(wrapper)).toEqual([text])
        expect(errorsOf(wrapper)).toBe(message)
    })

    it('shows the reason once when errors already holds it', async () => {
        const wrapper = setupField(geometry(), '', ['Ce WKT ne se lit pas.'])

        await typeText(wrapper, 'POINT (1-2)')
        await leave(wrapper)

        expect(errorsOf(wrapper)).toBe('Ce WKT ne se lit pas.')
    })

    it('drops the reason when typing again', async () => {
        const wrapper = setupField(geometry())

        await typeText(wrapper, 'POINT (1-2)')
        await leave(wrapper)
        await typeText(wrapper, 'POINT (1 2')

        expect(wrapper.text()).not.toContain('Ce WKT ne se lit pas.')
    })

    it('leaves GeoJSON as typed, without a reason', async () => {
        const wrapper = setupField(geometry())

        await typeText(wrapper, GEOJSON)
        await leave(wrapper)

        expect(lastModel(wrapper)).toEqual([GEOJSON])
        expect(wrapper.text()).not.toContain('Ce WKT')
    })
})

describe('copy of the WKT', () => {
    afterEach(() => {
        vi.unstubAllGlobals()
    })

    it.each([
        ['an empty text', ''],
        ['an unreadable text', 'POINT (1-2)']
    ])('is disabled for %s', (_name, text) => {
        expect(isDisabled(setupField(geometry(), text))).toBe(true)
    })

    it('copies the WKT of the geometry', async () => {
        const writeText = vi.fn().mockResolvedValue(undefined)
        vi.stubGlobal('navigator', { clipboard: { writeText } })
        const wrapper = setupField(geometry(), GEOJSON)

        expect(isDisabled(wrapper)).toBe(false)
        await wrapper.get('button[aria-label="Copier la géométrie"]').trigger('click')
        await wrapper
            .findAll('[role="group"] button')
            .find((button) => button.text() === 'Copier en WKT')
            ?.trigger('click')

        expect(writeText).toHaveBeenCalledWith('POINT (2.35 48.85)')
    })
})

describe('measures of the geometry', () => {
    it('has its button with the map closed', () => {
        const wrapper = setupField(geometry(), GEOJSON)

        expect(wrapper.find('button[aria-label="Informations sur la géométrie"]').exists()).toBe(
            true
        )
    })
})
