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
import { hiddenFields, revokedRights } from '@/components/hiddenFields'
import { forgetChoices, moveChoices } from '@/components/table/tableChoices'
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
        state.placed.value = draft ? placeProblems(problems, draft) : nothingPlaced()
    }

    const change = useSchemaChange({ state, refuse, read, reopen })

    // The table in place, none for a new one.
    const before = (was: string) => (was === '' ? undefined : schema()?.tables[was])

    const hidden = (was: string, definition: TableDefinition | null) => {
        const renamed = state.draft.value ? renamedFrom(state.draft.value) : []
        return hiddenFields(before(was), definition, renamed)
    }

    const save = () =>
        change.propose(() => {
            const draft = state.draft.value
            if (!draft) return null
            const { name, was } = draft
            const former = was !== '' && was !== name ? was : undefined
            const version = state.version.value
            const { definition, problems } = tableDefinition(draft)
            const taken = Object.keys(schema()?.tables ?? {}).filter((other) => other !== was)
            // A name left as it is in place is not judged again.
            const named = was !== '' && name === was ? [] : nameProblems(name, taken)
            const local = [...named, ...problems]
            if (local.length > 0) {
                refuse(local)
                return null
            }
            return {
                // The name written to confirm is the one in place.
                name: was || name,
                drop: false,
                hidden: hidden(was, definition),
                revoked: revokedRights(before(was), definition),
                moved: former && before(former)?.api ? { from: former, to: name } : undefined,
                savedMessage: t('tables.saved'),
                plan: () => planTable(name, version, definition, former),
                apply: async () => {
                    await saveTable(name, version, definition, former)
                    if (former) moveChoices(former, name)
                },
                show: () => show(name)
            }
        })

    const remove = () =>
        change.propose(() => {
            const name = state.draft.value?.was
            if (!name) return null
            const version = state.version.value
            return {
                name,
                drop: true,
                hidden: hidden(name, null),
                revoked: revokedRights(before(name), null),
                savedMessage: t('tables.dropped'),
                plan: () => planDrop(name, version),
                apply: async () => {
                    await dropTable(name, version)
                    forgetChoices(name)
                },
                show: () => show(null)
            }
        })

    const { review, busy, confirm, cancel } = change

    return { review, busy, save, remove, confirm, cancel }
}
