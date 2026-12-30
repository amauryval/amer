<script setup lang="ts" generic="T extends string">
import type { Component } from 'vue'
import { actionHue } from './iconHues'

defineProps<{
    label: string
    choices: readonly {
        value: T
        label: string
        icon: Component
        disabled?: boolean
        named?: boolean
    }[]
    modelValue: T
}>()
const emit = defineEmits<{ 'update:modelValue': [value: T] }>()
</script>

<template>
    <div class="flex gap-0.5 rounded-field bg-base-200 p-0.5" role="group" :aria-label="label">
        <button
            v-for="choice in choices"
            :key="choice.value"
            type="button"
            class="btn btn-sm min-w-0 flex-1"
            :class="
                modelValue === choice.value
                    ? 'border-(--rule) bg-base-100 shadow-sm'
                    : 'btn-ghost not-disabled:text-base-content/70'
            "
            :title="choice.label"
            :aria-label="choice.label"
            :aria-pressed="modelValue === choice.value"
            :disabled="choice.disabled"
            @click="emit('update:modelValue', choice.value)"
        >
            <component
                :is="choice.icon"
                class="h-4.5 w-4.5 shrink-0"
                :class="!choice.disabled && actionHue(choice.icon)"
                aria-hidden="true"
            />
            <span v-if="choice.named" class="truncate">{{ choice.label }}</span>
        </button>
    </div>
</template>
