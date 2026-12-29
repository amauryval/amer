<script setup lang="ts">
import { computed } from 'vue'
import type { FieldType } from '@/api/schema'
import { t } from '@/i18n/text'
import FormInput from './form/FormInput.vue'
import FormSelect from './form/FormSelect.vue'
import FormTextarea from './form/FormTextarea.vue'

const props = withDefaults(
    defineProps<{
        type: FieldType
        label: string
        caption?: string
        allowed?: string[]
        errors?: string[]
        disabled?: boolean
    }>(),
    { allowed: () => [], errors: () => [] }
)

const value = defineModel<string>({ required: true })

const DAY = /^\d{4}-\d{2}-\d{2}$/

const choices = computed(() => {
    if (props.type === 'boolean') {
        return [
            { value: 'true', label: t('value.yes') },
            { value: 'false', label: t('value.no') }
        ]
    }
    return props.allowed.map((text) => ({ value: text, label: text }))
})

// A value outside the choices, as the SQL of a default, stays shown.
const options = computed(() => {
    const known = !value.value || choices.value.some((choice) => choice.value === value.value)
    const current = known ? [] : [{ value: value.value, label: value.value }]
    return [{ value: '', label: t('value.none') }, ...choices.value, ...current]
})

const inputType = computed(() =>
    props.type === 'date' && (!value.value || DAY.test(value.value)) ? 'date' : 'text'
)
const inputMode = computed(() => {
    if (props.type === 'integer') return 'numeric'
    return props.type === 'decimal' ? 'decimal' : 'text'
})
</script>

<template>
    <FormSelect
        v-if="choices.length > 0"
        v-model="value"
        :label="label"
        :caption="caption"
        :options="options"
        :errors="errors"
        :disabled="disabled"
    />
    <FormTextarea
        v-else-if="type === 'json'"
        v-model="value"
        :label="label"
        :caption="caption"
        :errors="errors"
        :disabled="disabled"
    />
    <FormInput
        v-else
        v-model="value"
        :label="label"
        :caption="caption"
        :type="inputType"
        :inputmode="inputMode"
        :errors="errors"
        :disabled="disabled"
    />
</template>
