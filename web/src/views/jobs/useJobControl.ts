import { ref, shallowRef } from 'vue'
import { ApiError } from '@/api/http'
import { cancelJob, startJob } from '@/api/jobs'
import { useAttempt } from '@/components/composables/useAttempt'
import { useConfirm } from '@/components/composables/useConfirm'
import type { Failure } from '@/components/composables/useDraft'
import { t } from '@/i18n/text'
import { jobTitle } from './jobTexts'

// Starts and stops a job; `asked` follows every request, refused or not.
export function useJobControl(asked: () => void) {
    const failure = shallowRef<Failure | null>(null)
    const { confirmDialog } = useConfirm()
    const { busy, attempt } = useAttempt({
        opening: ref(0),
        clear: () => (failure.value = null),
        fail: (error) =>
            (failure.value =
                error instanceof ApiError
                    ? { code: error.code, params: error.params }
                    : { code: 'unknown', params: {} })
    })

    const ask = (request: () => Promise<void>) =>
        attempt(async () => {
            try {
                await request()
            } finally {
                asked()
            }
        })

    const start = (name: string) => ask(() => startJob(name))

    const stop = async (name: string) => {
        if (await confirmDialog(t('jobs.stopQuestion', { name: jobTitle(name) }))) {
            await ask(() => cancelJob(name))
        }
    }

    return { busy, failure, start, stop }
}
