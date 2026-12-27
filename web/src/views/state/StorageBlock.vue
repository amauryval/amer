<script setup lang="ts">
import { computed } from 'vue'
import type { StorageStatus } from '@/api/status'
import StatTile from '@/components/StatTile.vue'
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
</script>

<template>
    <section aria-labelledby="storage-title" class="space-y-3">
        <h2 id="storage-title" class="eyebrow">{{ t('storage.title') }}</h2>
        <dl class="grid grid-cols-2 gap-2 lg:grid-cols-3">
            <StatTile :label="t('storage.database')" :value="formatSize(storage.database_bytes)" />
            <StatTile
                :label="t('storage.wal')"
                :value="formatSize(storage.wal_bytes)"
                :hint="t('storage.walHint')"
            />
            <StatTile
                :label="t('storage.writes')"
                :value="formatNumber(storage.writes)"
                :hint="t('storage.writesHint')"
            />
            <StatTile
                :label="t('storage.groupSize')"
                :value="commits.groupSize"
                :hint="t('storage.groupSizeHint')"
            />
            <StatTile
                :label="t('storage.median')"
                :value="commits.median"
                :hint="t('storage.medianHint')"
            />
            <StatTile :label="t('storage.p99')" :value="commits.p99" :hint="t('storage.p99Hint')" />
        </dl>
    </section>
</template>
