<script setup lang="ts">
import FieldErrors from './FieldErrors.vue'
import FormLegend from './FormLegend.vue'

withDefaults(
    defineProps<{
        label: string
        options: readonly { value: string; label: string }[]
        errors?: string[]
        disabled?: boolean
    }>(),
    { errors: () => [] }
)

const value = defineModel<string>({ required: true })
</script>

<template>
    <fieldset class="fieldset w-full min-w-0">
        <FormLegend :text="label" />
        <select
            v-model="value"
            class="select select-sm w-full"
            :class="{ 'select-error': errors.length > 0 }"
            :disabled="disabled"
            :aria-label="label"
            :aria-invalid="errors.length > 0"
        >
            <option v-for="option in options" :key="option.value" :value="option.value">
                {{ option.label }}
            </option>
        </select>
        <FieldErrors :errors="errors" />
    </fieldset>
</template>
