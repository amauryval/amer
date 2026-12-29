<script setup lang="ts">
defineProps<{ text: string }>()
</script>

<template>
    <legend class="fieldset-legend text-[0.8125rem] font-medium">{{ text }}</legend>
</template>
