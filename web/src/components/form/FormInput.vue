<script setup lang="ts">
import FieldErrors from './FieldErrors.vue'
import FormLegend from './FormLegend.vue'

withDefaults(
    defineProps<{
        label: string
        errors?: string[]
        type?: string
        inputmode?: 'text' | 'numeric' | 'decimal'
        disabled?: boolean
    }>(),
    { errors: () => [], type: 'text', inputmode: undefined }
)

const value = defineModel<string>({ required: true })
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
            :disabled="disabled"
            autocomplete="off"
            :aria-label="label"
            :aria-invalid="errors.length > 0"
        />
        <FieldErrors :errors="errors" />
    </fieldset>
</template>
