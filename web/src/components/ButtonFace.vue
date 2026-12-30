<script setup lang="ts">
import type { Component } from 'vue'
import type { ButtonTone } from './buttonTone'
import { actionHue } from './iconHues'

defineProps<{ icon: Component; label: string; tone: ButtonTone; named?: boolean }>()
</script>

<template>
    <!-- On a coloured button the icon keeps the button's colour. -->
    <component
        :is="icon"
        class="h-4.5 w-4.5 shrink-0"
        :class="tone === 'plain' && actionHue(icon)"
        aria-hidden="true"
    />
    <span v-if="named" class="truncate">{{ label }}</span>
</template>
