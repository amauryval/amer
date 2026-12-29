<script setup lang="ts">
import type { Component } from 'vue'

defineProps<{ icon: Component; label: string; named?: boolean }>()
</script>

<template>
    <component :is="icon" class="h-4 w-4 shrink-0" aria-hidden="true" />
    <span v-if="named" class="truncate">{{ label }}</span>
</template>
