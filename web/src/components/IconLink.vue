<script setup lang="ts">
import type { Component } from 'vue'
import { RouterLink, type RouteLocationRaw } from 'vue-router'
import { TONE_CLASSES, type ButtonTone } from './buttonTone'

defineProps<{ icon: Component; label: string; to: RouteLocationRaw; tone: ButtonTone }>()
</script>

<template>
    <RouterLink
        class="btn btn-sm btn-square"
        :class="TONE_CLASSES[tone]"
        :to="to"
        :title="label"
        :aria-label="label"
    >
        <component :is="icon" class="h-4 w-4" aria-hidden="true" />
    </RouterLink>
</template>
