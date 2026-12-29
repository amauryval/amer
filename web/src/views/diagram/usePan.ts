// The empty ground dragged with the mouse to go about; a finger scrolls by itself.
import { onBeforeUnmount } from 'vue'

export function usePan(frame: () => HTMLElement | null) {
    let pointerId = 0
    let origin = { x: 0, y: 0, left: 0, top: 0 }

    const move = (event: PointerEvent) => {
        const shown = frame()
        if (!shown || event.pointerId !== pointerId) return
        shown.scrollLeft = origin.left - (event.clientX - origin.x)
        shown.scrollTop = origin.top - (event.clientY - origin.y)
    }

    const end = (event: PointerEvent) => {
        if (event.pointerId === pointerId) stop()
    }

    function stop() {
        window.removeEventListener('pointermove', move)
        window.removeEventListener('pointerup', end)
        window.removeEventListener('pointercancel', end)
    }

    const pan = (event: PointerEvent) => {
        const shown = frame()
        const { target } = event
        if (!shown || event.pointerType !== 'mouse' || event.button !== 0) return
        if (!(target instanceof Element) || target.closest('[data-table]')) return
        // A press on a scrollbar is its own.
        const bar = event.offsetX > shown.clientWidth || event.offsetY > shown.clientHeight
        if (target === shown && bar) return
        event.preventDefault()
        stop()
        pointerId = event.pointerId
        origin = {
            x: event.clientX,
            y: event.clientY,
            left: shown.scrollLeft,
            top: shown.scrollTop
        }
        window.addEventListener('pointermove', move)
        window.addEventListener('pointerup', end)
        window.addEventListener('pointercancel', end)
    }

    onBeforeUnmount(stop)

    return { pan }
}
