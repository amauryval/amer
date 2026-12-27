import { computed, ref, shallowRef, type Ref } from 'vue'

export interface Failure {
    code: string
    params: Record<string, unknown>
}

interface Source<D, P> {
    draft: Ref<D | null>
    version: () => number
    fingerprint: (draft: D) => string
    nothingPlaced: () => P
}

// The draft of what is opened, and whether it changed since.
export function useDraft<D, P>({ draft, version, fingerprint, nothingPlaced }: Source<D, P>) {
    const openedVersion = ref(0)
    const saved = ref('')
    const placed = shallowRef<P>(nothingPlaced())
    const failure = shallowRef<Failure | null>(null)
    // Tells an answer arriving after something else was opened.
    const opening = ref(0)

    const open = (next: D | null) => {
        draft.value = next
        openedVersion.value = version()
        saved.value = draft.value ? fingerprint(draft.value) : ''
        placed.value = nothingPlaced()
        failure.value = null
        opening.value += 1
    }

    const dirty = computed(() => !!draft.value && fingerprint(draft.value) !== saved.value)

    return { draft, version: openedVersion, placed, failure, opening, dirty, open }
}
