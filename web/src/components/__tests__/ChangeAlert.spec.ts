import { mount, type VueWrapper } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import { createMemoryHistory } from 'vue-router'
import ChangeAlert from '@/components/ChangeAlert.vue'
import type { Failure } from '@/api/http'
import { createAppRouter } from '@/router'

const mountAlert = async (failure: Failure | null) => {
    const router = createAppRouter(createMemoryHistory())
    await router.push('/')
    return mount(ChangeAlert, {
        props: { failure, problems: [] },
        global: { plugins: [router] }
    })
}

const served = (params: Record<string, unknown>): Failure => ({ code: 'served', params })

const linkTexts = (wrapper: VueWrapper) => wrapper.findAll('a').map((link) => link.text())

describe('ChangeAlert', () => {
    it('shows the text of a table served by versions, then a link to each version', async () => {
        const wrapper = await mountAlert(served({ table: 'items', versions: ['v1', 'v2'] }))

        expect(wrapper.text()).toContain(
            'La table « items » est servie par des versions de l’API\u00a0: elle ne peut pas être supprimée.'
        )
        expect(linkTexts(wrapper)).toEqual(['Voir v1', 'Voir v2'])
        expect(wrapper.findAll('a').map((link) => link.attributes('href'))).toEqual([
            '/apis/main/v1',
            '/apis/main/v2'
        ])
    })

    it('links a version of another API to its page', async () => {
        const wrapper = await mountAlert(served({ table: 'items', versions: ['shop/v2'] }))

        expect(linkTexts(wrapper)).toEqual(['Voir shop/v2'])
        expect(wrapper.get('a').attributes('href')).toBe('/apis/shop/v2')
    })

    it('names the field when the refusal names one', async () => {
        const wrapper = await mountAlert(
            served({ table: 'items', field: 'title', versions: ['v1'] })
        )

        expect(wrapper.text()).toContain(
            'Le champ « title » de la table « items » est servi par des versions de l’API\u00a0: il ne peut être ni supprimé, ni changer de type ou de table référencée.'
        )
        expect(linkTexts(wrapper)).toEqual(['Voir v1'])
    })

    it('shows no link for another failure, whatever its versions', async () => {
        const wrapper = await mountAlert({
            code: 'in_use',
            params: { table: 'items', versions: ['v1'] }
        })

        expect(wrapper.text()).toContain(
            'La table « items » est nommée par une fonction du programme, référencée par un composant ou remplie par une copie en cours\u00a0: ce changement est refusé.'
        )
        expect(wrapper.findAll('a')).toHaveLength(0)
    })

    it.each([
        { name: 'absent', extra: {} },
        { name: 'not a list', extra: { versions: 'v1' } }
    ])('shows the refusal without link when versions is $name', async ({ extra }) => {
        const wrapper = await mountAlert(served({ table: 'items', ...extra }))

        expect(wrapper.text()).toContain('La table « items » est servie par des versions')
        expect(wrapper.findAll('a')).toHaveLength(0)
    })
})
