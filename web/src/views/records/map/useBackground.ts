import { onBeforeUnmount, onMounted, shallowRef } from 'vue'
import { getSettings } from '@/api/settings'
import { placeOf, type Place } from '../mapAddress'
import { backgroundOf, type Background } from './background'

// The background the settings choose, null until read; a plain one when they cannot be.
export function useBackground() {
    const background = shallowRef<Background | null>(null)
    const defaultPlace = shallowRef<Place | null>(null)
    const controller = new AbortController()

    onMounted(async () => {
        try {
            const { map_style: address, map_view } = await getSettings(controller.signal)
            defaultPlace.value = placeOf({ at: map_view ?? null })
            background.value = backgroundOf(address)
        } catch {
            if (!controller.signal.aborted) background.value = backgroundOf('')
        }
    })
    onBeforeUnmount(() => controller.abort())

    return { background, defaultPlace }
}
