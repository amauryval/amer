<script setup lang="ts">
import FieldErrors from './FieldErrors.vue'
import FormLegend from './FormLegend.vue'

withDefaults(defineProps<{ label: string; errors?: string[]; disabled?: boolean }>(), {
    errors: () => []
})

const value = defineModel<string>({ required: true })
</script>

<template>
    <fieldset class="fieldset w-full min-w-0">
        <FormLegend :text="label" />
        <textarea
            v-model="value"
            class="textarea textarea-sm w-full"
            :class="{ 'textarea-error': errors.length > 0 }"
            rows="3"
            :disabled="disabled"
            :aria-label="label"
            :aria-invalid="errors.length > 0"
        />
        <FieldErrors :errors="errors" />
    </fieldset>
</template>
