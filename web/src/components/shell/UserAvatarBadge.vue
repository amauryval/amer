<script setup lang="ts">
import { User } from '@lucide/vue'

withDefaults(defineProps<{ size?: 'sm' | 'md' }>(), { size: 'md' })
</script>

<template>
    <span
        class="flex shrink-0 items-center justify-center rounded-full bg-primary text-primary-content ring-2 ring-base-300"
        :class="size === 'sm' ? 'h-8 w-8' : 'h-9 w-9'"
        aria-hidden="true"
    >
        <User :class="size === 'sm' ? 'h-4 w-4' : 'h-5 w-5'" />
    </span>
</template>
