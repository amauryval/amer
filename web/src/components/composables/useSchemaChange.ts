// A change of the schema: described first, then made once reviewed.
import { ref, shallowRef, watch, type Ref, type ShallowRef } from 'vue'
import { ApiError } from '@/api/http'
import { readProblems, type Problem } from '@/api/problems'
import type { SchemaPlan } from '@/api/schema'
import { t } from '@/i18n/text'
import type { Failure } from './useDraft'
import { useProjectNotice } from './useProjectNotice'
import { useToast } from './useToast'

export interface Proposal {
    // Written to confirm a change that loses values.
    name: string
    drop: boolean
    // The fields the API would no longer give.
    hidden: string[]
    savedMessage: string
    plan: () => Promise<SchemaPlan>
    apply: () => Promise<unknown>
    // Shows what was saved, when it is still what is opened.
    show: () => Promise<void>
}

export type Review = Proposal & { sql: string; lost: Record<string, number> }

interface Opened {
    opening: Ref<number>
    failure: ShallowRef<Failure | null>
    dirty: Ref<boolean>
}

interface Context {
    state: Opened
    // Shows the problems beside what caused them; none clears them.
    refuse: (problems: Problem[]) => void
    read: () => Promise<void>
    reopen: () => void
}

export const tellFailure = (
    error: unknown,
    { state, refuse }: Pick<Context, 'state' | 'refuse'>
) => {
    const code = error instanceof ApiError ? error.code : 'unknown'
    const params = error instanceof ApiError ? error.params : {}
    const problems = code === 'invalid' ? readProblems(params) : []
    if (problems.length > 0) refuse(problems)
    else state.failure.value = { code, params }
}

export function useSchemaChange(context: Context) {
    const { state, refuse, read, reopen } = context
    const review = shallowRef<Review | null>(null)
    const busy = ref(false)
    const { recordChange } = useProjectNotice()
    const { pushToast } = useToast()

    watch(state.opening, () => (review.value = null))

    // One request at a time; an answer about something no longer opened is left aside.
    const attempt = async (request: (stillOpen: () => boolean) => Promise<void>) => {
        if (busy.value) return
        busy.value = true
        state.failure.value = null
        refuse([])
        const opening = state.opening.value
        const stillOpen = () => state.opening.value === opening
        try {
            await request(stillOpen)
        } catch (error) {
            if (stillOpen()) {
                review.value = null
                tellFailure(error, context)
            }
        }
        busy.value = false
    }

    // Null when what is typed was refused before being sent.
    const propose = (build: () => Proposal | null) =>
        attempt(async (stillOpen) => {
            const proposal = build()
            if (!proposal) return
            const { sql, lost, problems } = await proposal.plan()
            if (!stillOpen()) return
            if (problems.length > 0) refuse(problems)
            else if (sql === '') pushToast(t('schema.unchanged'))
            else review.value = { ...proposal, sql, lost }
        })

    const confirm = () =>
        attempt(async (stillOpen) => {
            if (!review.value) return
            const { apply, show, savedMessage } = review.value
            await apply()
            review.value = null
            pushToast(savedMessage)
            void recordChange()
            await read()
            if (stillOpen()) await show()
            else if (!state.dirty.value) reopen()
        })

    const cancel = () => (review.value = null)

    return { review, busy, propose, confirm, cancel }
}
