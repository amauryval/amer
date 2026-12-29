import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { afterEach, describe, expect, it } from 'vitest'
import ColumnPicker from '../ColumnPicker.vue'

const columns = [
    { id: 'height', label: 'Hauteur' },
    { id: 'width', label: 'Largeur' },
    { id: 'kind', label: 'Catégorie' }
]

let mounted: VueWrapper | null = null

const open = async (shown = ['width']) => {
    const wrapper = mount(ColumnPicker, { props: { columns, shown }, attachTo: document.body })
    mounted = wrapper
    await wrapper.find('button[aria-label="Choisir les colonnes"]').trigger('click')
    return wrapper
}

const labels = () =>
    [...document.body.querySelectorAll('label span')].map((span) => span.textContent?.trim())

const search = async (text: string) => {
    const input = document.body.querySelector<HTMLInputElement>('input[type="search"]')
    if (!input) throw new Error('no search field')
    input.value = text
    input.dispatchEvent(new Event('input'))
    await flushPromises()
}

describe('ColumnPicker', () => {
    afterEach(() => {
        mounted?.unmount()
        mounted = null
        document.body.innerHTML = ''
    })

    it('lists the columns, ticking the shown ones, and counts them', async () => {
        await open(['height', 'width'])

        expect(labels()).toEqual(['Hauteur', 'Largeur', 'Catégorie'])
        const ticked = [...document.body.querySelectorAll<HTMLInputElement>('label input')].map(
            (input) => input.checked
        )
        expect(ticked).toEqual([true, true, false])
        expect(document.body.textContent).toContain('2 affichées sur 3')
    })

    it('finds a column whatever the case and the accents of the search', async () => {
        await open()
        await search('categorie')
        expect(labels()).toEqual(['Catégorie'])

        await search('LARG')
        expect(labels()).toEqual(['Largeur'])
    })

    it('says so when no column bears the name searched', async () => {
        await open()
        await search('zzz')

        expect(labels()).toEqual([])
        expect(document.body.textContent).toContain('Aucune colonne ne porte ce nom.')
    })

    it('emits toggle with the id of the column clicked, and reset', async () => {
        const wrapper = await open()
        document.body
            .querySelectorAll<HTMLInputElement>('label input')[0]
            ?.dispatchEvent(new Event('change'))
        document.body
            .querySelector<HTMLButtonElement>(
                'button[aria-label="Remettre les colonnes d’origine"]'
            )
            ?.click()

        expect(wrapper.emitted('toggle')).toEqual([['height']])
        expect(wrapper.emitted('reset')).toHaveLength(1)
    })
})
