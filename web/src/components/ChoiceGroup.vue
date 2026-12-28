<script setup lang="ts" generic="T extends string">
import type { Component } from 'vue'

defineProps<{
    label: string
    choices: readonly { value: T; label: string; icon: Component; disabled?: boolean }[]
    modelValue: T
}>()
const emit = defineEmits<{ 'update:modelValue': [value: T] }>()
</script>

<template>
    <div class="join" role="group" :aria-label="label">
        <button
            v-for="choice in choices"
            :key="choice.value"
            type="button"
            class="btn btn-sm join-item flex-1"
            :class="{ 'btn-primary': modelValue === choice.value }"
            :title="choice.label"
            :aria-label="choice.label"
            :aria-pressed="modelValue === choice.value"
            :disabled="choice.disabled"
            @click="emit('update:modelValue', choice.value)"
        >
            <component :is="choice.icon" class="h-4 w-4" aria-hidden="true" />
        </button>
    </div>
</template>
