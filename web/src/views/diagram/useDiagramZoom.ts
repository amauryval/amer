// How large the diagram is drawn, kept by the browser.
import { nextTick, onBeforeUnmount, onMounted, ref } from 'vue'
import { readStored, writeStored } from '@/components/shell/storage'

const KEY = 'amer.diagram.zoom'
const MIN = 0.25
const MAX = 1.5
const STEPS = [MIN, 0.33, 0.5, 0.67, 0.8, 0.9, 1, 1.1, 1.25, MAX]
const WHEEL_MOST = 50
const WHEEL_PACE = 0.004

const within = (value: number) => Math.min(MAX, Math.max(MIN, value))

const stored = () => {
    const value = Number(readStored(KEY) ?? 1)
    return Number.isFinite(value) && value > 0 ? within(value) : 1
}

interface Size {
    width: number
    height: number
}

export function useDiagramZoom(frame: () => HTMLElement | null, size: () => Size) {
    const zoom = ref(stored())

    // The point of the frame given, its centre by default, stays on what it shows.
    const zoomTo = async (value: number, at?: { x: number; y: number }) => {
        const shown = frame()
        const former = zoom.value
        const next = within(value)
        if (next === former) return
        zoom.value = next
        writeStored(KEY, String(next))
        if (!shown) return
        const { x, y } = at ?? { x: shown.clientWidth / 2, y: shown.clientHeight / 2 }
        const left = ((shown.scrollLeft + x) / former) * next - x
        const top = ((shown.scrollTop + y) / former) * next - y
        await nextTick()
        shown.scrollLeft = left
        shown.scrollTop = top
    }

    const zoomIn = () => zoomTo(STEPS.find((step) => step > zoom.value + 0.001) ?? MAX)
    const zoomOut = () =>
        zoomTo([...STEPS].reverse().find((step) => step < zoom.value - 0.001) ?? MIN)
    const actualSize = () => zoomTo(1)

    // All the cards at once, never larger than they are.
    const fit = async () => {
        const shown = frame()
        if (!shown || shown.clientWidth === 0) return
        const { width, height } = size()
        await zoomTo(Math.min(1, shown.clientWidth / width, shown.clientHeight / height))
        shown.scrollLeft = 0
        shown.scrollTop = 0
    }

    const wheel = (event: WheelEvent) => {
        const shown = frame()
        if (!shown || !(event.ctrlKey || event.metaKey)) return
        event.preventDefault()
        const delta = Math.min(WHEEL_MOST, Math.max(-WHEEL_MOST, event.deltaY))
        const box = shown.getBoundingClientRect()
        void zoomTo(zoom.value * Math.exp(-delta * WHEEL_PACE), {
            x: event.clientX - box.left - shown.clientLeft,
            y: event.clientY - box.top - shown.clientTop
        })
    }

    let listened: HTMLElement | null = null
    onMounted(() => {
        listened = frame()
        listened?.addEventListener('wheel', wheel, { passive: false })
    })
    onBeforeUnmount(() => listened?.removeEventListener('wheel', wheel))

    return { zoom, zoomIn, zoomOut, actualSize, fit }
}
