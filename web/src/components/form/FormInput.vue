<script setup lang="ts">
import { useId } from 'vue'
import FieldErrors from './FieldErrors.vue'
import FormLegend from './FormLegend.vue'

withDefaults(
    defineProps<{
        label: string
        errors?: string[]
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
</script>

<template>
    <fieldset class="fieldset w-full min-w-0">
        <FormLegend :text="label" />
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
            :aria-describedby="hint ? hintId : undefined"
            :list="suggestions.length > 0 ? listId : undefined"
        />
        <datalist v-if="suggestions.length > 0" :id="listId">
            <option v-for="suggestion in suggestions" :key="suggestion" :value="suggestion" />
        </datalist>
        <p v-if="hint" :id="hintId" class="text-xs text-base-content/65">{{ hint }}</p>
        <FieldErrors :errors="errors" />
    </fieldset>
</template>
