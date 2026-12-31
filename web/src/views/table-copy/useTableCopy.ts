import { computed, ref, shallowRef, watch } from 'vue'
import { toFailure, type Failure } from '@/api/http'
import { getJobs } from '@/api/jobs'
import { makeTable, TABLE_JOB, type CopyRequest } from '@/api/tableCopy'
import { useJobs } from '@/views/jobs/useJobs'
import { keepCopy, readCopy, type AskedCopy } from './copyMemory'

// A copy of 100 000 rows takes two seconds: its progress is read often enough to be seen.
const COPY_REFRESH_MS = 500

// The id of the run just started; unknown when the jobs cannot be read.
const startedRun = async () => {
    try {
        const job = (await getJobs()).find(({ name }) => name === TABLE_JOB)
        return (job?.running ?? job?.runs[0])?.id ?? null
    } catch {
        return null
    }
}

// The copy asked from a file, followed by the job of Amer that runs it.
export function useTableCopy(fileId: string, memory: string) {
    const { jobs, errorCode, read, readAfresh } = useJobs(COPY_REFRESH_MS)
    const asked = shallowRef<AskedCopy | null>(readCopy(memory))
    const starting = ref(false)
    const failure = shallowRef<Failure | null>(null)

    const job = computed(() => jobs.value?.find(({ name }) => name === TABLE_JOB))

    // The run of the copy asked here, or else the copy under way.
    const run = computed(() => {
        const { running = null, runs = [] } = job.value ?? {}
        if (!asked.value) return running
        const { runId } = asked.value
        if (runId === null) return running ?? runs[0] ?? null
        return [running, ...runs].find((one) => one?.id === runId) ?? null
    })

    const watching = computed(() => !!asked.value || !!job.value?.running)

    // What was refused is past once a copy runs.
    watch(
        () => !!job.value?.running,
        (running) => {
            if (running) failure.value = null
        }
    )

    const remember = (copy: AskedCopy | null) => {
        asked.value = copy
        keepCopy(memory, copy)
    }

    const start = async (request: CopyRequest, leaveOut: boolean) => {
        if (starting.value) return
        starting.value = true
        failure.value = null
        try {
            const { table } = await makeTable(fileId, request, leaveOut)
            remember({ table, runId: await startedRun() })
        } catch (error) {
            failure.value = toFailure(error)
        }
        readAfresh()
        starting.value = false
    }

    return {
        jobs,
        errorCode,
        read,
        readAfresh,
        run,
        watching,
        table: computed(() => asked.value?.table ?? null),
        starting,
        failure,
        start,
        forget: () => remember(null)
    }
}
