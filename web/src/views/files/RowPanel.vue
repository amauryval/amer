<script setup lang="ts">
import { computed } from 'vue'
import { ChevronLeft, ChevronRight, RotateCw, X } from '@lucide/vue'
import type { FieldDefinition } from '@/api/schema'
import AlertMessage from '@/components/AlertMessage.vue'
import IconButton from '@/components/IconButton.vue'
import LoadingSpinner from '@/components/LoadingSpinner.vue'
import { formatNumber } from '@/i18n/formats'
import { countText, t } from '@/i18n/text'
import RecordCell from '@/views/records/RecordCell.vue'
import type { RecordColumn } from '@/views/records/recordGrid'
import { dataRows } from './dataColumns'
import { dataFailureText } from './dataFailure'
import type { PickedRows } from './usePickedRows'

// The values of the rows clicked, one at a time.
const props = defineProps<{
    fields: FieldDefinition[]
    columns: RecordColumn[]
    picked: PickedRows
}>()

const title = computed(() => {
    const rank = props.picked.current.value?.rank
    return typeof rank === 'number'
        ? t('data.map.row', { rank: formatNumber(rank) })
        : t('data.map.here')
})
const cells = computed(() => {
    const record = props.picked.current.value?.record
    return record ? dataRows(props.fields, [record])[0]?.cells : undefined
})
</script>

<template>
    <section
        class="flex max-h-[55%] shrink-0 flex-col gap-2 overflow-y-auto border-t border-(--rule) bg-base-100 p-3 md:max-h-none md:w-72 md:border-t-0 md:border-l"
        :aria-label="t('data.map.clicked')"
        @keydown.esc.stop.prevent="picked.close"
    >
        <div class="flex items-center gap-1">
            <h3 class="min-w-0 flex-1 truncate text-sm font-semibold" aria-live="polite">
                {{ title }}
            </h3>
            <template v-if="picked.total.value > 1">
                <IconButton
                    tone="plain"
                    :icon="ChevronLeft"
                    :label="t('data.map.previous')"
                    :disabled="picked.at.value === 0"
                    @click="picked.goTo(picked.at.value - 1)"
                />
                <IconButton
                    tone="plain"
                    :icon="ChevronRight"
                    :label="t('data.map.next')"
                    :disabled="picked.at.value === picked.total.value - 1"
                    @click="picked.goTo(picked.at.value + 1)"
                />
            </template>
            <IconButton tone="plain" :icon="X" :label="t('map.close')" @click="picked.close" />
        </div>
        <LoadingSpinner v-if="picked.loading.value" :message="t('common.loading')" />
        <AlertMessage
            v-else-if="picked.failure.value"
            type="error"
            :message="dataFailureText(picked.failure.value.code, picked.failure.value.params)"
        >
            <IconButton
                tone="plain"
                named
                :icon="RotateCw"
                :label="t('common.retry')"
                @click="picked.retry"
            />
        </AlertMessage>
        <dl v-else-if="cells" class="flex flex-col gap-1.5 text-sm">
            <div v-for="column in columns" :key="column.id" class="flex min-w-0 flex-col">
                <dt class="text-xs text-base-content/65" :class="{ ident: column.ident }">
                    {{ column.label }}
                </dt>
                <dd class="min-w-0">
                    <RecordCell :cell="cells[column.id] ?? { kind: 'empty' }" />
                </dd>
            </div>
        </dl>
        <p v-if="picked.unlisted.value > 0" class="text-xs text-base-content/65">
            {{ countText('map.unlisted', picked.unlisted.value) }}
        </p>
    </section>
</template>
