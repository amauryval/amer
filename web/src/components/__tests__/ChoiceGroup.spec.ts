import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import { defineComponent, markRaw } from 'vue'
import ChoiceGroup from '@/components/ChoiceGroup.vue'

const icon = markRaw(defineComponent({ render: () => null }))

const choices = [
    { value: 'light', label: 'Clair', icon },
    { value: 'dark', label: 'Sombre', icon },
    { value: 'system', label: 'Système', icon }
]

const mountGroup = (modelValue: string) =>
    mount(ChoiceGroup, { props: { label: 'Thème', choices, modelValue } })

describe('ChoiceGroup', () => {
    it('gives the group its label and each choice its label as title and aria-label', () => {
        const wrapper = mountGroup('dark')

        expect(wrapper.get('[role="group"]').attributes('aria-label')).toBe('Thème')
        expect(wrapper.findAll('button').map((button) => button.attributes('aria-label'))).toEqual([
            'Clair',
            'Sombre',
            'Système'
        ])
        expect(wrapper.findAll('button').map((button) => button.attributes('title'))).toEqual([
            'Clair',
            'Sombre',
            'Système'
        ])
        expect(wrapper.findAll('button').map((button) => button.text())).toEqual(['', '', ''])
    })

    it('marks only the chosen one as pressed', () => {
        const wrapper = mountGroup('dark')

        expect(
            wrapper.findAll('button').map((button) => button.attributes('aria-pressed'))
        ).toEqual(['false', 'true', 'false'])
    })

    it('emits the value of the choice clicked', async () => {
        const wrapper = mountGroup('dark')

        await wrapper.get('[aria-label="Système"]').trigger('click')

        expect(wrapper.emitted('update:modelValue')).toEqual([['system']])
    })
})
