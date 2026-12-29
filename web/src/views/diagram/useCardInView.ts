import { onMounted } from 'vue'
import { CARD_WIDTH, type Card } from './layout'

const EDGE = 16

interface Context {
    frame: () => HTMLElement | null
    zoom: () => number
    card: (name: string) => Card | undefined
}

// Scrolls the frame of the drawing to a card, at once. Once drawn, the card asked for also has its
// name take the keyboard.
export function useCardInView({ frame, zoom, card }: Context, focused: () => string) {
    const reveal = (name: string) => {
        const shown = frame()
        const found = card(name)
        if (!shown || !found) return
        const x = (found.x + CARD_WIDTH / 2) * zoom()
        const y = found.y * zoom()
        const height = found.height * zoom()
        shown.scrollLeft = x - shown.clientWidth / 2
        // A card taller than the frame shows its head.
        shown.scrollTop =
            height > shown.clientHeight ? y - EDGE : y + height / 2 - shown.clientHeight / 2
    }

    onMounted(() => {
        const name = focused()
        reveal(name)
        const link = frame()?.querySelector<HTMLElement>(`[data-table="${CSS.escape(name)}"] a`)
        link?.focus({ preventScroll: true })
    })

    return { reveal }
}
