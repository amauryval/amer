<script setup lang="ts">
import BeaconMark from './BeaconMark.vue'

defineProps<{ message: string }>()
</script>

<template>
    <div class="flex flex-col items-center justify-center py-12">
        <BeaconMark lit class="h-10 w-10" />
        <p class="mt-4 text-sm">{{ message }}</p>
    </div>
</template>
