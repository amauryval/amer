<script setup lang="ts">
import { computed } from 'vue'

const props = withDefaults(defineProps<{ name: string; size?: 'sm' | 'md' }>(), { size: 'md' })

const initial = computed(() => Array.from(props.name.trim())[0]?.toUpperCase() ?? '')
</script>

<template>
    <span
        data-theme="ink"
        class="flex shrink-0 items-center justify-center rounded-full bg-night text-sm font-semibold text-night-content ring-1 ring-night-content/25"
        :class="size === 'sm' ? 'h-8 w-8' : 'h-9 w-9'"
        aria-hidden="true"
    >
        {{ initial }}
    </span>
</template>
