<script setup lang="ts">
import { computed, useId } from 'vue'
import FieldErrors from './FieldErrors.vue'
import FormLegend from './FormLegend.vue'

const props = withDefaults(
    defineProps<{
        label: string
        errors?: string[]
        // Shown in place of the label, which stays the accessible name.
        caption?: string
        hint?: string
        placeholder?: string
        disabled?: boolean
        rows?: number
    }>(),
    {
        errors: () => [],
        hint: undefined,
        placeholder: undefined,
        rows: 3
    }
)

const value = defineModel<string>({ required: true })

const hintId = useId()
const errorsId = useId()

const describedBy = computed(() => {
    const ids = [props.hint ? hintId : '', props.errors.length > 0 ? errorsId : '']
    return ids.filter(Boolean).join(' ') || undefined
})
</script>

<template>
    <fieldset class="fieldset w-full min-w-0">
        <FormLegend :text="caption ?? label" />
        <textarea
            v-model="value"
            class="textarea textarea-sm field-sizing-content min-h-0 w-full"
            :class="{ 'textarea-error': errors.length > 0 }"
            :rows="rows"
            :placeholder="placeholder"
            :disabled="disabled"
            :aria-label="label"
            :aria-invalid="errors.length > 0"
            :aria-describedby="describedBy"
        />
        <p v-if="hint" :id="hintId" class="text-xs break-words text-base-content/65">{{ hint }}</p>
        <FieldErrors :id="errorsId" :errors="errors" />
    </fieldset>
</template>
