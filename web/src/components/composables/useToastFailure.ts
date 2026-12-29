import { toFailure } from '@/api/http'
import { errorText } from '@/i18n/text'
import { useToast } from './useToast'

// Tells in a toast why a request failed.
export function useToastFailure() {
    const { pushToast } = useToast()

    return (error: unknown) => {
        const { code, params } = toFailure(error)
        pushToast(errorText(code, params), 'failed')
    }
}
