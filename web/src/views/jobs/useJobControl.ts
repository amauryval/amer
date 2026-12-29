import { shallowRef } from 'vue'
import { toFailure, type Failure } from '@/api/http'
import { cancelJob, startJob } from '@/api/jobs'
import { useAsk } from '@/components/composables/useAsk'
import { useConfirm } from '@/components/composables/useConfirm'
import { t } from '@/i18n/text'
import { jobTitle } from './jobTexts'

// Starts and stops a job; `asked` follows every request, refused or not.
export function useJobControl(asked: () => void) {
    const failure = shallowRef<Failure | null>(null)
    const { confirmDialog } = useConfirm()
    const { busy, ask } = useAsk({
        asked,
        clear: () => (failure.value = null),
        fail: (error) => (failure.value = toFailure(error))
    })

    const start = (name: string) => ask(() => startJob(name))

    const stop = async (name: string) => {
        if (await confirmDialog(t('jobs.stopQuestion', { name: jobTitle(name) }))) {
            await ask(() => cancelJob(name))
        }
    }

    return { busy, failure, start, stop }
}
