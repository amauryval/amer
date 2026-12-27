<script setup lang="ts">
import FieldErrors from './FieldErrors.vue'

withDefaults(defineProps<{ label: string; errors?: string[] }>(), { errors: () => [] })

const value = defineModel<boolean>({ required: true })
</script>

<template>
    <div class="flex flex-col gap-1">
        <label class="label cursor-pointer text-sm text-base-content">
            <input v-model="value" type="checkbox" class="checkbox checkbox-sm" />
            {{ label }}
        </label>
        <FieldErrors :errors="errors" />
    </div>
</template>
