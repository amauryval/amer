// Saving or dropping the table opened.
import {
    dropTable,
    planDrop,
    planTable,
    saveTable,
    type Schema,
    type TableDefinition
} from '@/api/schema'
import { useSchemaChange } from '@/components/composables/useSchemaChange'
import { hiddenFields } from '@/components/hiddenFields'
import { t } from '@/i18n/text'
import { renamedFrom } from './draft'
import { placeProblems, nothingPlaced } from './placement'
import { nameProblems, tableDefinition } from './tableDefinition'
import type { TableDraftState } from './useTableDraft'

interface Context {
    state: TableDraftState
    schema: () => Schema | null
    read: () => Promise<void>
    reopen: () => void
    // Shows the table saved, or the list after a drop.
    show: (name: string | null) => Promise<void>
}

export function useTableChange({ state, schema, read, reopen, show }: Context) {
    const refuse = (problems: Parameters<typeof placeProblems>[0]) => {
        const draft = state.draft.value
        state.placed.value = draft
            ? placeProblems(problems, draft, state.isNew.value)
            : nothingPlaced()
    }

    const change = useSchemaChange({ state, refuse, read, reopen })

    const before = (name: string) => (state.isNew.value ? undefined : schema()?.tables[name])

    const hidden = (name: string, definition: TableDefinition | null) => {
        const renamed = state.draft.value ? renamedFrom(state.draft.value) : []
        return hiddenFields(before(name), definition, renamed)
    }

    const save = () =>
        change.propose(() => {
            const draft = state.draft.value
            if (!draft) return null
            const { name } = draft
            const version = state.version.value
            const { definition, problems } = tableDefinition(draft)
            const taken = Object.keys(schema()?.tables ?? {})
            const local = [...(state.isNew.value ? nameProblems(name, taken) : []), ...problems]
            if (local.length > 0) {
                refuse(local)
                return null
            }
            return {
                name,
                drop: false,
                hidden: hidden(name, definition),
                savedMessage: t('tables.saved'),
                plan: () => planTable(name, version, definition),
                apply: () => saveTable(name, version, definition),
                show: () => show(name)
            }
        })

    const remove = () =>
        change.propose(() => {
            const name = state.draft.value?.name
            if (name === undefined) return null
            const version = state.version.value
            return {
                name,
                drop: true,
                hidden: hidden(name, null),
                savedMessage: t('tables.dropped'),
                plan: () => planDrop(name, version),
                apply: () => dropTable(name, version),
                show: () => show(null)
            }
        })

    const { review, busy, confirm, cancel } = change

    return { review, busy, save, remove, confirm, cancel }
}
