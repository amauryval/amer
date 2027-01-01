<script setup lang="ts">
import BeaconMark from './BeaconMark.vue'

defineProps<{
    heading?: 'h2' | 'h3'
    title: string
    message: string
}>()
</script>

<template>
    <div class="flex flex-col items-center gap-2 px-6 py-10 text-center">
        <BeaconMark class="h-12 w-12 text-base-content/15 [&_circle]:opacity-40" />
        <component :is="heading ?? 'h3'" class="text-base font-semibold">{{ title }}</component>
        <p class="max-w-md text-sm text-base-content/65">{{ message }}</p>
        <div v-if="$slots.default" class="mt-2 flex max-w-full flex-wrap justify-center gap-2">
            <slot />
        </div>
    </div>
</template>
