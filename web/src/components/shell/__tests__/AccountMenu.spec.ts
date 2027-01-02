import { flushPromises, mount, type DOMWrapper, type VueWrapper } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import AccountMenu from '@/components/shell/AccountMenu.vue'

describe('AccountMenu', () => {
    let mounted: VueWrapper | undefined
    let homeMeta: HTMLMetaElement | undefined
    let added: ReturnType<typeof vi.spyOn<Document, 'addEventListener'>>
    let removed: ReturnType<typeof vi.spyOn<Document, 'removeEventListener'>>

    const mountMenu = (isSimulated = false) => {
        const wrapper = mount(AccountMenu, {
            attachTo: document.body,
            props: { userName: 'demo-admin', isSimulated }
        })
        mounted = wrapper
        return wrapper
    }

    const button = (wrapper: VueWrapper) => wrapper.get('[aria-label="Compte"]')
    const panel = (wrapper: VueWrapper) => wrapper.find('#account-panel')
    const openPanel = (wrapper: VueWrapper) => wrapper.get('#account-panel')

    const press = async (target: DOMWrapper<Element>) => {
        await target.trigger('click')
        await flushPromises()
    }

    const dispatch = async (target: EventTarget, event: Event) => {
        target.dispatchEvent(event)
        await flushPromises()
    }

    const dismissListenersLeft = () =>
        added.mock.calls.filter(
            ([type, listener]) =>
                ['pointerdown', 'keydown'].includes(type) &&
                !removed.mock.calls.some(
                    ([removedType, removedListener]) =>
                        removedType === type && removedListener === listener
                )
        )

    beforeEach(() => {
        added = vi.spyOn(document, 'addEventListener')
        removed = vi.spyOn(document, 'removeEventListener')
    })

    afterEach(() => {
        mounted?.unmount()
        mounted = undefined
        homeMeta?.remove()
        homeMeta = undefined
        vi.restoreAllMocks()
    })

    it('is closed at first, its button naming the panel it controls', () => {
        const wrapper = mountMenu()

        expect(button(wrapper).attributes('aria-expanded')).toBe('false')
        expect(button(wrapper).attributes('aria-controls')).toBe('account-panel')
        expect(button(wrapper).attributes('title')).toBe('Compte')
        expect(panel(wrapper).exists()).toBe(false)
    })

    it('opens on a click, and closes on the next', async () => {
        const wrapper = mountMenu()

        await press(button(wrapper))
        expect(button(wrapper).attributes('aria-expanded')).toBe('true')
        expect(openPanel(wrapper).exists()).toBe(true)

        await press(button(wrapper))
        expect(button(wrapper).attributes('aria-expanded')).toBe('false')
        expect(panel(wrapper).exists()).toBe(false)
    })

    it.each(['/', '/application/'])('links to the configured application home %s', async (path) => {
        homeMeta = document.createElement('meta')
        homeMeta.name = 'amer-app-home'
        homeMeta.content = path
        document.head.append(homeMeta)

        const wrapper = mountMenu()
        await press(button(wrapper))

        const home = openPanel(wrapper).get('a')
        expect(home.text()).toBe('Ouvrir l’application')
        expect(home.attributes('href')).toBe(path)
    })

    it('omits the application link when the project has no home configured', async () => {
        const wrapper = mountMenu()
        await press(button(wrapper))

        expect(openPanel(wrapper).find('a').exists()).toBe(false)
    })

    it('closes on Escape and gives the focus back to the button', async () => {
        const wrapper = mountMenu()
        await press(button(wrapper))

        await dispatch(document, new KeyboardEvent('keydown', { key: 'Escape' }))

        expect(panel(wrapper).exists()).toBe(false)
        expect(button(wrapper).attributes('aria-expanded')).toBe('false')
        expect(document.activeElement).toBe(button(wrapper).element)
    })

    it('closes on a pointer down outside, without moving the focus', async () => {
        const wrapper = mountMenu()
        await press(button(wrapper))
        button(wrapper).element.focus()

        await dispatch(document.body, new Event('pointerdown', { bubbles: true }))

        expect(panel(wrapper).exists()).toBe(false)
        expect(document.activeElement).toBe(button(wrapper).element)
    })

    it('stays open on a pointer down inside', async () => {
        const wrapper = mountMenu()
        await press(button(wrapper))

        await dispatch(openPanel(wrapper).element, new Event('pointerdown', { bubbles: true }))

        expect(panel(wrapper).exists()).toBe(true)
    })

    it('closes when the focus leaves for an element outside', async () => {
        const wrapper = mountMenu()
        await press(button(wrapper))

        await dispatch(
            wrapper.element,
            new FocusEvent('focusout', { relatedTarget: document.body })
        )

        expect(panel(wrapper).exists()).toBe(false)
    })

    it('closes when the focus leaves for nothing', async () => {
        const wrapper = mountMenu()
        await press(button(wrapper))

        await dispatch(wrapper.element, new FocusEvent('focusout', { relatedTarget: null }))

        expect(panel(wrapper).exists()).toBe(false)
    })

    it('stays open when the focus moves inside', async () => {
        const wrapper = mountMenu()
        await press(button(wrapper))

        await dispatch(
            wrapper.element,
            new FocusEvent('focusout', { relatedTarget: openPanel(wrapper).element })
        )

        expect(panel(wrapper).exists()).toBe(true)
    })

    it('holds the document listeners while open, and none once closed', async () => {
        const wrapper = mountMenu()

        await press(button(wrapper))
        expect(added).toHaveBeenCalledWith('pointerdown', expect.any(Function))
        expect(added).toHaveBeenCalledWith('keydown', expect.any(Function))
        expect(dismissListenersLeft()).toHaveLength(2)

        await press(button(wrapper))
        expect(dismissListenersLeft()).toEqual([])
    })

    it('holds no document listener once unmounted while open', async () => {
        const wrapper = mountMenu()
        await press(button(wrapper))
        expect(dismissListenersLeft()).toHaveLength(2)

        wrapper.unmount()
        mounted = undefined

        expect(dismissListenersLeft()).toEqual([])
    })
})
