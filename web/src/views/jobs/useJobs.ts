import { getJobs } from '@/api/jobs'
import { usePolling } from '@/components/composables/usePolling'

const REFRESH_MS = 2000

// The jobs of the project, read at rest too, since one may start without the page asking.
// The pace given applies while one runs.
export function useJobs(runningRefreshMs = REFRESH_MS) {
    const {
        value: jobs,
        errorCode,
        readAt,
        read,
        readAfresh
    } = usePolling(getJobs, (list) =>
        list?.some((job) => job.running) ? runningRefreshMs : REFRESH_MS
    )
    return { jobs, errorCode, readAt, read, readAfresh }
}
