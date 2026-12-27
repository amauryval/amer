<script setup lang="ts">
defineProps<{
    type: 'info' | 'warning' | 'error'
    message: string
}>()
</script>

<template>
    <div
        role="alert"
        class="alert alert-soft"
        :class="{
            'alert-info': type === 'info',
            'alert-warning': type === 'warning',
            'alert-error': type === 'error'
        }"
    >
        <div class="flex flex-wrap items-center gap-x-3 gap-y-2">
            <p class="text-sm text-base-content">{{ message }}</p>
            <slot />
        </div>
    </div>
</template>
