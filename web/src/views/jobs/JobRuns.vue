<script setup lang="ts">
import type { Run } from '@/api/jobs'
import { formatDate } from '@/i18n/formats'
import { t } from '@/i18n/text'
import { runDuration, STARTERS } from './jobTexts'
import JobRunDetails from './JobRunDetails.vue'
import RunBadge from './RunBadge.vue'

defineProps<{ name: string; runs: Run[] }>()
</script>

<template>
    <details class="mt-2 border-t border-(--rule)">
        <summary
            class="min-h-11 cursor-pointer px-4 py-3 text-sm font-medium hover:bg-base-content/4 sm:px-5"
        >
            {{ t('jobs.runs') }}
        </summary>
        <ul class="divide-y divide-(--rule) border-t border-(--rule)">
            <li
                v-for="run in runs"
                :key="run.id"
                class="flex flex-col gap-1 px-4 py-2 text-sm sm:px-5"
            >
                <div class="flex flex-wrap items-center gap-x-4 gap-y-1">
                    <span class="whitespace-nowrap tabular-nums sm:w-36">{{
                        formatDate(run.started_at)
                    }}</span>
                    <span class="whitespace-nowrap tabular-nums sm:w-24">{{
                        runDuration(run)
                    }}</span>
                    <span class="text-base-content/65 sm:flex-1">{{
                        t(STARTERS[run.started_by])
                    }}</span>
                    <RunBadge :state="run.state" />
                </div>
                <JobRunDetails :name="name" :run="run" />
            </li>
        </ul>
    </details>
</template>
