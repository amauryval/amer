import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { h } from 'vue'
import DataTable from '../DataTable.vue'
import type { ColumnPickerState, DataColumn, Sorted } from '../types'

interface Row {
    id: string
    name: string
    size: number
}

const rows: Row[] = [
    { id: 'a', name: 'Alpha', size: 30 },
    { id: 'b', name: 'Bravo', size: 10 }
]

const columns: DataColumn[] = [
    { id: 'name', label: 'Nom', size: 200, sortable: true },
    { id: 'size', label: 'Taille', size: 100, numeric: true },
    { id: 'extra', label: 'Extra', size: 100 }
]

let mounted: VueWrapper | null = null

const mountTable = (
    {
        slots,
        ...given
    }: { sorted?: Sorted; still?: boolean; slots?: Record<string, () => unknown> } = {},
    key = 'k'
) => {
    const wrapper = mount(DataTable<Row>, {
        props: {
            rows,
            columns,
            sizingKey: `${key}.widths`,
            visibilityKey: `${key}.columns`,
            ...given
        },
        slots,
        attachTo: document.body
    })
    mounted = wrapper
    return wrapper
}

const picker = (wrapper: VueWrapper) =>
    (wrapper.vm as unknown as { picker: ColumnPickerState }).picker

const headers = (wrapper: VueWrapper) => wrapper.findAll('thead th').map((th) => th.text())

const widths = (wrapper: VueWrapper) =>
    wrapper
        .findAll('col')
        .slice(0, -1)
        .map((col) => (col.element as HTMLElement).style.width)

const edgeOf = (wrapper: VueWrapper, label: string) =>
    wrapper.find(`[role="separator"][aria-label="Largeur de la colonne ${label}"]`)

const remount = (wrapper: VueWrapper, key = 'k') => {
    wrapper.unmount()
    return mountTable({}, key)
}

