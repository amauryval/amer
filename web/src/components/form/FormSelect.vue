<script setup lang="ts">
import { useId } from 'vue'
import FieldErrors from './FieldErrors.vue'
import FormLegend from './FormLegend.vue'

withDefaults(
    defineProps<{
        label: string
        options: readonly { value: string; label: string; disabled?: boolean }[]
        errors?: string[]
        // Shown in place of the label, which stays the accessible name.
        caption?: string
        // The label is left to the screen readers, where a heading already says it.
        hideLabel?: boolean
        disabled?: boolean
    }>(),
    { errors: () => [] }
)

const value = defineModel<string>({ required: true })

const errorsId = useId()
</script>

<template>
    <fieldset class="fieldset w-full min-w-0">
        <FormLegend :class="{ 'sr-only': hideLabel }" :text="caption ?? label" />
        <select
            v-model="value"
            class="select select-sm w-full"
            :class="{ 'select-error': errors.length > 0 }"
            :disabled="disabled"
            :aria-label="label"
            :aria-invalid="errors.length > 0"
            :aria-describedby="errors.length > 0 ? errorsId : undefined"
        >
            <option
                v-for="option in options"
                :key="option.value"
                :value="option.value"
                :disabled="option.disabled"
            >
                {{ option.label }}
            </option>
        </select>
        <FieldErrors :id="errorsId" :errors="errors" />
    </fieldset>
</template>
