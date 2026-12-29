import { getArchives } from '@/api/archives'
import { getJobs } from '@/api/jobs'
import { getMigrations } from '@/api/migrations'
import { getSchema } from '@/api/schema'
import { usePolling } from '@/components/composables/usePolling'
import { IDLE_REFRESH_MS } from '@/views/jobs/useJobs'

const load = async (signal: AbortSignal) => {
    const [jobs, list, schema, migrations] = await Promise.all([
        getJobs(signal),
        getArchives(signal),
        getSchema(signal),
        getMigrations(signal).catch(() => null)
    ])
    return { jobs, list, schema, migrations }
}

// What the watch looks at beside the status, read at the slow rhythm of the jobs.
export function useWatch() {
    const { value, errorCode, readAt, read } = usePolling(load, () => IDLE_REFRESH_MS)
    return { value, errorCode, readAt, read }
}
