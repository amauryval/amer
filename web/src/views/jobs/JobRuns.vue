<script setup lang="ts">
import type { Run } from '@/api/jobs'
import { formatDate } from '@/i18n/formats'
import { t } from '@/i18n/text'
import { runDuration, STARTERS, stepText } from './jobTexts'
import RunBadge from './RunBadge.vue'

defineProps<{ name: string; runs: Run[] }>()
</script>

<template>
    <details>
        <summary class="cursor-pointer py-2 text-sm font-medium">{{ t('jobs.runs') }}</summary>
        <ul class="flex flex-col divide-y divide-base-content/10">
            <li v-for="run in runs" :key="run.id" class="flex flex-col gap-1 py-2 text-sm">
                <div class="flex flex-wrap items-center gap-x-3 gap-y-1">
                    <span>{{ formatDate(run.started_at) }}</span>
                    <span>{{ runDuration(run) }}</span>
                    <span class="text-base-content/65">{{ t(STARTERS[run.started_by]) }}</span>
                    <RunBadge :state="run.state" />
                </div>
                <p v-if="run.state !== 'done' && run.step" class="wrap-anywhere">
                    {{ t('jobs.lastStep', { step: stepText(name, run.step) }) }}
                </p>
                <pre
                    v-if="run.error"
                    class="rounded-md bg-base-200 p-2 text-xs whitespace-pre-wrap wrap-anywhere"
                    >{{ run.error }}</pre
                >
            </li>
        </ul>
    </details>
</template>