describe('DataTable', () => {
    afterEach(() => {
        mounted?.unmount()
        mounted = null
        localStorage.clear()
        vi.restoreAllMocks()
    })

    describe('the columns', () => {
        it('shows every column, the first always', () => {
            expect(headers(mountTable())).toEqual(['Nom', 'Taille', 'Extra'])
        })

        it('never offers the first column to hide', () => {
            expect(picker(mountTable()).columns.map(({ id }) => id)).toEqual(['size', 'extra'])
        })

        it('hides a column chosen from the picker, and shows it again', async () => {
            const wrapper = mountTable()
            picker(wrapper).toggle('size')
            await flushPromises()
            expect(headers(wrapper)).toEqual(['Nom', 'Extra'])

            picker(wrapper).toggle('size')
            await flushPromises()
            expect(headers(wrapper)).toEqual(['Nom', 'Taille', 'Extra'])
        })

        it('keeps the hidden columns on the device, table by table, and puts them back at once', async () => {
            const wrapper = mountTable()
            picker(wrapper).toggle('size')
            await flushPromises()

            expect(headers(remount(wrapper))).toEqual(['Nom', 'Extra'])
            expect(headers(remount(mounted as VueWrapper, 'other'))).toEqual([
                'Nom',
                'Taille',
                'Extra'
            ])
        })

        it('ignores a stored hidden column the table does not have', () => {
            localStorage.setItem('k.columns', JSON.stringify({ zzz: true }))

            expect(headers(mountTable())).toEqual(['Nom', 'Taille', 'Extra'])
        })

        it('shows the first column even when its choice is stored hidden', () => {
            localStorage.setItem('k.columns', JSON.stringify({ name: true }))

            expect(headers(mountTable())).toEqual(['Nom', 'Taille', 'Extra'])
        })

        it('reset shows every column again and puts every width back', async () => {
            const wrapper = mountTable()
            picker(wrapper).toggle('size')
            await edgeOf(wrapper, 'Nom').trigger('keydown', { key: 'ArrowLeft' })
            picker(wrapper).reset()
            await flushPromises()

            expect(headers(wrapper)).toEqual(['Nom', 'Taille', 'Extra'])
            expect(widths(wrapper)).toEqual(['200px', '100px', '100px'])
        })
    })

    describe('the widths', () => {
        it('moves a column by 16 px with the arrows, and never under 60 px', async () => {
            const wrapper = mountTable()
            const edge = edgeOf(wrapper, 'Extra')
            await edge.trigger('keydown', { key: 'ArrowLeft' })
            expect(widths(wrapper)[2]).toBe('84px')

            for (let press = 0; press < 4; press++)
                await edge.trigger('keydown', { key: 'ArrowLeft' })
            expect(widths(wrapper)[2]).toBe('60px')
        })

        it('puts a width back on Enter or on a double click', async () => {
            const wrapper = mountTable()
            const edge = edgeOf(wrapper, 'Extra')
            await edge.trigger('keydown', { key: 'ArrowRight' })
            await edge.trigger('keydown', { key: 'Enter' })
            expect(widths(wrapper)[2]).toBe('100px')

            await edge.trigger('keydown', { key: 'ArrowRight' })
            await edge.trigger('dblclick')
            expect(widths(wrapper)[2]).toBe('100px')
        })

        it('sets the width from where a pointer drag took the edge', async () => {
            const wrapper = mountTable()
            const edge = edgeOf(wrapper, 'Nom').element
            edge.dispatchEvent(
                new MouseEvent('pointerdown', { button: 0, clientX: 100, bubbles: true })
            )
            edge.dispatchEvent(
                new MouseEvent('pointermove', { button: 0, clientX: 150, bubbles: true })
            )
            await flushPromises()

            expect(widths(wrapper)[0]).toBe('250px')
        })

        it('keeps a width per table, and puts it back at once on a new mount', async () => {
            const wrapper = mountTable()
            await edgeOf(wrapper, 'Nom').trigger('keydown', { key: 'ArrowRight' })

            expect(widths(remount(wrapper))[0]).toBe('216px')
            expect(widths(remount(mounted as VueWrapper, 'other'))[0]).toBe('200px')
        })

        it('ignores a stored width that cannot be read', () => {
            localStorage.setItem('k.widths', JSON.stringify({ name: 5 }))

            expect(widths(mountTable())[0]).toBe('200px')
        })

        it('works without a storage: the width lasts the visit', async () => {
            vi.spyOn(Storage.prototype, 'getItem').mockImplementation(() => {
                throw new Error('denied')
            })
            vi.spyOn(Storage.prototype, 'setItem').mockImplementation(() => {
                throw new Error('denied')
            })
            const wrapper = mountTable()
            await edgeOf(wrapper, 'Nom').trigger('keydown', { key: 'ArrowRight' })

            expect(widths(wrapper)[0]).toBe('216px')
        })
    })

    describe('the rows', () => {
        it('shows the direction of the sorted column only', () => {
            const wrapper = mountTable({ sorted: { id: 'name', direction: 'descending' } })
            const [name, size] = wrapper.findAll('thead th')

            expect(name?.attributes('aria-sort')).toBe('descending')
            expect(size?.attributes('aria-sort')).toBeUndefined()
        })

        it('asks to sort by the id of a sortable title, and has no button on the others', async () => {
            const wrapper = mountTable()
            await wrapper.findAll('thead th')[0]?.find('button').trigger('click')

            expect(wrapper.emitted('sort')).toEqual([['name']])
            expect(wrapper.findAll('thead th')[1]?.find('button').exists()).toBe(false)
        })

        it('opens a row when it is clicked', async () => {
            const wrapper = mountTable()
            await wrapper.findAll('tbody tr')[1]?.trigger('click')

            expect(wrapper.emitted('open')).toEqual([[rows[1]]])
        })

        it('opens no row while a text is selected', async () => {
            vi.spyOn(window, 'getSelection').mockReturnValue({
                toString: () => 'Alp'
            } as Selection)
            const wrapper = mountTable()
            await wrapper.findAll('tbody tr')[0]?.trigger('click')

            expect(wrapper.emitted('open')).toBeUndefined()
        })

        it('opens no row when the table is still, whatever the click', async () => {
            const wrapper = mountTable({ still: true })
            await wrapper.findAll('tbody tr')[1]?.trigger('click')

            expect(wrapper.emitted('open')).toBeUndefined()
        })

        it('shows a tool beside the title of its column, and a click on it asks no sort', async () => {
            const wrapper = mountTable({
                slots: {
                    'tool-name': () => h('button', { type: 'button', class: 'tool' }, 'Outil')
                }
            })
            const buttons = wrapper.findAll('thead th')[0]?.findAll('button') ?? []
            await buttons[1]?.trigger('click')

            expect(buttons[1]?.classes()).toContain('tool')
            expect(wrapper.emitted('sort')).toBeUndefined()
        })

        it('aligns a numeric column at the right, its cells too', () => {
            const wrapper = mountTable()
            const [size, extra] = wrapper.findAll('tbody tr')[0]?.findAll('td') ?? []

            expect(size?.classes()).toContain('text-right')
            expect(extra?.classes()).not.toContain('text-right')
        })
    })
})
