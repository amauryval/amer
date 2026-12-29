<script setup lang="ts">
import FieldErrors from './FieldErrors.vue'

withDefaults(
    defineProps<{ label: string; errors?: string[]; labelClass?: string; disabled?: boolean }>(),
    { errors: () => [], labelClass: undefined }
)

const value = defineModel<boolean>({ required: true })
</script>

<template>
    <div class="flex flex-col gap-1">
        <label
            class="label cursor-pointer text-[0.8125rem] font-medium text-base-content has-disabled:cursor-default has-disabled:text-base-content/50 pointer-coarse:min-h-11"
        >
            <input
                v-model="value"
                type="checkbox"
                class="checkbox checkbox-sm"
                :disabled="disabled"
            />
            <span :class="labelClass">{{ label }}</span>
        </label>
        <FieldErrors :errors="errors" />
    </div>
</template>
