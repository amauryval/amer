<script setup lang="ts">
import { computed } from 'vue'
import { RESTORE_JOB } from '@/api/archives'
import EmptyState from '@/components/EmptyState.vue'
import PolledPage from '@/components/PolledPage.vue'
import { t } from '@/i18n/text'
import JobCard from './JobCard.vue'
import { useJobs } from './useJobs'

const { jobs, errorCode, readAt, read, readAfresh } = useJobs()

// A restore is shown only once one was asked.
const shown = computed(() =>
    jobs.value?.filter((job) => job.name !== RESTORE_JOB || job.running || job.runs.length > 0)
)
</script>

<template>
    <PolledPage :read-at="readAt" :error-code="errorCode" @retry="read">
        <template v-if="shown">
            <EmptyState
                v-if="shown.length === 0"
                :title="t('jobs.empty')"
                :message="t('jobs.emptyHint')"
            />
            <JobCard v-for="job in shown" :key="job.name" :job="job" @asked="readAfresh" />
        </template>
    </PolledPage>
</template>
