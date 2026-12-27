<script setup lang="ts">
defineProps<{
    label: string
    value: string
    hint?: string
}>()
</script>

<template>
    <div class="min-w-0 rounded-lg border border-base-300 bg-base-100 px-3 py-2">
        <dt class="text-xs wrap-break-word text-base-content/65">{{ label }}</dt>
        <dd class="text-lg font-semibold wrap-break-word tabular-nums">{{ value }}</dd>
        <dd v-if="hint" class="text-xs text-base-content/65">{{ hint }}</dd>
    </div>
</template>
