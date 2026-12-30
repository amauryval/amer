import { ref, shallowRef } from 'vue'

// Texts that are a chunk of their own, loaded at the first opening and kept from then on.
export const lazyChunk = <T>(chunk: () => Promise<{ default: T }>) => {
    const content = shallowRef<T | null>(null)
    const failed = ref(false)
    let loading = false

    const load = async () => {
        if (content.value || loading) return
        loading = true
        failed.value = false
        try {
            content.value = (await chunk()).default
        } catch {
            failed.value = true
        } finally {
            loading = false
        }
    }

    return { content, failed, load }
}
