import { flushPromises, mount } from '@vue/test-utils'
import { defineComponent, h, ref } from 'vue'
import { describe, expect, it, vi } from 'vitest'
import type { FieldDefinition } from '@/api/schema'
import { DRAWING, type Drawing } from '../context'
import GeometryDrawing from '../GeometryDrawing.vue'
import { fakeDrawing } from './editing'

vi.mock('../EditMap.vue', async () => {
    const vue = await import('vue')
    return {
        __esModule: true,
        default: vue.defineComponent({
            props: ['field'],
            setup(props, { emit }) {
                return () =>
                    vue.h('div', [
                        vue.h('p', `carte ${props.field.name}`),
                        vue.h('button', {
                            'aria-label': 'Fermer la carte',
                            type: 'button',
                            onClick: () => emit('close')
                        })
                    ])
            }
        })
    }
})

const OPEN = 'Dessiner sur la carte'
const CLOSE = 'Fermer la carte'
const PLACE: FieldDefinition = { name: 'place', type: 'geometry', shape: 'point' }
const AREA: FieldDefinition = { name: 'area', type: 'geometry', shape: 'polygon' }

const mountField = (field: FieldDefinition, drawing: Drawing | null) =>
    mount(GeometryDrawing, {
        props: { field, modelValue: '' },
        global: drawing ? { provide: { [DRAWING]: drawing } } : {}
    })

const button = (wrapper: ReturnType<typeof mountField>, label: string) =>
    wrapper.find(`[aria-label="${label}"]`)

describe('the map of a geometry field in a form', () => {
    it('is not offered without the drawing of a form', () => {
        const wrapper = mountField(PLACE, null)

        expect(wrapper.text()).toBe('')
        expect(button(wrapper, OPEN).exists()).toBe(false)
    })

    it('is not offered in a projection that cannot be drawn', () => {
        const wrapper = mountField({ ...PLACE, srid: 27572 }, fakeDrawing())

        expect(wrapper.text()).toContain(
            'La carte ne dessine pas en EPSG:27572\u00a0: seul le GeoJSON est proposé.'
        )
        expect(button(wrapper, OPEN).exists()).toBe(false)
    })

    it('opens the map, and closes it', async () => {
        const open = ref('')
        const wrapper = mountField(PLACE, fakeDrawing(open))

        await button(wrapper, OPEN).trigger('click')
        await flushPromises()
        expect(open.value).toBe('place')
        expect(wrapper.text()).toContain('carte place')

        await button(wrapper, CLOSE).trigger('click')
        expect(open.value).toBe('')
        expect(wrapper.text()).not.toContain('carte place')
    })

    it('keeps one map open at a time for the fields sharing the drawing', async () => {
        const open = ref('')
        const Pair = defineComponent({
            render: () => [
                h(GeometryDrawing, { field: PLACE, modelValue: '' }),
                h(GeometryDrawing, { field: AREA, modelValue: '' })
            ]
        })
        const wrapper = mount(Pair, { global: { provide: { [DRAWING]: fakeDrawing(open) } } })

        await wrapper.find(`[aria-label="${OPEN}"]`).trigger('click')
        await flushPromises()
        expect(wrapper.text()).toContain('carte place')

        await wrapper.find(`[aria-label="${OPEN}"]`).trigger('click')
        await flushPromises()

        expect(open.value).toBe('area')
        expect(wrapper.text()).toContain('carte area')
        expect(wrapper.text()).not.toContain('carte place')
    })
})
