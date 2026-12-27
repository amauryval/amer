<script setup lang="ts">
defineProps<{ text: string }>()
</script>

<template>
    <legend class="fieldset-legend">{{ text }}</legend>
</template>
