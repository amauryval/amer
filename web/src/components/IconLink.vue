<script setup lang="ts">
import type { Component } from 'vue'
import { RouterLink, type RouteLocationRaw } from 'vue-router'

defineProps<{ icon: Component; label: string; to: RouteLocationRaw }>()
</script>

<template>
    <RouterLink class="btn btn-sm btn-square btn-ghost" :to="to" :title="label" :aria-label="label">
        <component :is="icon" class="h-4 w-4" aria-hidden="true" />
    </RouterLink>
</template>
