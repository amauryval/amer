<script setup lang="ts">
import type { Component } from 'vue'

withDefaults(defineProps<{ icon: Component; label: string; variant?: 'neutral' | 'ghost' }>(), {
    variant: 'neutral'
})
</script>

<template>
    <button
        type="button"
        class="btn btn-sm btn-square"
        :class="variant === 'ghost' ? 'btn-ghost' : 'btn-neutral'"
        :title="label"
        :aria-label="label"
    >
        <component :is="icon" class="h-4 w-4" aria-hidden="true" />
    </button>
</template>
