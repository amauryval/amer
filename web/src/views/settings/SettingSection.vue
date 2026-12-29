<script setup lang="ts">
defineProps<{ title: string }>()
</script>

<template>
    <section class="grid gap-3 p-4 sm:grid-cols-[9rem_minmax(0,1fr)] sm:gap-6 sm:p-5">
        <h3 class="eyebrow sm:pt-2">{{ title }}</h3>
        <div class="flex min-w-0 flex-col gap-3">
            <slot />
        </div>
    </section>
</template>
