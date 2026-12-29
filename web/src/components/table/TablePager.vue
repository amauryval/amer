<script setup lang="ts">
import { computed } from 'vue'
import { ChevronLeft, ChevronRight } from '@lucide/vue'
import IconButton from '@/components/IconButton.vue'
import { formatNumber } from '@/i18n/formats'
import { t } from '@/i18n/text'

// Pages read one after the other: none is jumped to.
const props = defineProps<{
    index: number
    last: boolean
    busy: boolean
    pageSize: number
    // The rows of this page, and all of them when they are counted.
    shown: number
    count?: number
}>()
defineEmits<{ previous: []; next: [] }>()

const position = computed(() => {
    const from = props.index * props.pageSize + 1
    const to = from + props.shown - 1
    // A count older than the rows is not shown.
    if (props.count === undefined || props.shown === 0 || props.count < to) {
        return t('dataTable.page', { number: props.index + 1 })
    }
    return t('dataTable.range', {
        from: formatNumber(from),
        to: formatNumber(to),
        count: formatNumber(props.count)
    })
})
</script>

<template>
    <div class="flex shrink-0 items-center justify-end gap-1">
        <span class="mr-1 text-xs tabular-nums" role="status">{{ position }}</span>
        <IconButton
            tone="plain"
            :icon="ChevronLeft"
            :label="t('dataTable.previous')"
            :disabled="busy || index === 0"
            @click="$emit('previous')"
        />
        <IconButton
            tone="plain"
            :icon="ChevronRight"
            :label="t('dataTable.next')"
            :disabled="busy || last"
            @click="$emit('next')"
        />
    </div>
</template>
