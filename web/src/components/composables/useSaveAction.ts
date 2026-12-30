// When a form can be saved, and Ctrl+S / Cmd+S saving it.
import { computed, onMounted, onUnmounted } from 'vue'

interface SaveState {
    dirty: boolean
    saving: boolean
    blocked?: boolean
    // What is not created yet is saved even unchanged.
    fresh?: boolean
}

export function useSaveAction(
    state: () => SaveState,
    save: () => void,
    // The dialog holding the action, for a form worked on in one.
    holder: () => Element | null = () => null
) {
    const savable = computed(() => {
        const { dirty, saving, blocked, fresh } = state()
        return !saving && !blocked && (dirty || !!fresh)
    })

    const saveOnShortcut = (event: KeyboardEvent) => {
        if (event.key.toLowerCase() !== 's' || !(event.ctrlKey || event.metaKey)) return
        // A dialog over the form keeps the key from it.
        const dialogs = [...document.querySelectorAll('[role="dialog"]')]
        if (dialogs.some((dialog) => dialog !== holder())) return
        event.preventDefault()
        if (savable.value) save()
    }

    onMounted(() => window.addEventListener('keydown', saveOnShortcut))
    onUnmounted(() => window.removeEventListener('keydown', saveOnShortcut))

    return { savable }
}
