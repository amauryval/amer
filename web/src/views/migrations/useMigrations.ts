import { gatherMigrations, getMigrations } from '@/api/migrations'
import { useAsk } from '@/components/composables/useAsk'
import { useConfirm } from '@/components/composables/useConfirm'
import { usePolling } from '@/components/composables/usePolling'
import { useToast } from '@/components/composables/useToast'
import { useToastFailure } from '@/components/composables/useToastFailure'
import { t } from '@/i18n/text'
import { IDLE_REFRESH_MS } from '@/views/jobs/useJobs'

// The migrations applied, and their gathering; the list is read again after it, refused or not.
export function useMigrations() {
    const { value, errorCode, readAt, read, readAfresh } = usePolling(
        getMigrations,
        () => IDLE_REFRESH_MS
    )
    const { confirmDialog } = useConfirm()
    const { pushToast } = useToast()
    const { busy, ask } = useAsk({ asked: readAfresh, fail: useToastFailure() })

    const gather = async (from: string, count: number) => {
        if (!(await confirmDialog(t('migrations.gatherQuestion', { count })))) return
        if (await ask(() => gatherMigrations(from))) pushToast(t('migrations.gathered'))
    }

    return { list: value, errorCode, readAt, read, busy, gather }
}
