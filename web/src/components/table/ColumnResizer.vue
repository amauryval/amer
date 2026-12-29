<script setup lang="ts">
import { ref } from 'vue'
import { t } from '@/i18n/text'
import { MIN_WIDTH } from './useColumnWidths'

const STEP = 16

const props = defineProps<{ width: number; column: string }>()
const emit = defineEmits<{ resize: [width: number]; reset: [] }>()

// Where the pointer took the edge, and how wide the column was then.
const start = ref<{ x: number; width: number } | null>(null)

const take = (event: PointerEvent) => {
    if (event.button !== 0) return
    event.preventDefault()
    if (event.target instanceof Element) event.target.setPointerCapture?.(event.pointerId)
    start.value = { x: event.clientX, width: props.width }
}

const drag = (event: PointerEvent) => {
    if (start.value) emit('resize', start.value.width + event.clientX - start.value.x)
}

const drop = () => (start.value = null)

const onKey = (event: KeyboardEvent) => {
    if (event.key === 'ArrowLeft') emit('resize', props.width - STEP)
    else if (event.key === 'ArrowRight') emit('resize', props.width + STEP)
    else if (event.key === 'Enter') emit('reset')
    else return
    event.preventDefault()
}
</script>

<template>
    <span
        class="group/edge absolute inset-y-0 right-0 flex w-2.5 cursor-col-resize touch-none justify-end select-none pointer-coarse:w-5"
        role="separator"
        tabindex="0"
        aria-orientation="vertical"
        :aria-label="t('dataTable.resize', { name: column })"
        :aria-valuenow="width"
        :aria-valuemin="MIN_WIDTH"
        :title="t('dataTable.resizeHint')"
        @pointerdown="take"
        @pointermove="drag"
        @pointerup="drop"
        @pointercancel="drop"
        @dblclick="emit('reset')"
        @keydown="onKey"
    >
        <span
            class="my-2 w-px bg-(--edge) opacity-40 group-hover/edge:w-0.5 group-hover/edge:bg-mark group-hover/edge:opacity-100 group-focus-visible/edge:w-0.5 group-focus-visible/edge:bg-mark group-focus-visible/edge:opacity-100"
            :class="{ 'w-0.5 bg-mark! opacity-100!': start }"
            aria-hidden="true"
        />
    </span>
</template>
