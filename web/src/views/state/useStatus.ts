import { getStatus } from '@/api/status'
import { usePolling } from '@/components/composables/usePolling'

const REFRESH_MS = 5000

// The state of the instance.
export function useStatus() {
    const { value: status, errorCode, readAt, read } = usePolling(getStatus, () => REFRESH_MS)
    return { status, errorCode, readAt, read }
}
