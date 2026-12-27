<script setup lang="ts">
defineProps<{
    title: string
    message: string
}>()
</script>

<template>
    <div class="rounded-lg border border-dashed border-base-content/14 bg-base-200/40">
        <div class="flex flex-col items-center gap-2 px-6 py-10 text-center">
            <h3 class="text-base font-semibold">{{ title }}</h3>
            <p class="max-w-md text-sm text-base-content/65">{{ message }}</p>
        </div>
    </div>
</template>
