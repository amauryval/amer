<script setup lang="ts">
import type { Run } from '@/api/jobs'
import { formatNumber } from '@/i18n/formats'
import { t } from '@/i18n/text'

defineProps<{ name: string; run: Run }>()
</script>

<template>
    <div class="flex flex-col gap-1 text-sm">
        <p v-if="run.step" class="wrap-anywhere">{{ run.step }}</p>
        <template v-if="run.total > 0">
            <progress
                class="progress progress-primary w-full"
                :value="run.done"
                :max="run.total"
                :aria-label="t('jobs.progressOf', { name })"
            />
            <p>
                {{
                    t('jobs.progress', {
                        done: formatNumber(run.done),
                        total: formatNumber(run.total)
                    })
                }}
            </p>
        </template>
        <p v-else-if="run.done > 0">{{ formatNumber(run.done) }}</p>
    </div>
</template>
