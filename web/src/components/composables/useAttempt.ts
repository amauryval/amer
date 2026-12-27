import { ref, type Ref } from 'vue'

interface Source {
    opening: Ref<number>
    // Forgets what the last attempt told.
    clear: () => void
    fail: (error: unknown) => void
}

// One request at a time; a failure about something no longer opened is left aside.
export function useAttempt({ opening, clear, fail }: Source) {
    const busy = ref(false)

    const attempt = async (request: (stillOpen: () => boolean) => Promise<void>) => {
        if (busy.value) return
        busy.value = true
        clear()
        const opened = opening.value
        const stillOpen = () => opening.value === opened
        try {
            await request(stillOpen)
        } catch (error) {
            if (stillOpen()) fail(error)
        }
        busy.value = false
    }

    return { busy, attempt }
}
