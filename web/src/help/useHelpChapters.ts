import { ref, shallowRef } from 'vue'
import type { Chapter } from './types'

const chapters = shallowRef<readonly Chapter[] | null>(null)
const failed = ref(false)
let loading = false

// The chapters are a chunk of their own, loaded at the first opening.
const load = async () => {
    if (chapters.value || loading) return
    loading = true
    failed.value = false
    try {
        chapters.value = (await import('./fr')).default
    } catch {
        failed.value = true
    } finally {
        loading = false
    }
}

export const useHelpChapters = () => ({ chapters, failed, load })
