import { ref } from 'vue'
import { useAttempt } from './useAttempt'

interface Source {
    // Follows every request, refused or not.
    asked: () => void
    fail: (error: unknown) => void
    clear?: () => void
}

// Asks the server for a work, one at a time; `ask` tells whether it was accepted.
export function useAsk({ asked, fail, clear = () => {} }: Source) {
    const { busy, attempt } = useAttempt({ opening: ref(0), clear, fail })

    const ask = async (request: () => Promise<unknown>): Promise<boolean> => {
        let accepted = false
        await attempt(async () => {
            try {
                await request()
                accepted = true
            } finally {
                asked()
            }
        })
        return accepted
    }

    return { busy, ask }
}
