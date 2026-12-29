// The table created or changed beside the diagram, saved as its page would.
import { computed, shallowRef } from 'vue'
import type { Schema } from '@/api/schema'
import { useTableChange } from '@/views/tables/useTableChange'
import { useTableDraft, type Target } from '@/views/tables/useTableDraft'

interface Context {
    schema: () => Schema | null
    read: () => Promise<void>
    confirmDiscard: () => Promise<boolean>
    reveal: (name: string) => void
}

export function useTablePanel({ schema, read, confirmDiscard, reveal }: Context) {
    const state = useTableDraft(schema)
    const target = shallowRef<Target>(null)

    const opened = computed(() => target.value !== null)
    const selected = computed(() => (target.value && !target.value.isNew ? target.value.name : ''))

    const reopen = () => state.open(target.value)
    const hold = (next: Target) => {
        target.value = next
        reopen()
    }

    const open = async (name: string) => {
        if (name !== selected.value) {
            if (!(await confirmDiscard())) return
            hold({ isNew: false, name })
        }
        reveal(name)
    }

    const create = async () => {
        if (await confirmDiscard()) hold({ isNew: true })
    }

    const close = async () => {
        if (await confirmDiscard()) hold(null)
    }

    const change = useTableChange({
        state,
        schema,
        read,
        reopen,
        show: async (name) => {
            hold(name === null ? null : { isNew: false, name })
            if (name !== null) reveal(name)
        }
    })

    return { state, change, opened, selected, open, create, close, reopen }
}

export type TablePanelState = ReturnType<typeof useTablePanel>
