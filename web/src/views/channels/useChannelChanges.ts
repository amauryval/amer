// Saving what is served of the table or of the function opened.
import { planFunction, planTable, saveFunction, saveTable } from '@/api/schema'
import type { Problem } from '@/api/problems'
import { useSchemaChange } from '@/components/composables/useSchemaChange'
import { hiddenFields, revokedRights } from '@/components/hiddenFields'
import { t } from '@/i18n/text'
import { channelDefinition, nothingPlaced, placeProblems } from './channelDraft'
import type { FunctionChannelState, TableChannelState } from './useChannelDrafts'

interface Context<S> {
    state: S
    read: () => Promise<void>
    reopen: () => void
    // Shows again what was saved.
    show: (name: string) => Promise<void>
}

export const refuseOnTable = (state: TableChannelState) => (problems: Problem[]) => {
    const draft = state.draft.value
    state.placed.value = draft ? placeProblems(problems, draft) : nothingPlaced()
}

export function useTableChannelChange({ state, read, reopen, show }: Context<TableChannelState>) {
    const refuse = refuseOnTable(state)
    const change = useSchemaChange({ state, refuse, read, reopen })

    const save = () =>
        change.propose(() => {
            const draft = state.draft.value
            if (!draft) return null
            const { name, table } = draft
            const version = state.version.value
            const { definition, problems } = channelDefinition(draft)
            if (problems.length > 0) {
                refuse(problems)
                return null
            }
            return {
                name,
                drop: false,
                hidden: hiddenFields(table, definition),
                revoked: revokedRights(table, definition),
                savedMessage: t('channels.saved'),
                plan: () => planTable(name, version, definition),
                apply: () => saveTable(name, version, definition),
                show: () => show(name)
            }
        })

    return { ...change, save }
}

export function useFunctionChange({ state, read, reopen, show }: Context<FunctionChannelState>) {
    // A function has one setting: every problem is told above it.
    const refuse = (problems: Problem[]) => (state.placed.value = problems)
    // It takes no value nor field away: nothing to confirm.
    const { busy, propose } = useSchemaChange({ state, refuse, read, reopen })

    const save = () =>
        propose(() => {
            const draft = state.draft.value
            if (!draft) return null
            const { name, public: open } = draft
            const version = state.version.value
            return {
                name,
                drop: false,
                hidden: [],
                revoked: [],
                savedMessage: t('channels.saved'),
                plan: () => planFunction(name, version, open),
                apply: () => saveFunction(name, version, open),
                show: () => show(name)
            }
        })

    return { busy, save }
}
