<script setup lang="ts">
import type { Component } from 'vue'
import { TONE_CLASSES, type ButtonTone } from './buttonTone'

defineProps<{ icon: Component; label: string; tone: ButtonTone }>()
</script>

<template>
    <button
        type="button"
        class="btn btn-sm btn-square"
        :class="TONE_CLASSES[tone]"
        :title="label"
        :aria-label="label"
    >
        <component :is="icon" class="h-4 w-4" aria-hidden="true" />
    </button>
</template>
