// Saving or dropping the table opened: described first, then made once reviewed.
import { ref, shallowRef, watch } from 'vue'
import { ApiError } from '@/api/http'
import { readProblems, type Problem } from '@/api/problems'
import {
    dropTable,
    planDrop,
    planTable,
    saveTable,
    type Schema,
    type SchemaPlan,
    type TableDefinition
} from '@/api/schema'
import { useProjectNotice } from '@/components/composables/useProjectNotice'
import { useToast } from '@/components/composables/useToast'
import { t } from '@/i18n/text'
import { renamedFrom } from './draft'
import { placeProblems, nothingPlaced } from './placement'
import { nameProblems, tableDefinition } from './tableDefinition'
import type { TableDraftState } from './useTableDraft'

export interface Review {
    plan: SchemaPlan
    name: string
    version: number
    // null for a drop.
    definition: TableDefinition | null
    hidden: string[]
}

interface Context {
    state: TableDraftState
    schema: () => Schema | null
    // Reads the schema again and shows the table saved, or the list after a drop.
    done: (name: string | null, stillOpen: () => boolean) => Promise<void>
}

// The public fields the API gives now and would not give any more.
const hiddenFields = (
    { state, schema }: Context,
    name: string,
    definition: TableDefinition | null
): string[] => {
    const before = state.isNew.value ? undefined : schema()?.tables[name]
    if (!before?.api || !before.public) return []
    const renamed = state.draft.value ? renamedFrom(state.draft.value) : []
    const after = definition?.public?.fields ?? []
    return before.public.fields.filter((field) => renamed.includes(field) || !after.includes(field))
}

export function useTableChange(context: Context) {
    const { state, schema, done } = context
    const review = shallowRef<Review | null>(null)
    const busy = ref(false)
    const { recordChange } = useProjectNotice()
    const { pushToast } = useToast()

    watch(state.opening, () => (review.value = null))

    const refuse = (problems: Problem[]) => {
        const draft = state.draft.value
        if (draft) state.placed.value = placeProblems(problems, draft, state.isNew.value)
    }

    const fail = (error: unknown) => {
        const code = error instanceof ApiError ? error.code : 'unknown'
        const params = error instanceof ApiError ? error.params : {}
        const problems = code === 'invalid' ? readProblems(params) : []
        if (problems.length > 0) refuse(problems)
        else state.failure.value = { code, params }
    }

    // One request at a time; an answer about something no longer opened is left aside.
    const attempt = async (request: (stillOpen: () => boolean) => Promise<void>) => {
        if (busy.value) return
        busy.value = true
        state.failure.value = null
        state.placed.value = nothingPlaced()
        const opening = state.opening.value
        const stillOpen = () => state.opening.value === opening
        try {
            await request(stillOpen)
        } catch (error) {
            if (stillOpen()) {
                review.value = null
                fail(error)
            }
        }
        busy.value = false
    }

    const propose = (
        plan: SchemaPlan,
        name: string,
        version: number,
        definition: TableDefinition | null
    ) => {
        if (plan.problems.length > 0) refuse(plan.problems)
        else if (plan.sql === '') pushToast(t('tables.unchanged'))
        else {
            const hidden = hiddenFields(context, name, definition)
            review.value = { plan, name, version, definition, hidden }
        }
    }

    const save = () =>
        attempt(async (stillOpen) => {
            const draft = state.draft.value
            if (!draft) return
            const { name } = draft
            const version = state.version.value
            const { definition, problems } = tableDefinition(draft)
            const taken = Object.keys(schema()?.tables ?? {})
            const local = [...(state.isNew.value ? nameProblems(name, taken) : []), ...problems]
            if (local.length > 0) return refuse(local)
            const plan = await planTable(name, version, definition)
            if (stillOpen()) propose(plan, name, version, definition)
        })

    const remove = () =>
        attempt(async (stillOpen) => {
            const name = state.draft.value?.name
            if (name === undefined) return
            const version = state.version.value
            const plan = await planDrop(name, version)
            if (stillOpen()) propose(plan, name, version, null)
        })

    const confirm = () =>
        attempt(async (stillOpen) => {
            if (!review.value) return
            const { name, version, definition } = review.value
            if (definition) await saveTable(name, version, definition)
            else await dropTable(name, version)
            review.value = null
            pushToast(t(definition ? 'tables.saved' : 'tables.dropped'))
            void recordChange()
            await done(definition ? name : null, stillOpen)
        })

    const cancel = () => (review.value = null)

    return { review, busy, save, remove, confirm, cancel }
}
