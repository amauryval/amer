import { mount, type VueWrapper } from '@vue/test-utils'
import { afterEach, describe, expect, it } from 'vitest'
import SaveActions from '@/components/SaveActions.vue'
import { byLabel, isShown, press } from '@/test/server'

type Given = Partial<{
    removable: boolean
    dirty: boolean
    saving: boolean
    blocked: boolean
    fresh: boolean
}>

describe('SaveActions', () => {
    const mounts: VueWrapper[] = []

    afterEach(() => {
        mounts.splice(0).forEach((wrapper) => wrapper.unmount())
    })

    const mountWith = (given: Given = {}) => {
        const wrapper = mount(SaveActions, {
            props: { removable: false, dirty: false, saving: false, ...given },
            attachTo: document.body
        })
        mounts.push(wrapper)
        return wrapper
    }

    it.each<[string, Given, boolean]>([
        ['a clean form', {}, true],
        ['a changed form', { dirty: true }, false],
        ['a form not created yet', { fresh: true }, false],
        ['a changed form being saved', { dirty: true, saving: true }, true],
        ['a changed form that is blocked', { dirty: true, blocked: true }, true]
    ])('has save disabled for %s', (_name, given, disabled) => {
        mountWith(given)

        expect(byLabel('Enregistrer')).toHaveProperty('disabled', disabled)
    })

    it.each<[string, KeyboardEventInit]>([
        ['Ctrl+S', { key: 's', ctrlKey: true }],
        ['Cmd+S', { key: 'S', metaKey: true }]
    ])('saves a changed form on %s', (_name, init) => {
        const wrapper = mountWith({ dirty: true })
        window.dispatchEvent(new KeyboardEvent('keydown', { ...init, bubbles: true }))

        expect(wrapper.emitted('save')).toHaveLength(1)
    })

    it('does not save on Ctrl+S when nothing changed, nor while a dialog is open', () => {
        const wrapper = mountWith()
        window.dispatchEvent(new KeyboardEvent('keydown', { key: 's', ctrlKey: true }))
        expect(wrapper.emitted('save')).toBeUndefined()

        const changed = mountWith({ dirty: true })
        const dialog = document.createElement('div')
        dialog.setAttribute('role', 'dialog')
        document.body.append(dialog)
        window.dispatchEvent(new KeyboardEvent('keydown', { key: 's', ctrlKey: true }))
        dialog.remove()

        expect(changed.emitted('save')).toBeUndefined()
    })

    it('offers undo only for a changed form, and emits it', async () => {
        mountWith()
        expect(isShown('Annuler les modifications')).toBe(false)

        const changed = mountWith({ dirty: true })
        await press('Annuler les modifications')

        expect(changed.emitted('undo')).toHaveLength(1)
    })

    it('offers remove only for a removable table, and emits it', async () => {
        mountWith()
        expect(isShown('Supprimer')).toBe(false)

        const removable = mountWith({ removable: true })
        await press('Supprimer')

        expect(removable.emitted('remove')).toHaveLength(1)
    })
})
