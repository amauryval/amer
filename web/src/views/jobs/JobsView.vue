<script setup lang="ts">
import EmptyState from '@/components/EmptyState.vue'
import PolledPage from '@/components/PolledPage.vue'
import { t } from '@/i18n/text'
import JobCard from './JobCard.vue'
import { useJobs } from './useJobs'

const { jobs, errorCode, readAt, read, readAfresh } = useJobs()
</script>

<template>
    <PolledPage :read-at="readAt" :error-code="errorCode" @retry="read">
        <template v-if="jobs">
            <EmptyState
                v-if="jobs.length === 0"
                :title="t('jobs.empty')"
                :message="t('jobs.emptyHint')"
            />
            <JobCard v-for="job in jobs" :key="job.name" :job="job" @asked="readAfresh" />
        </template>
    </PolledPage>
</template>
