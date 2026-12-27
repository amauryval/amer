<script setup lang="ts">
defineProps<{
    type: 'warning' | 'error'
    message: string
}>()
</script>

<template>
    <div
        role="alert"
        class="alert alert-soft"
        :class="type === 'error' ? 'alert-error' : 'alert-warning'"
    >
        <div class="flex flex-wrap items-center gap-x-3 gap-y-2">
            <p class="text-sm text-base-content">{{ message }}</p>
            <slot />
        </div>
    </div>
</template>
