import { getJobs } from '@/api/jobs'
import { usePolling } from '@/components/composables/usePolling'

const RUNNING_REFRESH_MS = 2000
export const IDLE_REFRESH_MS = 15_000

// The jobs of the project, read more often while one runs.
export function useJobs() {
    const {
        value: jobs,
        errorCode,
        readAt,
        read,
        readAfresh
    } = usePolling(getJobs, (list) =>
        list?.some((job) => job.running) ? RUNNING_REFRESH_MS : IDLE_REFRESH_MS
    )
    return { jobs, errorCode, readAt, read, readAfresh }
}
