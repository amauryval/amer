import { mount } from '@vue/test-utils'
import { reactive } from 'vue'
import { describe, expect, it } from 'vitest'
import { newField, type FieldDraft } from '../draft'
import GeometrySettings from '../GeometrySettings.vue'

const PROJECTIONS = [
    '4326',
    '3857',
    '2154',
    '3942',
    '3943',
    '3944',
    '3945',
    '3946',
    '3947',
    '3948',
    '3949',
    '3950',
    '2972',
    '2975',
    '4471',
    '5490',
    ''
]

const SAVED = { name: 'g', type: 'geometry', shape: 'point', srid: 4326 } as const
const NOT_CONVERTED = 'Les coordonnées ne sont pas converties\u00a0: seule leur déclaration change.'
const MIXED = 'Mêle points, lignes et polygones.'
const SEVERAL = 'Un enregistrement peut en contenir plusieurs.'

const setup = (overrides: Partial<FieldDraft> = {}) => {
    const field = reactive({ ...newField(), ...overrides })
    const wrapper = mount(GeometrySettings, {
        props: { modelValue: field, texts: () => [] }
    })
    return { field, wrapper }
}

describe('GeometrySettings', () => {
    it('offers the four shapes, each with the GeoJSON types it takes', () => {
        const [shape] = setup().wrapper.findAll('select')
        expect(
            shape
                .findAll('option')
                .map((option) => [(option.element as HTMLOptionElement).value, option.text()])
        ).toEqual([
            ['point', 'Point (Point, MultiPoint)'],
            ['linestring', 'Ligne (LineString, MultiLineString)'],
            ['polygon', 'Polygone (Polygon, MultiPolygon)'],
            ['geometrycollection', 'Collection (GeometryCollection)']
        ])
    })

    it.each(['point', 'linestring', 'polygon'] as const)(
        'says nothing of a collection for a %s',
        (shape) => {
            expect(setup({ shape }).wrapper.text()).not.toContain(MIXED)
        }
    )

    it('says that a collection mixes the shapes once it is chosen', async () => {
        const { wrapper } = setup()
        const [shape] = wrapper.findAll('select')
        expect(wrapper.text()).not.toContain(MIXED)
        await shape.setValue('geometrycollection')
        expect(wrapper.text()).toContain(MIXED)
    })

    it('never says that a record may hold several geometries', async () => {
        const { wrapper } = setup()
        const [shape] = wrapper.findAll('select')
        expect(wrapper.text()).not.toContain(SEVERAL)
        await shape.setValue('geometrycollection')
        expect(wrapper.text()).not.toContain(SEVERAL)
    })

    it('proposes the projections by their codes, then another code', () => {
        const [, projection] = setup().wrapper.findAll('select')
        const options = projection.findAll('option')
        expect(options.map((option) => (option.element as HTMLOptionElement).value)).toEqual(
            PROJECTIONS
        )
        const labels = options.map((option) => option.text())
        expect(labels).toContain('WGS 84 (EPSG:4326)')
        expect(labels).toContain('CC42 (EPSG:3942)')
        expect(labels.at(-1)).toBe('Autre code')
        expect(labels.slice(0, -1).every((label) => label.includes('EPSG:'))).toBe(true)
    })

    it.each(['4326', '32631'])('always shows the code, here %s', (srid) => {
        const { wrapper } = setup({ srid })
        expect(wrapper.find('input').element.value).toBe(srid)
        expect(wrapper.text()).toContain('Code EPSG')
    })

    it('selects Autre code for a typed code, with its projection as hint', async () => {
        const { field, wrapper } = setup()
        await wrapper.find('input').setValue('32631')
        expect(field.srid).toBe('32631')
        const [, projection] = wrapper.findAll('select')
        expect((projection.element as HTMLSelectElement).value).toBe('')
        expect(wrapper.text()).toContain('WGS 84, UTM 31 nord (EPSG:32631)')
    })

    it('empties the code when Autre code is chosen', async () => {
        const { field, wrapper } = setup()
        const [, projection] = wrapper.findAll('select')
        await projection.setValue('')
        expect(field.srid).toBe('')
    })

    it('says the coordinates are not converted when a saved code changes', async () => {
        const { wrapper } = setup({ original: SAVED })
        const [, projection] = wrapper.findAll('select')
        await projection.setValue('3857')
        expect(wrapper.text()).toContain(NOT_CONVERTED)
    })

    it('says nothing of the conversion when a saved code is kept', () => {
        expect(setup({ original: SAVED }).wrapper.text()).not.toContain(NOT_CONVERTED)
    })
})
