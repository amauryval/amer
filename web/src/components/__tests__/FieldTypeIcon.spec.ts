import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import type { FieldType } from '@/api/schema'
import FieldTypeIcon from '@/components/FieldTypeIcon.vue'

describe('FieldTypeIcon', () => {
    it.each<[FieldType, string]>([
        ['text', 'Texte'],
        ['integer', 'Nombre entier'],
        ['decimal', 'Nombre à virgule'],
        ['boolean', 'Oui ou non'],
        ['date', 'Date'],
        ['instant', 'Date et heure'],
        ['json', 'Donnée structurée (JSON)'],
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
})
