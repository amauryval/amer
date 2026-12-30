import { onBeforeUnmount, ref, watch, type Ref } from 'vue'

// A panel opened by a button: closed by Escape, which gives the focus back to the button, by a
// click outside and by the focus leaving it.
export function useDismiss(root: Ref<HTMLElement | null>, trigger: Ref<HTMLElement | null>) {
    const isOpen = ref(false)

    const toggle = () => {
        isOpen.value = !isOpen.value
    }

    const isOutside = (target: EventTarget | null) =>
        !(target instanceof Node) || !root.value?.contains(target)

    const closeOnOutside = (event: Event) => {
        if (isOutside(event.target)) isOpen.value = false
    }

    const closeOnFocusOut = (event: FocusEvent) => {
        if (isOutside(event.relatedTarget)) isOpen.value = false
    }

    const closeOnEscape = (event: KeyboardEvent) => {
        if (event.key !== 'Escape') return
        event.preventDefault()
        trigger.value?.focus()
        isOpen.value = false
    }

    const listen = () => {
        document.addEventListener('pointerdown', closeOnOutside)
        document.addEventListener('keydown', closeOnEscape)
    }

    const release = () => {
        document.removeEventListener('pointerdown', closeOnOutside)
        document.removeEventListener('keydown', closeOnEscape)
    }

    // Not every browser focuses a clicked button, and Escape is heard from the focus.
    const toggleFromClick = () => {
        trigger.value?.focus()
        toggle()
    }

    // For a panel inside another one: Escape, heard here first, closes it alone.
    const closeAlone = (event: KeyboardEvent) => {
        if (!isOpen.value) return
        event.stopPropagation()
        trigger.value?.focus()
        isOpen.value = false
    }

    watch(isOpen, (open) => (open ? listen() : release()))
    onBeforeUnmount(release)

    return { isOpen, toggle, toggleFromClick, closeAlone, closeOnFocusOut }
}
