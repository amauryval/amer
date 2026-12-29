<script setup lang="ts">
import type { Component } from 'vue'
import { CircleAlert, Info, TriangleAlert } from '@lucide/vue'

defineProps<{
    type: 'info' | 'warning' | 'error'
    message: string
}>()

const LOOKS: Record<'info' | 'warning' | 'error', { icon: Component; box: string; mark: string }> =
    {
        info: { icon: Info, box: 'border-info bg-info/8', mark: 'text-info' },
        warning: { icon: TriangleAlert, box: 'border-warning bg-warning/8', mark: 'text-warning' },
        error: { icon: CircleAlert, box: 'border-error bg-error/8', mark: 'text-error' }
    }
</script>

<template>
    <div
        role="alert"
        class="flex gap-3 rounded-field border-l-3 px-3 py-2.5"
        :class="LOOKS[type].box"
    >
        <component
            :is="LOOKS[type].icon"
            class="mt-0.5 h-4 w-4 shrink-0"
            :class="LOOKS[type].mark"
            aria-hidden="true"
        />
        <div class="flex min-w-0 flex-wrap items-center gap-x-3 gap-y-2">
            <p class="text-sm text-base-content">{{ message }}</p>
            <slot />
        </div>
    </div>
</template>
