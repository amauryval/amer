import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { afterEach, describe, expect, it } from 'vitest'
import { useTableActions } from '@/components/composables/useTableActions'
import TableActionsMenu from '@/components/TableActionsMenu.vue'

describe('TableActionsMenu', () => {
    let mounted: VueWrapper | undefined

    afterEach(() => {
        mounted?.unmount()
        mounted = undefined
        useTableActions().asked.value = null
    })

    const mountMenu = (props: { table: string; component: string }) => {
        mounted = mount(TableActionsMenu, { props, attachTo: document.body })
        return mounted
    }

    const open = async (props: { table: string; component: string }) => {
        const menu = mountMenu(props)
        await menu.get('button').trigger('click')
        return menu
    }

    const names = (menu: VueWrapper) => menu.findAll('[role="menuitem"]').map((item) => item.text())

    const focused = () => document.activeElement?.textContent?.trim()

    const press = (menu: VueWrapper, key: string) =>
        menu.get('[role="menu"]').trigger('keydown', { key })

    it('is named after its table, the guillemets holding non-breaking spaces', () => {
        const button = mountMenu({ table: 'items', component: '' }).get('button')

        expect(button.attributes('aria-label')).toBe('Actions sur la table «\u00a0items\u00a0»')
        expect(button.attributes('title')).toBe('Actions sur la table «\u00a0items\u00a0»')
    })

    it('opens on rename, duplicate, export and remove, the first one having the focus', async () => {
        const menu = await open({ table: 'items', component: '' })

        expect(names(menu)).toEqual(['Renommer', 'Dupliquer', 'Exporter', 'Supprimer'])
        expect(focused()).toBe('Renommer')
    })

    it('offers the duplicate and the export alone for the table of a component', async () => {
        const menu = await open({ table: 'mail_logs', component: 'mail' })

        expect(names(menu)).toEqual(['Dupliquer', 'Exporter'])
    })

    it('moves with the arrows, Home and End, and wraps', async () => {
        const menu = await open({ table: 'items', component: '' })

        await press(menu, 'ArrowDown')
        expect(focused()).toBe('Dupliquer')
        await press(menu, 'ArrowDown')
        expect(focused()).toBe('Exporter')
        await press(menu, 'ArrowDown')
        expect(focused()).toBe('Supprimer')
        await press(menu, 'ArrowDown')
        expect(focused()).toBe('Renommer')
        await press(menu, 'ArrowUp')
        expect(focused()).toBe('Supprimer')
        await press(menu, 'Home')
        expect(focused()).toBe('Renommer')
        await press(menu, 'End')
        expect(focused()).toBe('Supprimer')
    })

    it('closes on Escape and gives the focus back to its button', async () => {
        const menu = await open({ table: 'items', component: '' })

        await press(menu, 'Escape')

        expect(menu.find('[role="menu"]').exists()).toBe(false)
        expect(document.activeElement).toBe(menu.get('button').element)
    })

    it('closes on a click outside', async () => {
        const menu = await open({ table: 'items', component: '' })

        document.body.dispatchEvent(new Event('pointerdown', { bubbles: true }))
        await flushPromises()

        expect(menu.find('[role="menu"]').exists()).toBe(false)
    })

    it.each([
        ['Renommer', 'rename'],
        ['Dupliquer', 'duplicate'],
        ['Exporter', 'export'],
        ['Supprimer', 'remove']
    ])('choosing %s asks %s of the table, and closes the menu', async (label, action) => {
        const menu = await open({ table: 'items', component: '' })

        await menu
            .findAll('[role="menuitem"]')
            .find((item) => item.text() === label)
            ?.trigger('click')

        expect(useTableActions().asked.value).toEqual({ action, table: 'items' })
        expect(menu.find('[role="menu"]').exists()).toBe(false)
        expect(document.activeElement).toBe(menu.get('button').element)
    })
})
