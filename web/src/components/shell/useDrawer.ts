import { nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { useMediaQuery } from './useMediaQuery'

const WIDE_SCREEN = '(min-width: 40rem)'

// The sidebar of a phone: a drawer over the page, closed again once the screen is wide enough to
// hold it.
export function useDrawer() {
    const isOpen = ref(false)
    let opener: HTMLElement | null = null

    const open = (event: Event) => {
        opener = event.currentTarget instanceof HTMLElement ? event.currentTarget : null
        isOpen.value = true
    }

    const close = async () => {
        if (!isOpen.value) return
        isOpen.value = false
        await nextTick()
        opener?.focus()
    }

    const closeOnEscape = (event: KeyboardEvent) => {
        if (event.key !== 'Escape' || !isOpen.value) return
        event.preventDefault()
        void close()
    }

    watch(useMediaQuery(WIDE_SCREEN), (isWide) => {
        if (isWide) void close()
    })

    document.addEventListener('keydown', closeOnEscape)
    onBeforeUnmount(() => document.removeEventListener('keydown', closeOnEscape))

    return { isOpen, open, close }
}
