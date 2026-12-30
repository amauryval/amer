import { onBeforeUnmount, onMounted, shallowRef } from 'vue'
import { getSettings } from '@/api/settings'
import { backgroundOf, type Background } from './background'

// The background the settings choose, null until read; a plain one when they cannot be.
export function useBackground() {
    const background = shallowRef<Background | null>(null)
    const controller = new AbortController()

    onMounted(async () => {
        try {
            const { map_style: address } = await getSettings(controller.signal)
            background.value = backgroundOf(address)
        } catch {
            if (!controller.signal.aborted) background.value = backgroundOf('')
        }
    })
    onBeforeUnmount(() => controller.abort())

    return background
}
