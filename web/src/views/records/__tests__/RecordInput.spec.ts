import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import type { FieldDefinition, Schema, Shape } from '@/api/schema'
import RecordInput from '../RecordInput.vue'

const schema: Schema = { version: 1, tables: {}, functions: {} }

const geometry = (shape: Shape): FieldDefinition => ({ name: 'place', type: 'geometry', shape })

const setupInput = (field: FieldDefinition, modelValue = '', errors: string[] = []) =>
    mount(RecordInput, { props: { schema, field, included: {}, errors, modelValue } })

const describedIds = (wrapper: ReturnType<typeof setupInput>): string[] =>
    (wrapper.find('textarea').attributes('aria-describedby') ?? '').split(' ').filter(Boolean)

const openMeasures = (wrapper: ReturnType<typeof setupInput>) =>
    wrapper.find('[aria-label="Informations sur la géométrie"]').trigger('click')

describe('RecordInput of a geometry', () => {
    it('shows the geometry as JSON in a textarea', () => {
        const json = '{"type":"Point","coordinates":[2.35,48.85]}'
        const wrapper = setupInput(geometry('point'), json)

        expect((wrapper.find('textarea').element as HTMLTextAreaElement).value).toBe(json)
    })

    it.each<[Shape, string]>([
        ['point', '{"type":"Point","coordinates":[x,y]}'],
        ['linestring', '{"type":"LineString","coordinates":[[x1,y1],[x2,y2]]}'],
        ['polygon', '{"type":"Polygon","coordinates":[[[x1,y1],[x2,y2],[x3,y3],[x1,y1]]]}'],
        [
            'geometrycollection',
            '{"type":"GeometryCollection","geometries":[{"type":"Point","coordinates":[x,y]}]}'
        ]
    ])('gives the GeoJSON expected for a %s', async (shape, example) => {
        const wrapper = setupInput(geometry(shape))
        await openMeasures(wrapper)

        expect(wrapper.find('[data-geometry-measures]').text()).toContain(example)
    })

    it('keeps its hint in the panel of the geometry, not under the textarea', async () => {
        const wrapper = setupInput(geometry('point'))
        await openMeasures(wrapper)

        expect(wrapper.find('[data-geometry-measures]').text()).toContain('GeoJSON attendu')
        expect(describedIds(wrapper)).toEqual([])
    })

    it('ties its errors to the textarea too', () => {
        const wrapper = setupInput(geometry('point'), '', ['Forme invalide.'])
        const [errors] = describedIds(wrapper)

        expect(wrapper.find(`[id="${errors}"]`).text()).toContain('Forme invalide.')
    })
})
