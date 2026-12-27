<script setup lang="ts">
withDefaults(defineProps<{ label: string; disabled?: boolean }>(), { disabled: false })

const value = defineModel<boolean>({ required: true })
</script>

<template>
    <label class="label cursor-pointer text-sm text-base-content">
        <input
            v-model="value"
            type="checkbox"
            role="switch"
            class="toggle toggle-sm"
            :disabled="disabled"
            :aria-label="label"
        />
        {{ label }}
    </label>
</template>
