import { watch } from 'vue'
import { ARCHIVE_JOB, getArchives, RESTORE_JOB } from '@/api/archives'
import { getJobs } from '@/api/jobs'
import { usePolling } from '@/components/composables/usePolling'
import { useRestoreWatch } from './useRestoreWatch'

const RUNNING_REFRESH_MS = 2000
const IDLE_REFRESH_MS = 15_000

const load = async (signal: AbortSignal) => {
    const [list, jobs] = await Promise.all([getArchives(signal), getJobs(signal)])
    return {
        list,
        archiveJob: jobs.find(({ name }) => name === ARCHIVE_JOB),
        restoreJob: jobs.find(({ name }) => name === RESTORE_JOB)
    }
}

// The archives and their two works, read more often while one runs or is awaited.
export function useArchives() {
    const restore = useRestoreWatch()
    const { value, errorCode, readAt, read, readAfresh } = usePolling(load, (last) =>
        restore.awaited.value || last?.archiveJob?.running || last?.restoreJob?.running
            ? RUNNING_REFRESH_MS
            : IDLE_REFRESH_MS
    )

    watch(value, (last) => restore.follow(last?.restoreJob))

    return { value, errorCode, readAt, read, readAfresh, restore }
}
