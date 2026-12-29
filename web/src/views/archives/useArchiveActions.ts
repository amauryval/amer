import { ref } from 'vue'
import {
    makeArchive,
    pinArchive,
    removeArchive,
    restoreArchive,
    unpinArchive,
    type Archive
} from '@/api/archives'
import { ApiError } from '@/api/http'
import { useAttempt } from '@/components/composables/useAttempt'
import { useConfirm } from '@/components/composables/useConfirm'
import { useToast } from '@/components/composables/useToast'
import { formatDate } from '@/i18n/formats'
import { errorText, t } from '@/i18n/text'

// What is asked of the archives. `asked` follows every request, refused or not; each tells whether
// it was accepted.
export function useArchiveActions(asked: () => void) {
    const { confirmDialog } = useConfirm()
    const { pushToast } = useToast()
    const { busy, attempt } = useAttempt({
        opening: ref(0),
        clear: () => {},
        fail: (error) =>
            pushToast(
                error instanceof ApiError
                    ? errorText(error.code, error.params)
                    : errorText('unknown')
            )
    })

    const ask = async (request: () => Promise<void>) => {
        let accepted = false
        await attempt(async () => {
            try {
                await request()
                accepted = true
            } finally {
                asked()
            }
        })
        return accepted
    }

    const make = () => ask(makeArchive)
    const pin = (name: string, label: string) => ask(() => pinArchive(name, label))
    const unpin = (name: string) => ask(() => unpinArchive(name))
    const restore = (name: string) => ask(() => restoreArchive(name))

    const remove = async ({ name, made_at }: Archive) => {
        const question = t('archives.removeQuestion', { time: formatDate(made_at) })
        if (await confirmDialog(question)) await ask(() => removeArchive(name))
    }

    return { busy, make, pin, unpin, restore, remove }
}
