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
        // The label is left to the screen readers, where a heading already says it.
        hideLabel?: boolean
        hint?: string
        type?: string
        inputmode?: 'text' | 'numeric' | 'decimal'
        disabled?: boolean
        suggestions?: string[]
        maxlength?: number
    }>(),
    {
        errors: () => [],
        hint: undefined,
        type: 'text',
        inputmode: undefined,
        suggestions: () => [],
        maxlength: undefined
    }
)

const value = defineModel<string>({ required: true })

const listId = useId()
const hintId = useId()
const errorsId = useId()

const describedBy = computed(() => {
    const ids = [props.hint ? hintId : '', props.errors.length > 0 ? errorsId : '']
    return ids.filter(Boolean).join(' ') || undefined
})
</script>

<template>
    <fieldset class="fieldset w-full min-w-0">
        <FormLegend :class="{ 'sr-only': hideLabel }" :text="caption ?? label" />
        <input
            v-model="value"
            class="input input-sm w-full"
            :class="{ 'input-error': errors.length > 0 }"
            :type="type"
            :inputmode="inputmode"
            :maxlength="maxlength"
            :disabled="disabled"
            autocomplete="off"
            :aria-label="label"
            :aria-invalid="errors.length > 0"
            :aria-describedby="describedBy"
            :list="suggestions.length > 0 ? listId : undefined"
        />
        <datalist v-if="suggestions.length > 0" :id="listId">
            <option v-for="suggestion in suggestions" :key="suggestion" :value="suggestion" />
        </datalist>
        <p v-if="hint" :id="hintId" class="text-xs text-base-content/65">{{ hint }}</p>
        <FieldErrors :id="errorsId" :errors="errors" />
    </fieldset>
</template>
