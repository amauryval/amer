import { shallowRef } from 'vue'
import type { Job, Run } from '@/api/jobs'
import { t } from '@/i18n/text'
import { causeText } from './causeText'
import { reloadSoon } from './reload'

export interface Outcome {
    type: 'info' | 'warning' | 'error'
    message: string
}

const outcomeOf = ({ state, error }: Run): Outcome => {
    if (state === 'done') return { type: 'info', message: t('archives.restored') }
    if (state === 'canceled') return { type: 'warning', message: t('archives.canceled') }
    if (state === 'interrupted') return { type: 'warning', message: t('archives.interrupted') }
    return { type: 'error', message: causeText(error) }
}

// Tells a run from the others, a restored database numbering its own.
const runKey = (run: Run | undefined) => run && `${run.id} ${run.started_at}`

// Follows a restore, asked here or seen under way, up to the run that ends it.
export function useRestoreWatch() {
    // The latest run ended before the awaited one.
    const awaited = shallowRef<{ previous: string | undefined } | null>(null)
    const outcome = shallowRef<Outcome | null>(null)

    const expectRun = (job: Job | undefined) => {
        awaited.value = { previous: runKey(job?.runs[0]) }
        outcome.value = null
    }

    const giveUp = () => (awaited.value = null)

    const follow = (job: Job | undefined) => {
        if (!job) return
        if (job.running) {
            if (!awaited.value) expectRun(job)
            return
        }
        const run = job.runs[0]
        if (!awaited.value || !run || runKey(run) === awaited.value.previous) return
        awaited.value = null
        outcome.value = outcomeOf(run)
        if (run.state === 'done') reloadSoon()
    }

    return { awaited, outcome, expectRun, giveUp, follow }
}
