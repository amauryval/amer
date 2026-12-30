<script setup lang="ts">
import type { Component } from 'vue'
import { RouterLink, type RouteLocationRaw } from 'vue-router'

defineProps<{
    label: string
    icon: Component
    hue: string
    to: RouteLocationRaw
    active: boolean
    reduced: boolean
}>()
</script>

<template>
    <RouterLink
        :to="to"
        :title="reduced ? label : undefined"
        class="relative flex min-h-9 w-full items-center gap-3 rounded-field px-3 transition-colors duration-150 pointer-coarse:min-h-11"
        :class="[
            active
                ? 'bg-night-raised text-night-content before:absolute before:inset-y-1.5 before:left-0 before:w-[3px] before:rounded-full before:bg-beacon'
                : 'text-night-muted hover:bg-night-raised hover:text-night-content',
            reduced && 'sm:justify-center sm:px-0'
        ]"
    >
        <component
            :is="icon"
            class="h-4.5 w-4.5 shrink-0"
            :class="active ? 'text-beacon' : hue"
            aria-hidden="true"
        />
        <span class="truncate text-sm font-medium" :class="{ 'sm:sr-only': reduced }">{{
            label
        }}</span>
    </RouterLink>
</template>
