<script setup lang="ts">
import { computed } from 'vue'
import { Archive, Play } from '@lucide/vue'
import { RESTORE_JOB } from '@/api/archives'
import type { Job } from '@/api/jobs'
import AlertMessage from '@/components/AlertMessage.vue'
import IconButton from '@/components/IconButton.vue'
import IconLink from '@/components/IconLink.vue'
import { formatDate } from '@/i18n/formats'
import { errorText, t } from '@/i18n/text'
import JobProgress from './JobProgress.vue'
import JobRuns from './JobRuns.vue'
import JobStop from './JobStop.vue'
import { isArchiveWork, jobTitle, scheduleText } from './jobTexts'
import RunBadge from './RunBadge.vue'
import { useJobControl } from './useJobControl'

const props = defineProps<{ job: Job }>()
const emit = defineEmits<{ asked: [] }>()

const { busy, failure, start, stop } = useJobControl(() => emit('asked'))
const latest = computed(() => props.job.running ?? props.job.runs[0])
</script>

<template>
    <article class="glass-panel flex flex-col gap-3 rounded-lg border p-4">
        <div class="flex items-start gap-3">
            <div class="flex min-w-0 flex-1 flex-col gap-1">
                <div class="flex flex-wrap items-center gap-2">
                    <h2 class="font-semibold wrap-anywhere">{{ jobTitle(job.name) }}</h2>
                    <RunBadge v-if="latest" :state="latest.state" />
                </div>
                <p v-if="job.name !== RESTORE_JOB" class="text-sm text-base-content/65">
                    {{ scheduleText(job.schedule) }}
                </p>
                <p v-if="job.next_at" class="text-sm text-base-content/65">
                    {{ t('jobs.next', { time: formatDate(job.next_at) }) }}
                </p>
            </div>
            <IconLink
                v-if="isArchiveWork(job.name)"
                tone="open"
                :icon="Archive"
                :label="t('jobs.toArchives')"
                :to="{ name: 'archives' }"
            />
            <IconButton
                v-if="!job.running && !isArchiveWork(job.name)"
                tone="create"
                :icon="Play"
                :label="t('jobs.start', { name: job.name })"
                :disabled="busy"
                @click="start(job.name)"
            />
            <JobStop
                v-if="job.running"
                :name="job.name"
                :canceling="job.running.canceling"
                :busy="busy"
                @stop="stop(job.name)"
            />
        </div>
        <AlertMessage
            v-if="failure"
            type="error"
            :message="errorText(failure.code, failure.params)"
        />
        <JobProgress v-if="job.running" :name="job.name" :run="job.running" />
        <JobRuns v-if="job.runs.length > 0" :name="job.name" :runs="job.runs" />
        <p v-else-if="!job.running" class="text-sm text-base-content/65">{{ t('jobs.never') }}</p>
    </article>
</template>
