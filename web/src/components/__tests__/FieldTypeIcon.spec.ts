import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import type { FieldType, Shape } from '@/api/schema'
import FieldTypeIcon from '@/components/FieldTypeIcon.vue'

const SHAPES: [Shape, string][] = [
    ['point', 'Géométrie\u00a0: Point'],
    ['linestring', 'Géométrie\u00a0: Ligne'],
    ['polygon', 'Géométrie\u00a0: Polygone'],
    ['geometrycollection', 'Géométrie\u00a0: Collection']
]

describe('FieldTypeIcon', () => {
    const shaped = (shape: Shape) => mount(FieldTypeIcon, { props: { type: 'geometry', shape } })

    it.each<[FieldType, string]>([
        ['text', 'Texte'],
        ['integer', 'Nombre entier'],
        ['decimal', 'Nombre à virgule'],
        ['boolean', 'Oui ou non'],
        ['date', 'Date'],
        ['instant', 'Date et heure'],
        ['json', 'Donnée structurée (JSON)'],
        ['geometry', 'Géométrie'],
        ['relation', 'Clé étrangère (N → 1)'],
        ['relations', 'Clés étrangères (N → N)'],
        ['file', 'Fichier'],
        ['files', 'Fichiers'],
        ['', 'Type non géré']
    ])('draws the icon of the %s type, named %s', (type, name) => {
        const wrapper = mount(FieldTypeIcon, { props: { type } })

        expect(wrapper.find('svg').exists()).toBe(true)
        expect(wrapper.attributes('aria-label')).toBe(name)
        expect(wrapper.attributes('title')).toBe(name)
    })

    it('draws the icon of a list of choices, named Liste de choix', () => {
        const wrapper = mount(FieldTypeIcon, { props: { type: 'text', choices: true } })

        expect(wrapper.attributes('aria-label')).toBe('Liste de choix')
    })

    it.each(SHAPES)('draws the icon of a %s geometry, named %s', (shape, name) => {
        const wrapper = shaped(shape)

        expect(wrapper.find('svg').exists()).toBe(true)
        expect(wrapper.attributes('aria-label')).toBe(name)
        expect(wrapper.attributes('title')).toBe(name)
    })

    it('draws a different icon for each shape', () => {
        const drawn = new Set(SHAPES.map(([shape]) => shaped(shape).find('svg').html()))

        expect(drawn.size).toBe(SHAPES.length)
    })
})
