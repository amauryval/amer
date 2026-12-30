// What a map of tiles says of itself, and how it is asked again.
import { ref, watch } from 'vue'

export function useMapReport(asked: () => unknown, read: () => unknown) {
    // Changed to ask the tiles again.
    const revision = ref(0)
    const tilesFailed = ref(false)
    const silent = ref(false)
    const unsupported = ref(false)

    // What was said of other tiles.
    watch(
        () => JSON.stringify(asked()),
        () => (tilesFailed.value = false)
    )

    const refresh = () => {
        tilesFailed.value = false
        revision.value++
        void read()
    }

    return { revision, tilesFailed, silent, unsupported, refresh }
}
