<script setup lang="ts">
import { TriangleAlert } from '@lucide/vue'
import { t } from '@/i18n/text'
import type { Warning } from './apiTree'

// What asks for attention, said where it is.
defineProps<{ warning: Warning }>()
</script>

<template>
    <span class="inline-flex items-center gap-1 text-xs font-medium">
        <TriangleAlert class="h-4 w-4 shrink-0 text-warning" aria-hidden="true" />
        {{ t(`apis.tree.warning.${warning}`) }}
    </span>
</template>
