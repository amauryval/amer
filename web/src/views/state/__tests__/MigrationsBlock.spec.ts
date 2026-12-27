import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import MigrationsBlock from '@/views/state/MigrationsBlock.vue'
import { leafTexts, makeStatus } from '@/test/fixtures'

const schema = makeStatus().schema

describe('MigrationsBlock', () => {
    it('shows the schema version and the migrations in the order of the server', () => {
        const wrapper = mount(MigrationsBlock, { props: { schema } })

        expect(leafTexts(wrapper)).toContain('Version du schéma\u00a0: 3')
        expect(
            wrapper.findAll('tbody tr').map((row) =>
                row
                    .findAll('td')
                    .slice(0, 2)
                    .map((cell) => cell.text())
            )
        ).toEqual([
            ['Projet', '0001'],
            ['auth', '0002']
        ])
        expect(wrapper.text()).toContain('Sessions')
    })

    it('gives the ISO date of each migration in its time element', () => {
        const wrapper = mount(MigrationsBlock, { props: { schema } })

        expect(wrapper.findAll('time').map((time) => time.attributes('datetime'))).toEqual([
            '2026-12-01T09:00:00Z',
            '2026-12-02T09:00:00Z'
        ])
    })

    it('says that no migration is applied, with no table, when the list is empty', () => {
        const wrapper = mount(MigrationsBlock, { props: { schema: { ...schema, migrations: [] } } })

        expect(leafTexts(wrapper)).toContain('Aucune migration appliquée')
        expect(wrapper.find('table').exists()).toBe(false)
    })
})
