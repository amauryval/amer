import { ref } from 'vue'
import { retireVersions, type Api, type Retirement } from '@/api/apis'
import { useAttempt } from '@/components/composables/useAttempt'
import { useToast } from '@/components/composables/useToast'
import { useToastFailure } from '@/components/composables/useToastFailure'
import { countText } from '@/i18n/text'

interface Context {
    api: () => Api | undefined
    // The version of the schema read.
    version: () => number
    read: () => Promise<void>
}

// Deprecating or deleting the former versions of an API, all at once.
export function useRetirement({ api, version, read }: Context) {
    const asking = ref(false)
    const { pushToast } = useToast()
    const tell = useToastFailure()
    const { busy, attempt } = useAttempt({ opening: ref(0), clear: () => {}, fail: tell })

    // A refusal reads the list again.
    const retire = (keep: string, how: Retirement) =>
        attempt(async () => {
            const found = api()
            if (!found) return
            try {
                const { versions } = await retireVersions(found.name, version(), keep, how)
                asking.value = false
                const told = how === 'delete' ? 'apis.deletedToast' : 'apis.deprecatedToast'
                pushToast(countText(told, versions.length))
            } finally {
                await read()
            }
        })

    return { asking, busy, retire }
}
