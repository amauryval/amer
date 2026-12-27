<script setup lang="ts">
import { onMounted, useTemplateRef, watch } from 'vue'
import FieldErrors from '@/components/form/FieldErrors.vue'
import FormLegend from '@/components/form/FormLegend.vue'
import { withSeconds } from './instantText'

// Stands for what the input holds and cannot read, which is not an empty input.
const UNREADABLE = 'unreadable'

defineProps<{ label: string; errors: string[] }>()
const value = defineModel<string>({ required: true })

const input = useTemplateRef<HTMLInputElement>('input')

// Written only when it says otherwise: rewriting would drop what is half typed.
const sync = () => {
    const element = input.value
    if (!element || value.value === UNREADABLE) return
    if (withSeconds(element.value) !== value.value) element.value = value.value
}

onMounted(sync)
watch(value, sync, { flush: 'post' })

const read = () => {
    const element = input.value
    if (!element) return
    const text = element.validity.badInput ? UNREADABLE : withSeconds(element.value)
    if (text !== value.value) value.value = text
}
</script>

<template>
    <fieldset class="fieldset w-full min-w-0">
        <FormLegend :text="label" />
        <input
            ref="input"
            class="input input-sm w-full"
            :class="{ 'input-error': errors.length > 0 }"
            type="datetime-local"
            step="1"
            :aria-label="label"
            :aria-invalid="errors.length > 0"
            @input="read"
            @change="read"
            @blur="read"
        />
        <FieldErrors :errors="errors" />
    </fieldset>
</template>
