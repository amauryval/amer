<script setup lang="ts">
defineProps<{ message: string }>()
</script>

<template>
    <div class="flex flex-col items-center justify-center py-12">
        <span class="loading loading-spinner loading-lg" aria-hidden="true" />
        <p class="mt-4 text-sm">{{ message }}</p>
    </div>
</template>
