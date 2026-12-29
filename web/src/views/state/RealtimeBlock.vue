<script setup lang="ts">
import type { RealtimeStatus } from '@/api/status'
import { formatNumber } from '@/i18n/formats'
import { t } from '@/i18n/text'

defineProps<{ realtime: RealtimeStatus }>()
</script>

<template>
    <section aria-labelledby="realtime-title" class="flex flex-col gap-2">
        <h2 id="realtime-title" class="eyebrow">{{ t('realtime.title') }}</h2>
        <dl class="panel flex flex-col gap-1 rounded-box px-4 py-4 sm:px-5">
            <dt class="font-medium">{{ t('realtime.connections') }}</dt>
            <dd class="text-4xl font-semibold tracking-tight tabular-nums">
                {{ formatNumber(realtime.connections) }}
            </dd>
        </dl>
    </section>
</template>
