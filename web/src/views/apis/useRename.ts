import { computed, ref, shallowRef } from 'vue'
import { renameApi, type Api } from '@/api/apis'
import { useAttempt } from '@/components/composables/useAttempt'
import type { Failure } from '@/components/composables/useDraft'
import { tellFailure } from '@/components/composables/useSchemaChange'
import { useToast } from '@/components/composables/useToast'
import { t } from '@/i18n/text'
import { placeProblems, type PlacedProblems } from './contentProblems'

interface Context {
    api: () => Api | undefined
    // The version of the schema read.
    version: () => number
    read: () => Promise<void>
    // Goes to the new address, when the former one is still shown.
    moved: (from: string, to: string) => Promise<void>
}

// Giving a named API another name, which moves all its addresses.
export function useRename({ api, version, read, moved }: Context) {
    const asking = ref(false)
    const typed = ref('')
    const placed = shallowRef<PlacedProblems>({})
    const failure = shallowRef<Failure | null>(null)
    const opening = ref(0)
    const { pushToast } = useToast()
    const state = { opening, failure, dirty: computed(() => typed.value !== api()?.name) }

    const forget = () => {
        placed.value = {}
        failure.value = null
    }

    const { busy, attempt } = useAttempt({
        opening,
        clear: forget,
        fail: (error) =>
            tellFailure(error, {
                state,
                refuse: (problems) => (placed.value = placeProblems(problems, []))
            })
    })

    const open = (name: string) => {
        typed.value = name
        forget()
        opening.value += 1
        asking.value = true
    }

    const rename = () =>
        attempt(async () => {
            const from = api()?.name
            const to = typed.value
            if (!from) return
            await renameApi(from, version(), to)
            asking.value = false
            pushToast(t('apis.renamed', { name: to }))
            await read()
            await moved(from, to)
        })

    return { asking, typed, placed, failure, busy, open, rename }
}
