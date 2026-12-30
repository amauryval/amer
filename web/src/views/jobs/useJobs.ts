import { getJobs } from '@/api/jobs'
import { usePolling } from '@/components/composables/usePolling'

const RUNNING_REFRESH_MS = 2000
export const IDLE_REFRESH_MS = 15_000

// The jobs of the project, read more often while one runs, at the pace given.
export function useJobs(runningRefreshMs = RUNNING_REFRESH_MS) {
    const {
        value: jobs,
        errorCode,
        readAt,
        read,
        readAfresh
    } = usePolling(getJobs, (list) =>
        list?.some((job) => job.running) ? runningRefreshMs : IDLE_REFRESH_MS
    )
    return { jobs, errorCode, readAt, read, readAfresh }
}
