import { mount, type VueWrapper } from '@vue/test-utils'
import { afterEach, describe, expect, it } from 'vitest'
import DetailHeader from '@/components/DetailHeader.vue'
import { isShown, press } from '@/test/server'

describe('DetailHeader', () => {
    let mounted: VueWrapper | undefined

    afterEach(() => {
        mounted?.unmount()
        mounted = undefined
    })

    const mountWith = (props: Record<string, unknown> = {}) => {
        mounted = mount(DetailHeader, {
            props: {
                title: 'items',
                editable: true,
                removable: true,
                dirty: true,
                saving: false,
                ...props
            },
            attachTo: document.body
        })
        return mounted
    }

    it('shows the title, and no save actions when it is not editable', () => {
        const wrapper = mountWith({ editable: false })

        expect(wrapper.text()).toContain('items')
        expect(['Enregistrer', 'Annuler les modifications', 'Supprimer'].some(isShown)).toBe(false)
    })

    it('emits save, undo and remove from its actions', async () => {
        const wrapper = mountWith()
        await press('Enregistrer')
        await press('Annuler les modifications')
        await press('Supprimer')

        expect(wrapper.emitted('save')).toHaveLength(1)
        expect(wrapper.emitted('undo')).toHaveLength(1)
        expect(wrapper.emitted('remove')).toHaveLength(1)
    })
})
