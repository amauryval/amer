import { ref } from 'vue'
import { freezeVersion, nextVersion, type Api } from '@/api/apis'
import { useAttempt } from '@/components/composables/useAttempt'
import { useConfirm } from '@/components/composables/useConfirm'
import { useToast } from '@/components/composables/useToast'
import { useToastFailure } from '@/components/composables/useToastFailure'
import { t } from '@/i18n/text'

interface Context {
    // The version of the schema read.
    version: () => number
    read: () => Promise<void>
}

// Going to the next version of an API, which freezes the current one.
export function useFreeze({ version, read }: Context) {
    const { confirmDialog } = useConfirm()
    const { pushToast } = useToast()
    const tell = useToastFailure()
    const { busy, attempt } = useAttempt({ opening: ref(0), clear: () => {}, fail: tell })

    // A refusal reads the list again.
    const freeze = async ({ name, current }: Api) => {
        const question = t('apis.nextQuestion', { current, next: nextVersion(current) })
        if (!(await confirmDialog(question))) return
        await attempt(async () => {
            try {
                const made = await freezeVersion(name, version())
                pushToast(t('apis.frozenDone', { name: made.name, current: made.current }))
            } finally {
                await read()
            }
        })
    }

    return { busy, freeze }
}
