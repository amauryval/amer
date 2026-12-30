// A foreign key drawn by pulling the handle of a card onto another card. A press is its click, which comes
// last: what opened before it could be closed by it on a touch screen.
import { onBeforeUnmount, ref, shallowRef } from 'vue'
import type { Point } from './layout'

const PRESS_DISTANCE = 5

// The target is '' when none is chosen.
type Release = (source: string, target: string) => void

const cardAt = ({ clientX, clientY }: PointerEvent): string | null =>
    document
        .elementFromPoint(clientX, clientY)
        ?.closest('[data-table]')
        ?.getAttribute('data-table') ?? null

export function useLinkDrag(area: () => HTMLElement | null, zoom: () => number, release: Release) {
    const source = ref<string | null>(null)
    // Where the pointer is in the diagram, once pulled.
    const pointer = shallowRef<Point | null>(null)
    const over = ref<string | null>(null)

    let pointerId = 0
    let origin: Point = { x: 0, y: 0 }

    const move = (event: PointerEvent) => {
        if (event.pointerId !== pointerId) return
        const distance = Math.hypot(event.clientX - origin.x, event.clientY - origin.y)
        if (!pointer.value && distance < PRESS_DISTANCE) return
        const box = area()?.getBoundingClientRect()
        if (!box) return
        pointer.value = {
            x: (event.clientX - box.left) / zoom(),
            y: (event.clientY - box.top) / zoom()
        }
        const card = cardAt(event)
        over.value = card === source.value ? null : card
    }

    const up = (event: PointerEvent) => {
        if (event.pointerId !== pointerId) return
        const from = source.value
        const pulled = pointer.value !== null
        stop()
        if (from === null || !pulled) return
        const card = cardAt(event)
        if (card !== null) release(from, card === from ? '' : card)
    }

    const abort = (event: PointerEvent) => {
        if (event.pointerId === pointerId) stop()
    }

    const escape = (event: KeyboardEvent) => {
        if (event.key !== 'Escape') return
        event.preventDefault()
        stop()
    }

    function stop() {
        window.removeEventListener('pointermove', move)
        window.removeEventListener('pointerup', up)
        window.removeEventListener('pointercancel', abort)
        window.removeEventListener('keydown', escape, true)
        source.value = null
        pointer.value = null
        over.value = null
    }

    const start = (event: PointerEvent, name: string) => {
        if (event.button !== 0 || source.value !== null) return
        source.value = name
        pointerId = event.pointerId
        origin = { x: event.clientX, y: event.clientY }
        window.addEventListener('pointermove', move)
        window.addEventListener('pointerup', up)
        window.addEventListener('pointercancel', abort)
        window.addEventListener('keydown', escape, true)
    }

    onBeforeUnmount(stop)

    return { source, pointer, over, start }
}
