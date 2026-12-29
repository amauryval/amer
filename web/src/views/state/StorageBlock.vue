<script setup lang="ts">
import { computed } from 'vue'
import type { StorageStatus } from '@/api/status'
import { formatDuration, formatNumber, formatSize } from '@/i18n/formats'
import { t } from '@/i18n/text'

const props = defineProps<{ storage: StorageStatus }>()

// With no commit yet there is nothing to average nor to time.
const commits = computed(() => {
    const { groups, mean_group_size, commit_median_ms, commit_p99_ms } = props.storage
    if (groups === 0) return { groupSize: '—', median: '—', p99: '—' }
    return {
        groupSize: formatNumber(mean_group_size, 'decimal'),
        median: formatDuration(commit_median_ms),
        p99: formatDuration(commit_p99_ms)
    }
})
const readouts = computed(() => [
    {
        label: t('storage.wal'),
        value: formatSize(props.storage.wal_bytes),
        hint: t('storage.walHint')
    },
    {
        label: t('storage.writes'),
        value: formatNumber(props.storage.writes),
        hint: t('storage.writesHint')
    },
    {
        label: t('storage.groupSize'),
        value: commits.value.groupSize,
        hint: t('storage.groupSizeHint')
    },
    { label: t('storage.median'), value: commits.value.median, hint: t('storage.medianHint') },
    { label: t('storage.p99'), value: commits.value.p99, hint: t('storage.p99Hint') }
])
</script>

<template>
    <section aria-labelledby="storage-title" class="flex flex-col gap-2">
        <h2 id="storage-title" class="eyebrow">{{ t('storage.title') }}</h2>
        <dl class="panel flex-1 rounded-box px-4 sm:px-5">
            <div class="flex flex-wrap items-baseline justify-between gap-x-4 py-4">
                <dt class="font-medium">{{ t('storage.database') }}</dt>
                <dd class="text-4xl font-semibold tracking-tight whitespace-nowrap tabular-nums">
                    {{ formatSize(storage.database_bytes) }}
                </dd>
            </div>
            <div
                v-for="readout in readouts"
                :key="readout.label"
                class="grid grid-cols-[1fr_auto] items-baseline gap-x-4 border-t border-(--rule) py-2.5"
            >
                <dt class="min-w-0">{{ readout.label }}</dt>
                <dd
                    class="row-span-2 self-center text-lg font-semibold whitespace-nowrap tabular-nums"
                >
                    {{ readout.value }}
                </dd>
                <dd class="min-w-0 text-xs text-base-content/65">{{ readout.hint }}</dd>
            </div>
        </dl>
    </section>
</template>
