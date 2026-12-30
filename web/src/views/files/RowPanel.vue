<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { ChevronLeft, ChevronRight, X } from '@lucide/vue'
import IconButton from '@/components/IconButton.vue'
import { formatNumber } from '@/i18n/formats'
import { t } from '@/i18n/text'
import RecordCell from '@/views/records/RecordCell.vue'
import type { RecordColumn } from '@/views/records/recordGrid'
import type { DataRow } from './dataColumns'

// The values of the rows clicked, one at a time.
const props = defineProps<{ columns: RecordColumn[]; rows: DataRow[] }>()
const emit = defineEmits<{ close: [] }>()

const at = ref(0)
watch(
    () => props.rows.map(({ id }) => id).join(),
    () => (at.value = 0)
)
const row = computed(() => props.rows[at.value])
</script>

<template>
    <section
        v-if="row"
        class="flex max-h-[55%] shrink-0 flex-col gap-2 overflow-y-auto border-t border-(--rule) bg-base-100 p-3 md:max-h-none md:w-72 md:border-t-0 md:border-l"
        :aria-label="t('data.map.clicked')"
        @keydown.esc.stop.prevent="emit('close')"
    >
        <div class="flex items-center gap-1">
            <h3 class="min-w-0 flex-1 truncate text-sm font-semibold" aria-live="polite">
                {{ t('data.map.row', { rank: formatNumber(Number(row.id) + 1) }) }}
            </h3>
            <template v-if="rows.length > 1">
                <IconButton
                    tone="plain"
                    :icon="ChevronLeft"
                    :label="t('data.map.previous')"
                    :disabled="at === 0"
                    @click="at--"
                />
                <IconButton
                    tone="plain"
                    :icon="ChevronRight"
                    :label="t('data.map.next')"
                    :disabled="at === rows.length - 1"
                    @click="at++"
                />
            </template>
            <IconButton tone="plain" :icon="X" :label="t('map.close')" @click="emit('close')" />
        </div>
        <dl class="flex flex-col gap-1.5 text-sm">
            <div v-for="column in columns" :key="column.id" class="flex min-w-0 flex-col">
                <dt class="text-xs text-base-content/65" :class="{ ident: column.ident }">
                    {{ column.label }}
                </dt>
                <dd class="min-w-0">
                    <RecordCell :cell="row.cells[column.id] ?? { kind: 'empty' }" />
                </dd>
            </div>
        </dl>
    </section>
</template>
