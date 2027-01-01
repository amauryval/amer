import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { defineComponent, h, ref } from 'vue'
import type { FieldDefinition, Shape } from '@/api/schema'
import BaseModal from '@/components/BaseModal.vue'
import { controlledFetch } from '@/test/fixtures'
import { byLabel, dialog, isShown, press, screenText } from '@/test/server'
import type { MapForm } from '../context'
import EditMap from '../EditMap.vue'
import { fakeDrawing, fakeForm, fakeMap, pointer } from './editing'

const stub = vi.hoisted(() => ({ map: undefined as unknown, mounts: 0 }))

vi.mock('../../BaseMap.vue', async () => {
    const vue = await import('vue')
    return {
        default: vue.defineComponent({
            setup(_, { emit }) {
                vue.onMounted(() => {
                    stub.mounts += 1
                    emit('map-ready', stub.map)
                })
                return () => vue.h('div')
            }
        })
    }
})

vi.mock('../../useBackground', async () => {
    const vue = await import('vue')
    return {
        useBackground: () => ({
            background: vue.shallowRef({}),
            defaultPlace: vue.shallowRef(null)
        })
    }
})

const SQUARE = JSON.stringify({
    type: 'Polygon',
    coordinates: [
        [
            [0, 0],
            [10, 0],
            [10, 10],
            [0, 10],
            [0, 0]
        ]
    ]
})
const WAITING = 'Terminez ou annulez le tracé pour enregistrer.'
const LINE_POINTS: [number, number][] = [
    [0, 0],
    [40, 0]
]

const pages: VueWrapper[] = []

afterEach(() => {
    pages.forEach((page) => page.unmount())
    pages.length = 0
    document.body.replaceChildren()
    vi.unstubAllGlobals()
})

const mounted = (form: MapForm = fakeForm(), shape: Shape = 'polygon', text = SQUARE) => {
    const fake = fakeMap({ west: -1, south: -1, east: 11, north: 11 })
    stub.map = fake.map
    stub.mounts = 0
    document.body.append(fake.container)
    controlledFetch()
    const written: string[] = []
    const drawing = fakeDrawing(ref('place'), form)
    const field: FieldDefinition = { name: 'place', type: 'geometry', shape }
    const Host = defineComponent({
        setup() {
            const value = ref(text)
            return () =>
                h(EditMap, {
                    field,
                    drawing,
                    modelValue: value.value,
                    'onUpdate:modelValue': (next: string) => {
                        written.push(next)
                        value.value = next
                    }
                })
        }
    })
    const page = mount(Host, { attachTo: document.body })
    pages.push(page)
    return { fake, page, written }
}

const saveOnShortcut = () =>
    window.dispatchEvent(new KeyboardEvent('keydown', { key: 's', ctrlKey: true }))

