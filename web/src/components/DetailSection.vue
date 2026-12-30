<script setup lang="ts">
defineProps<{ title: string }>()
</script>

<template>
    <section
        class="flex min-w-0 flex-col gap-3 border-t border-(--rule) pt-4 first:border-t-0 first:pt-0"
    >
        <div class="flex items-center gap-1">
            <h3 class="text-base font-semibold">{{ title }}</h3>
            <slot name="help" />
        </div>
        <slot />
    </section>
</template>
