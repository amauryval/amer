// The visitor's first page under the rules typed; it goes once they change.
import { computed, ref, shallowRef, watch } from 'vue'
import { previewVisitor } from '@/api/schema'
import { tellFailure } from '@/components/composables/useSchemaChange'
import { nothingPlaced, publicRules, type ChannelDraft } from './channelDraft'
import { refuseOnTable } from './useChannelChanges'
import type { TableChannelState } from './useChannelDrafts'

interface Preview {
    key: string
    json: string
    count: number
    more: boolean
}

const typedKey = ({ name, fields, where }: ChannelDraft) =>
    JSON.stringify([name, fields, where.map((row) => [row.field, row.text])])

export function usePreview(state: TableChannelState) {
    const answered = shallowRef<Preview | null>(null)
    const loading = ref(false)
    const refuse = refuseOnTable(state)

    watch(state.opening, () => (answered.value = null))

    const shown = computed(() => {
        const draft = state.draft.value
        return draft && answered.value?.key === typedKey(draft) ? answered.value : null
    })

    const run = async () => {
        const draft = state.draft.value
        if (!draft || loading.value) return
        state.failure.value = null
        state.placed.value = nothingPlaced()
        answered.value = null
        const { rules, problems } = publicRules(draft)
        if (problems.length > 0) return refuse(problems)
        const key = typedKey(draft)
        const opening = state.opening.value
        loading.value = true
        try {
            const page = await previewVisitor(draft.name, rules)
            if (state.opening.value === opening) {
                const json = JSON.stringify(page, null, 2)
                answered.value = { key, json, count: page.items.length, more: page.next !== null }
            }
        } catch (error) {
            if (state.opening.value === opening) tellFailure(error, { state, refuse })
        }
        loading.value = false
    }

    return { shown, loading, run }
}