describe('the map of a geometry, enlarged', () => {
    it('is a dialog over the page, with the same map, and is put back', async () => {
        mounted()

        await press('Agrandir la carte')

        expect(dialog()?.parentElement).toBe(document.body)
        expect(isShown('Fermer la carte')).toBe(false)
        expect(stub.mounts).toBe(1)

        await press('Réduire la carte')

        expect(dialog()).toBeNull()
        expect(isShown('Fermer la carte')).toBe(true)
        expect(stub.mounts).toBe(1)
    })

    it('keeps the steps of the drawing when enlarged and put back', async () => {
        const { fake, page, written } = mounted(fakeForm(), 'linestring', '')
        await page.find('[aria-label="Créer une ligne"]').trigger('click')
        LINE_POINTS.forEach((pixel) => fake.fire('click', pointer(pixel)))
        await flushPromises()
        await page.find('[aria-label="Terminer"]').trigger('click')

        await press('Agrandir la carte')

        expect(JSON.parse(written.at(-1) ?? '').coordinates).toHaveLength(2)

        await press('Annuler')

        expect(written.at(-1)).toBe('')
    })

    it('names the field and tells the changes of the form', async () => {
        mounted(fakeForm({ dirty: () => true, others: () => 1 }))

        await press('Agrandir la carte')

        expect(dialog()?.querySelector('h2')?.textContent).toBe('place')
        expect(screenText()).toContain('Modifiée')
        expect(screenText()).toContain('1 autre enregistrement sera modifié')
    })

    it('offers to drop the changes only when the form is changed', async () => {
        const dirty = ref(false)
        const form = fakeForm({ dirty: () => dirty.value })
        mounted(form)
        await press('Agrandir la carte')
        expect(isShown('Annuler les modifications')).toBe(false)

        dirty.value = true
        await flushPromises()
        await press('Annuler les modifications')

        expect(form.undo).toHaveBeenCalledTimes(1)
    })

    it.each<[string, Partial<MapForm>, boolean]>([
        ['an unchanged form', {}, true],
        ['a changed form', { dirty: () => true }, false],
        ['a new record', { fresh: () => true }, false],
        ['a form waiting for a drawing', { dirty: () => true, waiting: () => [WAITING] }, true]
    ])('gives the save of %s the right state', async (_, given, disabled) => {
        mounted(fakeForm(given))
        await press('Agrandir la carte')

        expect(byLabel('Enregistrer')).toHaveProperty('disabled', disabled)
    })

    it('saves once on Ctrl+S', async () => {
        const form = fakeForm({ dirty: () => true })
        mounted(form)
        await press('Agrandir la carte')

        saveOnShortcut()

        expect(form.save).toHaveBeenCalledTimes(1)
    })

    it('does not save on Ctrl+S while the save waits for a drawing', async () => {
        const form = fakeForm({ dirty: () => true, waiting: () => [WAITING] })
        mounted(form)
        await press('Agrandir la carte')

        saveOnShortcut()

        expect(form.save).not.toHaveBeenCalled()
    })

    it('leaves Ctrl+S to a dialog over the enlarged map', async () => {
        const form = fakeForm({ dirty: () => true })
        mounted(form)
        await press('Agrandir la carte')
        pages.push(
            mount(BaseModal, {
                props: { isOpen: true, title: 'Autre fenêtre' },
                attachTo: document.body
            })
        )

        saveOnShortcut()

        expect(form.save).not.toHaveBeenCalled()
    })

    it('gives up a drawing on Escape first, and stays enlarged', async () => {
        const { fake } = mounted()
        await press('Agrandir la carte')
        await press('Créer un trou')

        fake.canvas.dispatchEvent(
            new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true })
        )
        await flushPromises()

        expect(isShown('Terminer')).toBe(false)
        expect(dialog()).not.toBeNull()

        document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))
        await flushPromises()

        expect(dialog()).toBeNull()
    })

    it('closes a dialog over the enlarged map alone on Escape', async () => {
        mounted()
        await press('Agrandir la carte')
        const onClose = vi.fn()
        pages.push(
            mount(BaseModal, {
                props: { isOpen: true, title: 'Autre fenêtre', onClose },
                attachTo: document.body
            })
        )

        document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))

        expect(onClose).toHaveBeenCalledTimes(1)
        expect(isShown('Réduire la carte')).toBe(true)
    })

    it('shows what a save refused, on any field', async () => {
        mounted(
            fakeForm({
                refused: () => ({
                    warning: 'Un avis.',
                    error: 'Un enregistrement alentour a changé entre-temps.',
                    failure: { code: 'internal', params: {} },
                    problems: [{ path: 'writes[1].place', code: 'required', params: {} }]
                })
            })
        )

        await press('Agrandir la carte')

        expect(screenText()).toContain('Un avis.')
        expect(screenText()).toContain('Un enregistrement alentour a changé entre-temps.')
        expect(screenText()).toContain('Le serveur a rencontré une erreur.')
        expect(screenText()).toContain('Obligatoire.')
    })

    it('disables the tools and the save while the form saves', async () => {
        const saving = ref(false)
        const form = fakeForm({ dirty: () => true, saving: () => saving.value })
        mounted(form)
        await press('Agrandir la carte')

        saving.value = true
        await flushPromises()

        expect(byLabel('Créer un trou').closest('fieldset:disabled')).not.toBeNull()
        expect(byLabel('Enregistrer')).toHaveProperty('disabled', true)
    })
})
