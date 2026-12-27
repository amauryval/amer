import { ref } from 'vue'
import type { Schema } from '@/api/schema'
import { useDraft } from '@/components/composables/useDraft'
import { draftOf, emptyDraft, type TableDraft } from './draft'
import { fingerprint } from './tableDefinition'
import { nothingPlaced } from './placement'

// What is opened: a new table, the table of a name, or nothing.
export type Target = { isNew: true } | { isNew: false; name: string } | null

// The draft of what is opened, from the schema it was read in.
export function useTableDraft(schema: () => Schema | null) {
    const isNew = ref(false)
    const state = useDraft({
        draft: ref<TableDraft | null>(null),
        version: () => schema()?.version ?? 0,
        fingerprint,
        nothingPlaced
    })

    const draftFor = (target: Target) => {
        if (!target) return null
        if (target.isNew) return emptyDraft()
        const table = schema()?.tables[target.name]
        return table ? draftOf(target.name, table) : null
    }

    const open = (target: Target) => {
        isNew.value = target?.isNew ?? false
        state.open(draftFor(target))
    }

    return { ...state, isNew, open }
}

export type TableDraftState = ReturnType<typeof useTableDraft>
