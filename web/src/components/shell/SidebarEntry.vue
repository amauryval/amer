<script setup lang="ts">
import type { Component } from 'vue'
import { RouterLink, type RouteLocationRaw } from 'vue-router'

defineProps<{
    label: string
    icon: Component
    to: RouteLocationRaw
    active: boolean
    reduced: boolean
}>()
</script>

<template>
    <RouterLink
        :to="to"
        :title="reduced ? label : undefined"
        class="flex w-full items-center gap-3 rounded-md px-3 py-2 transition-colors duration-150"
        :class="[
            active
                ? 'bg-base-content/6 text-base-content'
                : 'text-base-content/78 hover:bg-base-content/4 hover:text-base-content',
            reduced && 'sm:justify-center sm:px-0'
        ]"
    >
        <component :is="icon" class="h-4 w-4 shrink-0" aria-hidden="true" />
        <span class="truncate text-sm font-medium" :class="{ 'sm:sr-only': reduced }">{{
            label
        }}</span>
    </RouterLink>
</template>
