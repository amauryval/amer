import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { afterEach, describe, expect, it } from 'vitest'
import { createMemoryHistory } from 'vue-router'
import TableHead from '@/components/TableHead.vue'
import { createAppRouter } from '@/router'
import { makeSchema, makeTable } from '@/test/server'

const schema = makeSchema({
    items: makeTable({
        records: 1284,
        api: true,
        public: { fields: [], where: {} },
        component: 'mail'
    })
})

describe('TableHead', () => {
    let mounted: VueWrapper | undefined

    afterEach(() => {
        mounted?.unmount()
        mounted = undefined
    })

    const setup = async (path: string, given = schema) => {
        const router = createAppRouter(createMemoryHistory())
        await router.push(path)
        mounted = mount(TableHead, {
            props: { name: 'items', schema: given },
            global: { plugins: [router] },
            attachTo: document.body
        })
        await flushPromises()
        return mounted
    }

    const tabs = (wrapper: VueWrapper) => wrapper.findAll('nav a')

    it('shows the name, the records, the mark and the component of the table', async () => {
        const wrapper = await setup('/tables/items')

        expect(wrapper.get('h2').text()).toBe('items')
        expect(wrapper.text()).toMatch(/1.284 enregistrements/)
        expect(wrapper.text()).toContain('Publique')
        expect(wrapper.text()).toContain('Composant mail')
    })

    it('shows no count of a table the schema lacks', async () => {
        const wrapper = await setup('/tables/items', makeSchema({}))

        expect(wrapper.text()).not.toMatch(/enregistrement/)
        expect(tabs(wrapper)).toHaveLength(3)
    })

    it('has the tabs of the data, the structure and the diffusion', async () => {
        const wrapper = await setup('/tables/items')

        expect(tabs(wrapper).map((tab) => tab.text())).toEqual([
            'Données',
            'Structure',
            'Diffusion'
        ])
        expect(tabs(wrapper).map((tab) => tab.attributes('href'))).toEqual([
            '/records/items',
            '/tables/items',
            '/channels/tables/items'
        ])
    })

    it.each([
        ['/records/items', 'Données'],
        ['/records/items/a1', 'Données'],
        ['/new-record/items', 'Données'],
        ['/tables/items', 'Structure'],
        ['/channels/tables/items', 'Diffusion']
    ])('marks the tab of %s as the page open: %s', async (path, label) => {
        const wrapper = await setup(path)

        expect(
            tabs(wrapper)
                .filter((tab) => tab.attributes('aria-current') === 'page')
                .map((tab) => tab.text())
        ).toEqual([label])
    })

    it('links to its card in the diagram', async () => {
        const wrapper = await setup('/tables/items')

        expect(wrapper.get('[aria-label="Voir dans le schéma"]').attributes('href')).toBe(
            '/diagram?table=items'
        )
    })
})
