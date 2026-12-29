import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import ColumnResizer from '../ColumnResizer.vue'

const mountEdge = (width = 200) => mount(ColumnResizer, { props: { width, column: 'Nom' } })

const pointer = (type: string, clientX: number, button = 0) =>
    new MouseEvent(type, { button, clientX, bubbles: true })

describe('ColumnResizer', () => {
    it('is a separator named after its column, with its width', () => {
        const edge = mountEdge().find('[role="separator"]')

        expect(edge.attributes('aria-label')).toBe('Largeur de la colonne Nom')
        expect(edge.attributes('aria-valuenow')).toBe('200')
        expect(edge.attributes('tabindex')).toBe('0')
    })

    it.each([
        ['ArrowLeft', [184]],
        ['ArrowRight', [216]]
    ])('moves the edge by 16 px on %s', async (key, expected) => {
        const wrapper = mountEdge()
        await wrapper.find('[role="separator"]').trigger('keydown', { key })

        expect(wrapper.emitted('resize')).toEqual([expected])
    })

    it('resets the width on Enter and on a double click, and on no other key', async () => {
        const wrapper = mountEdge()
        const edge = wrapper.find('[role="separator"]')
        await edge.trigger('keydown', { key: 'Enter' })
        await edge.trigger('dblclick')
        await edge.trigger('keydown', { key: 'a' })

        expect(wrapper.emitted('reset')).toHaveLength(2)
        expect(wrapper.emitted('resize')).toBeUndefined()
    })

    it('follows the pointer from where it took the edge, until it is let go', () => {
        const wrapper = mountEdge()
        const edge = wrapper.find('[role="separator"]').element
        edge.dispatchEvent(pointer('pointerdown', 100))
        edge.dispatchEvent(pointer('pointermove', 130))
        edge.dispatchEvent(pointer('pointerup', 130))
        edge.dispatchEvent(pointer('pointermove', 160))

        expect(wrapper.emitted('resize')).toEqual([[230]])
    })

    it('does not start a drag with another button than the main one', () => {
        const wrapper = mountEdge()
        const edge = wrapper.find('[role="separator"]').element
        edge.dispatchEvent(pointer('pointerdown', 100, 2))
        edge.dispatchEvent(pointer('pointermove', 130))

        expect(wrapper.emitted('resize')).toBeUndefined()
    })
})
