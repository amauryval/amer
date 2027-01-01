<script setup lang="ts">
import { computed } from 'vue'
import { RESTORE_JOB } from '@/api/archives'
import { TABLE_JOB } from '@/api/tableCopy'
import EmptyState from '@/components/EmptyState.vue'
import PolledPage from '@/components/PolledPage.vue'
import { t } from '@/i18n/text'
import JobCard from './JobCard.vue'
import { useJobs } from './useJobs'

const { jobs, errorCode, readAt, read, readAfresh } = useJobs()

// A restore or a copy is shown only once one was asked.
const ASKED_ONLY = [RESTORE_JOB, TABLE_JOB]
const shown = computed(() =>
    jobs.value?.filter(
        (job) => !ASKED_ONLY.includes(job.name) || job.running || job.runs.length > 0
    )
)
</script>

<template>
    <PolledPage :read-at="readAt" :error-code="errorCode" @retry="read">
        <template v-if="shown">
            <EmptyState
                heading="h2"
                v-if="shown.length === 0"
                :title="t('jobs.empty')"
                :message="t('jobs.emptyHint')"
            />
            <JobCard v-for="job in shown" :key="job.name" :job="job" @asked="readAfresh" />
        </template>
    </PolledPage>
</template>
