import { useToast } from '@/components/composables/useToast'
import { t } from '@/i18n/text'

// Puts a text on the clipboard, telling success or failure; there is none outside https.
export function useCopy() {
    const { pushToast } = useToast()

    return async (text: string) => {
        try {
            await navigator.clipboard.writeText(text)
            pushToast(t('common.copied'))
        } catch {
            pushToast(t('common.copyFailed'), 'failed')
        }
    }
}
