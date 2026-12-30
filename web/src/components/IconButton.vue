<script setup lang="ts">
import type { Component } from 'vue'
import ButtonFace from './ButtonFace.vue'
import { buttonClasses, type ButtonTone } from './buttonTone'

defineProps<{ icon: Component; label: string; tone: ButtonTone; named?: boolean }>()
</script>

<template>
    <button type="button" :class="buttonClasses(tone, named)" :title="label" :aria-label="label">
        <ButtonFace :icon="icon" :label="label" :tone="tone" :named="named" />
    </button>
</template>
