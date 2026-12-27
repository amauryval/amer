<script setup lang="ts">
defineProps<{ errors: string[] }>()
</script>

<template>
    <p v-for="(error, position) in errors" :key="position" class="text-xs text-error" role="alert">
        {{ error }}
    </p>
</template>
