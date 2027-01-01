<script setup lang="ts" generic="T extends { id: string }">
import { computed, onMounted, onUnmounted, ref, useTemplateRef, watch } from 'vue'
import { ArrowDown, ArrowUp } from '@lucide/vue'
import ColumnResizer from './ColumnResizer.vue'
import { useStoredMap } from './storedMap'
import type { ColumnPickerState, DataColumn, Sorted } from './types'
import { useColumnWidths } from './useColumnWidths'

// A table sorted and paged by who gives its rows. The first column is always shown and stays in
// sight. The keys are read once: another table of rows is another component.
const props = defineProps<{
    rows: T[]
    columns: DataColumn[]
    sizingKey: string
    visibilityKey: string
    sorted?: Sorted
    busy?: boolean
    // Its rows open nothing.
    still?: boolean
}>()
const emit = defineEmits<{ sort: [id: string]; open: [row: T] }>()
defineSlots<{
    [key: `cell-${string}`]: (props: { row: T }) => unknown
    [key: `head-${string}`]: () => unknown
    // A control of a column, beside its title.
    [key: `tool-${string}`]: () => unknown
}>()

const { widthOf, resize, reset, resetAll } = useColumnWidths(props.sizingKey)
const hidden = useStoredMap(props.visibilityKey, (value) => value === true)

const shown = computed(() =>
    props.columns.filter(({ id }, position) => position === 0 || !hidden.get(id))
)
const sized = computed(() =>
    shown.value.map((column) => ({ ...column, width: widthOf(column.id, column.size) }))
)
const total = computed(() => sized.value.reduce((sum, { width }) => sum + width, 0))

const directionOf = (id: string) => (props.sorted?.id === id ? props.sorted.direction : undefined)

const picker = computed<ColumnPickerState>(() => ({
    columns: props.columns.slice(1).map(({ id, label }) => ({ id, label })),
    shown: shown.value.slice(1).map(({ id }) => id),
    toggle: (id) => (hidden.get(id) ? hidden.remove(id) : hidden.set(id, true)),
    reset: () => {
        hidden.clear()
        resetAll()
    }
}))

const scrolled = ref(false)
const moreColumns = ref(false)
const viewport = useTemplateRef<HTMLElement>('viewport')
const onScroll = () => {
    const grid = viewport.value
    if (!grid) return
    const { scrollLeft, scrollWidth, clientWidth } = grid
    scrolled.value = scrollLeft > 0
    moreColumns.value = scrollWidth - clientWidth - scrollLeft > 1
}
let observer: ResizeObserver | undefined
onMounted(() => {
    onScroll()
    if (!viewport.value || typeof ResizeObserver === 'undefined') return
    observer = new ResizeObserver(onScroll)
    observer.observe(viewport.value)
})
onUnmounted(() => observer?.disconnect())
watch(total, onScroll, { flush: 'post' })

// A click made to select a text opens nothing.
const openRow = (row: T) => {
    if (!props.still && !window.getSelection()?.toString()) emit('open', row)
}

const EDGE = 'shadow-[1px_0_0_var(--rule),8px_0_10px_-8px_rgb(0_0_0/0.45)]'

defineExpose({ picker })
</script>

<template>
    <div class="relative flex min-h-48 min-w-0 flex-1 flex-col">
        <div
            ref="viewport"
            class="relative min-h-48 flex-1 overflow-auto overscroll-x-contain rounded-field border border-(--rule)"
            :aria-busy="busy"
            @scroll.passive="onScroll"
        >
            <table
                class="table-fixed border-separate border-spacing-0 text-left transition-opacity"
                :class="{ 'opacity-50': busy }"
                :style="{ width: `max(100%, ${total}px)` }"
            >
                <colgroup>
                    <col
                        v-for="column in sized"
                        :key="column.id"
                        :style="{ width: `${column.width}px` }"
                    />
                    <col />
                </colgroup>
                <thead class="text-xs text-base-content/75">
                    <tr class="*:sticky *:top-0 *:border-b *:border-(--rule) *:bg-base-200">
                        <th
                            v-for="(column, position) in sized"
                            :key="column.id"
                            scope="col"
                            :aria-sort="directionOf(column.id)"
                            class="px-3 font-medium whitespace-nowrap"
                            :class="position === 0 ? ['left-0 z-20', scrolled ? EDGE : ''] : 'z-10'"
                        >
                            <div class="flex min-w-0 items-center gap-1">
                                <component
                                    :is="column.sortable ? 'button' : 'span'"
                                    :type="column.sortable ? 'button' : undefined"
                                    class="group/sort flex min-h-9 w-full flex-1 min-w-0 items-center gap-1.5 overflow-hidden pointer-coarse:min-h-11"
                                    :class="{
                                        'cursor-pointer hover:text-mark': column.sortable,
                                        'flex-row-reverse': column.numeric
                                    }"
                                    :title="column.label"
                                    @click="column.sortable && emit('sort', column.id)"
                                >
                                    <slot :name="`head-${column.id}`">
                                        <span class="truncate">{{ column.label }}</span>
                                    </slot>
                                    <component
                                        :is="
                                            directionOf(column.id) === 'descending'
                                                ? ArrowDown
                                                : ArrowUp
                                        "
                                        v-if="column.sortable"
                                        class="h-3.5 w-3.5 shrink-0"
                                        :class="
                                            directionOf(column.id)
                                                ? 'text-mark'
                                                : 'opacity-0 group-hover/sort:opacity-50 group-focus-visible/sort:opacity-50'
                                        "
                                        aria-hidden="true"
                                    />
                                </component>
                                <slot :name="`tool-${column.id}`" />
                            </div>
                            <ColumnResizer
                                :width="column.width"
                                :column="column.label"
                                @resize="resize(column.id, $event)"
                                @reset="reset(column.id)"
                            />
                        </th>
                        <td aria-hidden="true" />
                    </tr>
                </thead>
                <tbody>
                    <tr
                        v-for="row in rows"
                        :key="row.id"
                        class="group *:border-b *:border-(--rule) *:bg-base-100 last:*:border-b-0 hover:*:bg-base-200"
                        :class="{ 'cursor-pointer': !still }"
                        @click="openRow(row)"
                    >
                        <template v-for="(column, position) in sized" :key="column.id">
                            <th
                                v-if="position === 0"
                                scope="row"
                                class="sticky left-0 z-1 overflow-hidden px-3 font-medium"
                                :class="scrolled ? EDGE : ''"
                            >
                                <slot :name="`cell-${column.id}`" :row="row" />
                            </th>
                            <td
                                v-else
                                class="overflow-hidden px-3 py-1"
                                :class="{ 'text-right': column.numeric }"
                            >
                                <slot :name="`cell-${column.id}`" :row="row" />
                            </td>
                        </template>
                        <td aria-hidden="true" />
                    </tr>
                </tbody>
            </table>
        </div>
        <div
            v-if="moreColumns"
            aria-hidden="true"
            class="pointer-events-none absolute inset-y-px right-px z-30 w-3 rounded-r-field bg-linear-to-l from-base-content/30"
        />
    </div>
</template>
