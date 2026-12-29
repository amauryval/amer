<script setup lang="ts">
withDefaults(defineProps<{ label: string; disabled?: boolean; name?: string }>(), {
    disabled: false,
    name: undefined
})

const value = defineModel<boolean>({ required: true })
</script>

<template>
    <label
        class="label cursor-pointer text-[0.8125rem] font-medium text-base-content pointer-coarse:min-h-11"
    >
        <input
            v-model="value"
            type="checkbox"
            role="switch"
            class="toggle toggle-sm"
            :disabled="disabled"
            :aria-label="name ?? label"
        />
        {{ label }}
    </label>
</template>
