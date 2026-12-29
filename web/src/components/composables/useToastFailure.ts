import { ApiError } from '@/api/http'
import { errorText } from '@/i18n/text'
import { useToast } from './useToast'

// Tells in a toast why a request failed.
export function useToastFailure() {
    const { pushToast } = useToast()

    return (error: unknown) => {
        const message =
            error instanceof ApiError ? errorText(error.code, error.params) : errorText('unknown')
        pushToast(message, 'failed')
    }
}
