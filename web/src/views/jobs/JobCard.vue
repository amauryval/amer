<script setup lang="ts">
import { computed } from 'vue'
import { Archive, Play } from '@lucide/vue'
import { RESTORE_JOB } from '@/api/archives'
import type { Job } from '@/api/jobs'
import { TABLE_JOB } from '@/api/tableCopy'
import AlertMessage from '@/components/AlertMessage.vue'
import IconButton from '@/components/IconButton.vue'
import IconLink from '@/components/IconLink.vue'
import { formatDate } from '@/i18n/formats'
import { errorText, t } from '@/i18n/text'
import JobProgress from './JobProgress.vue'
import JobRunDetails from './JobRunDetails.vue'
import JobRuns from './JobRuns.vue'
import JobStop from './JobStop.vue'
import { isAmerJob, isArchiveWork, jobTitle, scheduleText } from './jobTexts'
import RunBadge from './RunBadge.vue'
import { useJobControl } from './useJobControl'

const props = defineProps<{ job: Job }>()
const emit = defineEmits<{ asked: [] }>()

const { busy, failure, start, stop } = useJobControl(() => emit('asked'))
const latest = computed(() => props.job.running ?? props.job.runs[0])
</script>

<template>
    <article
        class="panel rounded-box border-l-3"
        :class="{
            'border-l-info': job.running,
            'border-l-error': latest?.state === 'failed'
        }"
    >
        <div class="flex flex-col gap-3 px-4 pt-3 sm:px-5">
            <div class="flex items-start gap-3">
                <div class="flex min-w-0 flex-1 flex-col gap-1">
                    <div class="flex flex-wrap items-center gap-2">
                        <h2
                            class="text-base font-semibold wrap-anywhere"
                            :class="{ ident: !isAmerJob(job.name) }"
                        >
                            {{ jobTitle(job.name) }}
                        </h2>
                        <RunBadge v-if="latest" :state="latest.state" />
                    </div>
                    <p class="flex flex-wrap gap-x-5 gap-y-1 text-sm text-base-content/65">
                        <span v-if="job.name !== RESTORE_JOB && job.name !== TABLE_JOB">{{
                            scheduleText(job.schedule)
                        }}</span>
                        <span v-if="job.next_at" class="whitespace-nowrap text-base-content">{{
                            t('jobs.next', { time: formatDate(job.next_at) })
                        }}</span>
                    </p>
                </div>
                <IconLink
                    v-if="isArchiveWork(job.name)"
                    tone="plain"
                    :icon="Archive"
                    :label="t('jobs.toArchives')"
                    :to="{ name: 'archives' }"
                />
                <IconButton
                    v-if="!job.running && !isAmerJob(job.name)"
                    tone="plain"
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
            <p v-if="job.running?.summary" class="text-sm whitespace-pre-wrap wrap-anywhere">
                {{ job.running.summary }}
            </p>
            <JobRunDetails v-else-if="latest && !job.running" :name="job.name" :run="latest" />
        </div>
        <JobRuns v-if="job.runs.length > 0" :name="job.name" :runs="job.runs" />
        <p v-else-if="!job.running" class="px-4 pt-2 pb-3 text-sm text-base-content/65 sm:px-5">
            {{ t('jobs.never') }}
        </p>
        <div v-else class="pb-3" />
    </article>
</template>
