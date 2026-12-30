// A part of the page shown over the whole of it, and put back in its place.
import { onBeforeUnmount, onMounted, watch, type Ref } from 'vue'
import { useDialogFocus } from '@/components/composables/useDialogFocus'

export function useFullScreen(root: Ref<HTMLElement | null>, full: Ref<boolean>) {
    const { isTop } = useDialogFocus(root, () => full.value)

    const toggle = () => {
        full.value = !full.value
    }

    // An element that is moved loses the focus.
    watch(
        full,
        (now) => {
            if (!now) root.value?.focus()
        },
        { flush: 'post' }
    )

    // The map takes the key first, for a drawing under way, and so does a dialog over this one.
    const leaveOnEscape = (event: KeyboardEvent) => {
        if (event.key !== 'Escape' || event.defaultPrevented || !isTop()) return
        event.preventDefault()
        full.value = false
    }

    onMounted(() => document.addEventListener('keydown', leaveOnEscape))
    onBeforeUnmount(() => document.removeEventListener('keydown', leaveOnEscape))

    return { toggle }
}
