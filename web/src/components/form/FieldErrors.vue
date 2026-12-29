<script setup lang="ts">
defineProps<{ errors: string[]; id?: string }>()
</script>

<template>
    <div v-if="errors.length > 0" :id="id">
        <p
            v-for="(error, position) in errors"
            :key="position"
            class="text-xs text-error"
            role="alert"
        >
            {{ error }}
        </p>
    </div>
</template>
