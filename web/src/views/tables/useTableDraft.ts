import { computed, ref, shallowRef } from 'vue'
import type { Schema } from '@/api/schema'
import { draftOf, emptyDraft, type TableDraft } from './draft'
import { fingerprint } from './tableDefinition'
import { nothingPlaced, type Placed } from './placement'

// What is opened: a new table, the table of a name, or nothing.
export type Target = { isNew: true } | { isNew: false; name: string } | null

export interface Failure {
    code: string
    params: Record<string, unknown>
}

// The draft of what is opened, from the schema it was read in.
export function useTableDraft(schema: () => Schema | null) {
    const draft = ref<TableDraft | null>(null)
    const isNew = ref(false)
    const version = ref(0)
    const saved = ref('')
    const placed = shallowRef<Placed>(nothingPlaced())
    const failure = shallowRef<Failure | null>(null)
    // Tells an answer arriving after something else was opened.
    const opening = ref(0)

    const open = (target: Target) => {
        const read = schema()
        const table = target && !target.isNew ? read?.tables[target.name] : undefined
        if (target?.isNew) draft.value = emptyDraft()
        else draft.value = target && table ? draftOf(target.name, table) : null
        isNew.value = target?.isNew ?? false
        version.value = read?.version ?? 0
        saved.value = draft.value ? fingerprint(draft.value) : ''
        placed.value = nothingPlaced()
        failure.value = null
        opening.value += 1
    }

    const dirty = computed(() => !!draft.value && fingerprint(draft.value) !== saved.value)

    return { draft, isNew, version, placed, failure, opening, dirty, open }
}

export type TableDraftState = ReturnType<typeof useTableDraft>
