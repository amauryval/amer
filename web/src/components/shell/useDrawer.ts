import { nextTick, onBeforeUnmount, ref } from 'vue'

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
        if (event.key === 'Escape') void close()
    }

    const wideScreen = window.matchMedia?.(WIDE_SCREEN)
    const closeOnWideScreen = () => {
        if (wideScreen?.matches) void close()
    }

    document.addEventListener('keydown', closeOnEscape)
    wideScreen?.addEventListener('change', closeOnWideScreen)
    onBeforeUnmount(() => {
        document.removeEventListener('keydown', closeOnEscape)
        wideScreen?.removeEventListener('change', closeOnWideScreen)
    })

    return { isOpen, open, close }
}
