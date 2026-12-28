import { onBeforeUnmount, ref, watch } from 'vue'
import { searchFiles } from '@/api/files'
import { takesType } from '@/components/fileKinds'

const FIRST_FILES = 24

// Whether a file already sent could still go in the field: without one, nothing offers to choose.
export function useChoosable(accept: () => string[] | undefined, held: () => string[]) {
    const choosable = ref(false)
    let underWay: AbortController | null = null

    const read = async () => {
        underWay?.abort()
        const controller = new AbortController()
        underWay = controller
        try {
            const page = await searchFiles('', FIRST_FILES, undefined, controller.signal)
            if (underWay !== controller) return
            choosable.value =
                page.next !== null ||
                page.items.some(({ id, type }) => takesType(accept(), type) && !held().includes(id))
        } catch {
            // The window tells the failure, and reads again.
            if (underWay === controller) choosable.value = true
        }
    }

    watch(() => held().join(), read, { immediate: true })
    onBeforeUnmount(() => {
        underWay?.abort()
        underWay = null
    })

    return { choosable }
}
