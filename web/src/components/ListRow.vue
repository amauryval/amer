<script setup lang="ts">
import { onMounted, useTemplateRef, watch } from 'vue'

const props = defineProps<{ label: string; selected: boolean }>()
defineEmits<{ select: [] }>()

const row = useTemplateRef<HTMLElement>('row')

const reveal = () => {
    if (props.selected) row.value?.scrollIntoView?.({ block: 'nearest' })
}

onMounted(reveal)
watch(() => props.selected, reveal, { flush: 'post' })
</script>

<template>
    <button
        ref="row"
        type="button"
        class="flex w-full shrink-0 cursor-pointer flex-col gap-1 rounded-md border px-3 py-2.5 text-left"
        :class="
            selected
                ? 'border-primary bg-primary/12 shadow-sm'
                : 'border-base-content/10 bg-base-200/60 hover:bg-base-content/4'
        "
        :aria-current="selected || undefined"
        @click="$emit('select')"
    >
        <span class="flex w-full items-center justify-between gap-3">
            <span class="truncate text-sm font-semibold">{{ label }}</span>
            <span v-if="$slots.badges" class="flex shrink-0 gap-1.5">
                <slot name="badges" />
            </span>
        </span>
        <slot />
    </button>
</template>
