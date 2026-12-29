import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { afterEach, describe, expect, it } from 'vitest'
import { h, type VNode } from 'vue'
import BaseModal from '@/components/BaseModal.vue'

let mounted: VueWrapper | undefined

afterEach(() => {
    mounted?.unmount()
    mounted = undefined
    document.body.replaceChildren()
})

const modal = (isOpen: boolean, slots: Record<string, () => VNode[]>) => {
    mounted = mount(BaseModal, {
        props: { isOpen, title: 'Une fenêtre' },
        slots,
        attachTo: document.body
    })
    return mounted
}

describe('the focus of a dialog', () => {
    it('goes to the element marked data-dialog-first, before a field of the body', async () => {
        modal(true, {
            default: () => [
                h('input', { 'aria-label': 'Chercher' }),
                h('button', { 'data-dialog-first': '' }, 'Envoyer')
            ]
        })
        await flushPromises()

        expect(document.activeElement).toBe(document.querySelector('[data-dialog-first]'))
    })

    it('goes to the first field of the body where no element is marked', async () => {
        modal(true, {
            default: () => [h('button', {}, 'Aide'), h('input', { 'aria-label': 'Nom' })]
        })
        await flushPromises()

        expect(document.activeElement).toBe(document.querySelector('input'))
    })

    it('goes to the first footer button losing nothing where no field is marked nor in the body', async () => {
        modal(true, {
            default: () => [h('p', {}, 'Texte')],
            footer: () => [
                h('button', { class: 'btn-error' }, 'Supprimer'),
                h('button', {}, 'Enregistrer')
            ]
        })
        await flushPromises()

        expect(document.activeElement?.textContent).toBe('Enregistrer')
    })

    it('returns the focus where it was once closed', async () => {
        const opener = document.createElement('button')
        document.body.append(opener)
        opener.focus()
        const wrapper = modal(false, { default: () => [h('input', { 'aria-label': 'Nom' })] })

        await wrapper.setProps({ isOpen: true })
        await flushPromises()
        expect(document.activeElement).toBe(document.querySelector('input'))

        await wrapper.setProps({ isOpen: false })
        expect(document.activeElement).toBe(opener)
    })
})
