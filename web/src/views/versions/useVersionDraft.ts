import { ref } from 'vue'
import type { Schema } from '@/api/schema'
import type { VersionList } from '@/api/versions'
import { useDraft } from '@/components/composables/useDraft'
import { fingerprint, versionDraft, type VersionDraft } from './versionDraft'
import type { PlacedProblems } from './versionProblems'

interface Source {
    schema: () => Schema | null
    list: () => VersionList | null
}

// The draft of the version opened.
export function useVersionDraft({ schema, list }: Source) {
    const state = useDraft({
        draft: ref<VersionDraft | null>(null),
        version: () => list()?.version ?? 0,
        fingerprint,
        nothingPlaced: (): PlacedProblems => ({})
    })

    const open = (name: string) => {
        const read = schema()
        const found = list()?.versions.find((one) => one.name === name)
        state.open(read && found ? versionDraft(read, found) : null)
    }

    return { ...state, open }
}

export type VersionDraftState = ReturnType<typeof useVersionDraft>
