<script setup lang="ts">
import type { RealtimeStatus } from '@/api/status'
import StatTile from '@/components/StatTile.vue'
import { formatNumber } from '@/i18n/formats'
import { t } from '@/i18n/text'

defineProps<{ realtime: RealtimeStatus }>()
</script>

<template>
    <section aria-labelledby="realtime-title" class="space-y-3">
        <h2 id="realtime-title" class="eyebrow">{{ t('realtime.title') }}</h2>
        <dl class="grid grid-cols-2 gap-2 lg:grid-cols-3">
            <StatTile
                :label="t('realtime.connections')"
                :value="formatNumber(realtime.connections)"
            />
        </dl>
    </section>
</template>
