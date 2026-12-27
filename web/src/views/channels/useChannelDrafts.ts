import { ref } from 'vue'
import type { Problem } from '@/api/problems'
import type { Schema } from '@/api/schema'
import { useDraft } from '@/components/composables/useDraft'
import { channelDraft, channelFingerprint, nothingPlaced, type ChannelDraft } from './channelDraft'

export interface FunctionDraft {
    name: string
    public: boolean
    missing: boolean
}

export function useTableChannel(schema: () => Schema | null) {
    const state = useDraft({
        draft: ref<ChannelDraft | null>(null),
        version: () => schema()?.version ?? 0,
        fingerprint: channelFingerprint,
        nothingPlaced
    })

    const open = (name: string) => {
        const table = schema()?.tables[name]
        state.open(table ? channelDraft(name, table) : null)
    }

    return { ...state, open }
}

export function useFunctionChannel(schema: () => Schema | null) {
    const state = useDraft({
        draft: ref<FunctionDraft | null>(null),
        version: () => schema()?.version ?? 0,
        fingerprint: (draft: FunctionDraft) => String(draft.public),
        nothingPlaced: (): Problem[] => []
    })

    const open = (name: string) => {
        const found = schema()?.functions[name]
        state.open(found ? { name, public: found.public, missing: found.missing ?? false } : null)
    }

    return { ...state, open }
}

export type TableChannelState = ReturnType<typeof useTableChannel>
export type FunctionChannelState = ReturnType<typeof useFunctionChannel>
