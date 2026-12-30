import { mount, type VueWrapper } from '@vue/test-utils'
import { afterEach, describe, expect, it } from 'vitest'
import type { TableDescription } from '@/api/schema'
import TableList from '@/components/TableList.vue'
import { makeSchema, makeTable } from '@/test/server'

const plain = makeTable()

const geometric = makeTable({
    records: 1234,
    api: true,
    public: { fields: [], where: {} },
    fields: [
        { name: 'title', type: 'text' },
        { name: 'shape', type: 'geometry', shape: 'point', srid: 4326 },
        { name: 'area', type: 'geometry', shape: 'polygon', srid: 4326 }
    ]
})

const WITHOUT_GEOMETRY = 'Table sans géométrie'
const ON_MAP = 'Table avec géométrie\u00a0: shape, area'

describe('TableList', () => {
    let mounted: VueWrapper | undefined

    afterEach(() => {
        mounted?.unmount()
        mounted = undefined
    })

    const setup = (tables: Record<string, TableDescription>) => {
        mounted = mount(TableList, {
            props: {
                schema: makeSchema(tables),
                query: '',
                selected: '',
                emptyMessage: 'Aucune table.'
            }
        })
        return mounted
    }

    it('says that a table without a geometry has none', () => {
        const wrapper = setup({ items: plain })

        expect(wrapper.get(`[title="${WITHOUT_GEOMETRY}"]`).text()).toBe(WITHOUT_GEOMETRY)
    })

    it('names the geometry fields of a table, in its title and its hidden text', () => {
        const wrapper = setup({ places: geometric })

        expect(wrapper.get(`[title="${ON_MAP}"]`).text()).toBe(ON_MAP)
    })

    it('shows a different icon for a table with a geometry', () => {
        const wrapper = setup({ items: plain, places: geometric })
        const [withoutGeometry, withGeometry] = wrapper
            .findAll('button')
            .map((row) => row.get('[title] svg').html())

        expect(withGeometry).not.toBe(withoutGeometry)
    })

    it('colours the icon of a table on the map teal', () => {
        const wrapper = setup({ places: geometric })

        expect(wrapper.get(`[title="${ON_MAP}"]`).classes()).toContain('text-hue-teal')
    })

    it('colours the icon of a plain table sky', () => {
        const wrapper = setup({ items: plain })

        expect(wrapper.get(`[title="${WITHOUT_GEOMETRY}"]`).classes()).toContain('text-hue-sky')
    })

    it('tells the records and the access of the table', () => {
        const wrapper = setup({ places: geometric })

        expect(wrapper.text()).toMatch(/Publique\s*1.234 enregistrements/)
    })

    it('emits select with the name of the table clicked', async () => {
        const wrapper = setup({ places: geometric })

        await wrapper.get('button').trigger('click')

        expect(wrapper.emitted('select')).toEqual([['places']])
    })
})
