<script setup lang="ts">
import type { Component } from 'vue'
import { RouterLink, type RouteLocationRaw } from 'vue-router'
import ButtonFace from './ButtonFace.vue'
import { buttonClasses, type ButtonTone } from './buttonTone'

defineProps<{
    icon: Component
    label: string
    to: RouteLocationRaw
    tone: ButtonTone
    named?: boolean
}>()
</script>

<template>
    <RouterLink :class="buttonClasses(tone, named)" :to="to" :title="label" :aria-label="label">
        <ButtonFace :icon="icon" :label="label" :tone="tone" :named="named" />
    </RouterLink>
</template>
