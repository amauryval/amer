import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import { readFile } from '@/api/files'
import { aFile } from '@/test/files'
import RecordCell from '../RecordCell.vue'
import type { Cell, HeldFile } from '../recordCells'

const shown = (cell: Cell) => mount(RecordCell, { props: { cell } })

const held = (id: string, name: string, type = 'image/jpeg'): HeldFile => ({
    id,
    name,
    file: readFile(aFile({ id, name, type }))
})

describe('the cell of a record', () => {
    it('shows an empty value as a dash, read as Vide by the screen readers', () => {
        const wrapper = shown({ kind: 'empty' })

        expect(wrapper.find('[aria-hidden="true"]').text()).toBe('—')
        expect(wrapper.find('.sr-only').text()).toBe('Vide')
    })

    it.each([
        [true, 'Oui'],
        [false, 'Non']
    ])('shows the boolean %s as %s', (value, text) => {
        expect(shown({ kind: 'boolean', value }).text()).toBe(text)
    })

    it('shows a text with allowed values as a badge', () => {
        expect(shown({ kind: 'choice', text: 'red' }).find('.badge').text()).toBe('red')
    })

    it('shows the names of a relation, and counts the ones left out, readable on hover', () => {
        const wrapper = shown({ kind: 'relation', names: ['red', 'blue', 'cyan'] })

        expect(wrapper.text()).toContain('red')
        expect(wrapper.text()).toContain('blue')
        expect(wrapper.text()).not.toContain('cyan')
        expect(wrapper.text()).toContain('+1')
        expect(wrapper.attributes('title')).toBe('red, blue, cyan')
    })

    it('counts no name left out for a relation of two names', () => {
        expect(shown({ kind: 'relation', names: ['red', 'blue'] }).text()).not.toContain('+')
    })

    it('shows the thumbnails of up to three images, then counts the others', () => {
        const images = ['a', 'b', 'c', 'd'].map((id) => held(id, `${id}.jpg`))

        expect(shown({ kind: 'files', files: images.slice(0, 3) }).findAll('img')).toHaveLength(3)
        const wrapper = shown({ kind: 'files', files: images })
        expect(wrapper.findAll('img')).toHaveLength(3)
        expect(wrapper.text()).toContain('+1')
    })

    it('names a file that is not an image, one at a time, and counts the others', () => {
        const wrapper = shown({
            kind: 'files',
            files: [
                held('p1', 'doc.pdf', 'application/pdf'),
                held('p2', 'b.pdf', 'application/pdf')
            ]
        })

        expect(wrapper.text()).toContain('doc.pdf')
        expect(wrapper.text()).toContain('+1')
        expect(wrapper.attributes('title')).toBe('doc.pdf, b.pdf')
    })
})
