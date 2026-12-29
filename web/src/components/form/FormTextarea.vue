<script setup lang="ts">
import { useId } from 'vue'
import FieldErrors from './FieldErrors.vue'
import FormLegend from './FormLegend.vue'

withDefaults(
    defineProps<{
        label: string
        errors?: string[]
        // Shown in place of the label, which stays the accessible name.
        caption?: string
        disabled?: boolean
        rows?: number
    }>(),
    {
        errors: () => [],
        rows: 3
    }
)

const value = defineModel<string>({ required: true })

const errorsId = useId()
</script>

<template>
    <fieldset class="fieldset w-full min-w-0">
        <FormLegend :text="caption ?? label" />
        <textarea
            v-model="value"
            class="textarea textarea-sm field-sizing-content min-h-0 w-full"
            :class="{ 'textarea-error': errors.length > 0 }"
            :rows="rows"
            :disabled="disabled"
            :aria-label="label"
            :aria-invalid="errors.length > 0"
            :aria-describedby="errors.length > 0 ? errorsId : undefined"
        />
        <FieldErrors :id="errorsId" :errors="errors" />
    </fieldset>
</template>
