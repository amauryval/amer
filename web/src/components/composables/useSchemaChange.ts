// A change of the schema: tried first, then made, once confirmed when it takes something away.
import { shallowRef, watch, type Ref, type ShallowRef } from 'vue'
import { ApiError } from '@/api/http'
import { readProblems, type Problem } from '@/api/problems'
import type { SchemaPlan } from '@/api/schema'
import type { Revocation } from '@/components/hiddenFields'
import { t } from '@/i18n/text'
import { useAttempt } from './useAttempt'
import type { Failure } from './useDraft'
import { useToast } from './useToast'

export interface Proposal {
    // Written to confirm a change that loses values.
    name: string
    drop: boolean
    // The fields the API would no longer give.
    hidden: string[]
    revoked: Revocation[]
    // Who could call a function and would not any more.
    withdrawn?: string[]
    // The API address a table served leaves.
    moved?: { from: string; to: string }
    savedMessage: string
    plan: () => Promise<SchemaPlan>
    apply: () => Promise<unknown>
    // Shows what was saved, when it is still what is opened.
    show: () => Promise<void>
}

export type Review = Proposal & { lost: Record<string, number> }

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

const takesAway = ({ drop, hidden, revoked, withdrawn = [], moved, lost }: Review): boolean =>
    drop ||
    hidden.length > 0 ||
    revoked.length > 0 ||
    withdrawn.length > 0 ||
    !!moved ||
    Object.values(lost).some((count) => count > 0)

export function useSchemaChange(context: Context) {
    const { state, refuse, read, reopen } = context
    const review = shallowRef<Review | null>(null)
    const { pushToast } = useToast()

    watch(state.opening, () => (review.value = null))

    const { busy, attempt } = useAttempt({
        opening: state.opening,
        clear: () => {
            state.failure.value = null
            refuse([])
        },
        fail: (error) => {
            review.value = null
            tellFailure(error, context)
        }
    })

    const make = async ({ apply, show, savedMessage }: Proposal, stillOpen: () => boolean) => {
        await apply()
        review.value = null
        pushToast(savedMessage)
        await read()
        if (stillOpen()) await show()
        else if (!state.dirty.value) reopen()
    }

    // Null when what is typed was refused before being sent.
    const propose = (build: () => Proposal | null) =>
        attempt(async (stillOpen) => {
            const proposal = build()
            if (!proposal) return
            const { changes, lost, problems } = await proposal.plan()
            if (!stillOpen()) return
            const proposed = { ...proposal, lost }
            if (problems.length > 0) refuse(problems)
            else if (!changes) pushToast(t('schema.unchanged'))
            else if (takesAway(proposed)) review.value = proposed
            else await make(proposal, stillOpen)
        })

    const confirm = () =>
        attempt(async (stillOpen) => {
            if (review.value) await make(review.value, stillOpen)
        })

    const cancel = () => (review.value = null)

    return { review, busy, propose, confirm, cancel }
}
