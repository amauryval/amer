// A card moved by its head with a pointer, or by the arrows from its name.
import { nextTick, onBeforeUnmount, ref } from 'vue'
import type { Card, Point } from './layout'
import type { DiagramPlaces } from './useDiagramPlaces'

const PRESS_DISTANCE = 5
const GRID = 8
const STEP = 16
const LIMIT = 100_000
const KEYS_PAUSE_MS = 500

const STEPS: Record<string, Point> = {
    ArrowUp: { x: 0, y: -STEP },
    ArrowDown: { x: 0, y: STEP },
    ArrowLeft: { x: -STEP, y: 0 },
    ArrowRight: { x: STEP, y: 0 }
}

interface Drag {
    name: string
    pointerId: number
    origin: Point
    client: Point
    // From the corner of the card to the pointer, in the diagram.
    grip: Point
    moved: boolean
    given: boolean
}

interface Context {
    area: () => HTMLElement | null
    zoom: () => number
    card: (name: string) => Card | undefined
    places: DiagramPlaces
}

const within = (value: number) => Math.min(LIMIT, Math.max(0, value))

const snapped = (value: number) => within(Math.round(value / GRID) * GRID)

// A card moved by the keyboard stays in sight.
const keepInSight = async (target: EventTarget | null) => {
    await nextTick()
    if (target instanceof Element && typeof target.scrollIntoView === 'function') {
        target.scrollIntoView({ block: 'nearest', inline: 'nearest' })
    }
}

// The click ending a drag opens nothing.
const swallowClick = () => {
    const swallow = (event: Event) => {
        event.preventDefault()
        event.stopPropagation()
    }
    window.addEventListener('click', swallow, true)
    setTimeout(() => window.removeEventListener('click', swallow, true))
}

export function useCardMove({ area, zoom, card, places }: Context) {
    const moving = ref<string | null>(null)

    let drag: Drag | null = null
    let keyed: ReturnType<typeof setTimeout> | null = null

    const pointOf = ({ x, y }: Point): Point => {
        const box = area()?.getBoundingClientRect()
        return { x: (x - (box?.left ?? 0)) / zoom(), y: (y - (box?.top ?? 0)) / zoom() }
    }

    const follow = () => {
        if (!drag?.moved || drag.given) return
        const at = pointOf(drag.client)
        places.move(drag.name, {
            x: snapped(at.x - drag.grip.x),
            y: snapped(at.y - drag.grip.y)
        })
    }

    const move = (event: PointerEvent) => {
        if (!drag || drag.given || event.pointerId !== drag.pointerId) return
        drag.client = { x: event.clientX, y: event.clientY }
        const distance = Math.hypot(event.clientX - drag.origin.x, event.clientY - drag.origin.y)
        if (!drag.moved) {
            if (distance < PRESS_DISTANCE) return
            drag.moved = true
            moving.value = drag.name
            places.begin()
        }
        follow()
    }

    const giveUp = () => {
        if (!drag || drag.given) return
        drag.given = true
        moving.value = null
        if (drag.moved) places.drop()
    }

    const up = (event: PointerEvent) => {
        if (!drag || event.pointerId !== drag.pointerId) return
        if (drag.moved) {
            swallowClick()
            if (!drag.given) places.keep()
        }
        stop()
    }

    const abort = (event: PointerEvent) => {
        if (event.pointerId !== drag?.pointerId) return
        giveUp()
        stop()
    }

    const escape = (event: KeyboardEvent) => {
        if (event.key !== 'Escape') return
        event.preventDefault()
        giveUp()
    }

    function stop() {
        window.removeEventListener('pointermove', move)
        window.removeEventListener('pointerup', up)
        window.removeEventListener('pointercancel', abort)
        window.removeEventListener('keydown', escape, true)
        window.removeEventListener('scroll', follow, true)
        drag = null
        moving.value = null
    }

    const flush = () => {
        if (keyed === null) return
        clearTimeout(keyed)
        keyed = null
        moving.value = null
        places.keep()
    }

    const start = (event: PointerEvent, name: string) => {
        if (!places.readable.value || event.button !== 0 || drag) return
        if (event.target instanceof Element && event.target.closest('button')) return
        const held = card(name)
        if (!held) return
        flush()
        const client = { x: event.clientX, y: event.clientY }
        const at = pointOf(client)
        drag = {
            name,
            pointerId: event.pointerId,
            origin: client,
            client,
            grip: { x: at.x - held.x, y: at.y - held.y },
            moved: false,
            given: false
        }
        window.addEventListener('pointermove', move)
        window.addEventListener('pointerup', up)
        window.addEventListener('pointercancel', abort)
        window.addEventListener('keydown', escape, true)
        window.addEventListener('scroll', follow, true)
    }

    const nudge = (event: KeyboardEvent, name: string) => {
        const step = STEPS[event.key]
        const held = card(name)
        if (!step || !held || !places.readable.value || drag) return
        if (event.ctrlKey || event.metaKey || event.altKey || event.shiftKey) return
        event.preventDefault()
        if (keyed === null) places.begin()
        else clearTimeout(keyed)
        moving.value = name
        places.move(name, { x: within(held.x + step.x), y: within(held.y + step.y) })
        keyed = setTimeout(flush, KEYS_PAUSE_MS)
        void keepInSight(event.target)
    }

    onBeforeUnmount(() => {
        giveUp()
        stop()
        flush()
    })

    return { moving, start, nudge }
}
