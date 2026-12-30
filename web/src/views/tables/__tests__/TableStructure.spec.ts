import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import type { TableDefinition } from '@/api/schema'
import TableStructure from '../TableStructure.vue'

const table: TableDefinition = {
    fields: [{ name: 'area', type: 'geometry', shape: 'polygon', srid: 3857 }],
    indexes: [],
    api: false,
    public: null
}

describe('the structure of a table', () => {
    it('lists the shape and the projection of a geometry', () => {
        const details = mount(TableStructure, { props: { table } }).find('dl').text()

        expect(details).toContain('Forme')
        expect(details).toContain('Polygone')
        expect(details).toContain('Projection')
        expect(details).toContain('(EPSG:3857)')
    })
})
