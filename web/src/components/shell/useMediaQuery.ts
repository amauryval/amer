import { onBeforeUnmount, ref } from 'vue'

// Whether the screen answers a media query, followed as it changes.
export function useMediaQuery(media: string) {
    const query = window.matchMedia?.(media)
    const matches = ref(query?.matches ?? false)
    const read = () => {
        matches.value = query?.matches ?? false
    }

    query?.addEventListener('change', read)
    onBeforeUnmount(() => query?.removeEventListener('change', read))

    return matches
}
