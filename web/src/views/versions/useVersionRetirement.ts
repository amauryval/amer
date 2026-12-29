import { ref } from 'vue'
import { retireVersions, type Retirement, type VersionList } from '@/api/versions'
import { useAttempt } from '@/components/composables/useAttempt'
import { useToast } from '@/components/composables/useToast'
import { useToastFailure } from '@/components/composables/useToastFailure'
import { countText } from '@/i18n/text'

interface Context {
    list: () => VersionList | null
    read: () => Promise<void>
    // The name opened, and the way back to the list once it is deleted.
    selected: () => string
    leave: () => Promise<unknown>
}

// Deprecating or deleting the former versions, all at once.
export function useVersionRetirement({ list, read, selected, leave }: Context) {
    const asking = ref(false)
    const { pushToast } = useToast()
    const tell = useToastFailure()
    const { busy, attempt } = useAttempt({ opening: ref(0), clear: () => {}, fail: tell })

    // A refusal reads the list again.
    const retire = (keep: string, how: Retirement) =>
        attempt(async () => {
            const found = list()
            if (!found) return
            try {
                const { versions } = await retireVersions(found.version, keep, how)
                asking.value = false
                const told = how === 'delete' ? 'versions.deletedToast' : 'versions.deprecatedToast'
                pushToast(countText(told, versions.length))
                if (how === 'delete' && versions.includes(selected())) await leave()
            } finally {
                await read()
            }
        })

    return { asking, busy, retire }
}
