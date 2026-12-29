import { ref } from 'vue'
import type { ApiList } from '@/api/apis'
import type { Schema } from '@/api/schema'
import { useDraft } from '@/components/composables/useDraft'
import { contentDraft, fingerprint, newDraft, savedOf, type ContentDraft } from './contentDraft'
import type { PlacedProblems } from './contentProblems'

interface Source {
    schema: () => Schema | null
    list: () => ApiList | null
}

// The draft of what is opened: a version of an API, or a new API.
export function useContentDraft({ schema, list }: Source) {
    const state = useDraft({
        draft: ref<ContentDraft | null>(null),
        version: () => list()?.version ?? 0,
        fingerprint,
        nothingPlaced: (): PlacedProblems => ({})
    })

    const open = (api: string, version: string) => {
        const read = schema()
        const found = list()?.apis.find((one) => one.name === api)
        const saved = found && savedOf(found, version)
        state.open(read && saved ? contentDraft(read, api, version, saved) : null)
    }

    return { ...state, open, openNew: () => state.open(newDraft()), close: () => state.open(null) }
}

export type ContentDraftState = ReturnType<typeof useContentDraft>
