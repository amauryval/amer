<script setup lang="ts">
import { onMounted, useTemplateRef, watch } from 'vue'

const props = defineProps<{ label: string; selected: boolean; ident?: boolean }>()
defineEmits<{ select: [] }>()

const row = useTemplateRef<HTMLElement>('row')

const reveal = () => {
    if (props.selected) row.value?.scrollIntoView?.({ block: 'nearest' })
}

onMounted(reveal)
watch(() => props.selected, reveal, { flush: 'post' })
</script>

<template>
    <!-- The actions stand beside the button: a button holds none. -->
    <div class="relative shrink-0">
        <button
            ref="row"
            type="button"
            class="relative flex w-full cursor-pointer flex-col gap-1 rounded-field border px-3 py-2 text-left"
            :class="[
                $slots.actions && 'pr-13',
                selected
                    ? 'border-(--edge) bg-base-100 before:absolute before:inset-y-1 before:left-0 before:w-[3px] before:rounded-full before:bg-mark'
                    : 'border-(--rule) bg-base-100/60 hover:border-(--edge) hover:bg-base-100'
            ]"
            :aria-current="selected || undefined"
            @click="$emit('select')"
        >
            <span class="flex w-full items-center justify-between gap-3">
                <span class="flex min-w-0 items-center gap-2">
                    <slot name="lead" />
                    <span class="truncate text-sm font-semibold" :class="{ ident }">{{
                        label
                    }}</span>
                </span>
                <span v-if="$slots.badges" class="flex shrink-0 gap-1.5">
                    <slot name="badges" />
                </span>
            </span>
            <slot />
        </button>
        <div v-if="$slots.actions" class="absolute inset-y-0 right-1 flex items-center">
            <slot name="actions" />
        </div>
    </div>
</template>
