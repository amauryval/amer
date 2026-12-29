import { ref } from 'vue'
import { freezeVersion, nextVersion, type VersionList } from '@/api/versions'
import { useAttempt } from '@/components/composables/useAttempt'
import { useConfirm } from '@/components/composables/useConfirm'
import { useToast } from '@/components/composables/useToast'
import { useToastFailure } from '@/components/composables/useToastFailure'
import { t } from '@/i18n/text'

interface Context {
    list: () => VersionList | null
    read: () => Promise<void>
}

// Going to the next version, which freezes the current one.
export function useVersionFreeze({ list, read }: Context) {
    const { confirmDialog } = useConfirm()
    const { pushToast } = useToast()
    const tell = useToastFailure()
    const { busy, attempt } = useAttempt({ opening: ref(0), clear: () => {}, fail: tell })

    // A refusal reads the list again.
    const freeze = async () => {
        const found = list()
        if (!found) return
        const { current, version } = found
        const question = t('versions.nextQuestion', { current, next: nextVersion(current) })
        if (!(await confirmDialog(question))) return
        await attempt(async () => {
            try {
                const made = await freezeVersion(version)
                pushToast(t('versions.frozenDone', made))
            } finally {
                await read()
            }
        })
    }

    return { busy, freeze }
}
