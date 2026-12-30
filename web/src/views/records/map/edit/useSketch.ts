// A shape being drawn, before it joins the geometry.
import { computed, ref, shallowRef } from 'vue'
import type { Tool } from './edits'
import { MIN_VERTICES, samePosition, type Position } from './shapes'
import { distance, type Pixel, type Screen, type Snap } from './snapping'

// Two clicks closer than this are one, as those of a double click.
const SAME_PIXELS = 4

const MINIMUM: Record<Tool, number> = {
    Point: MIN_VERTICES.point,
    LineString: MIN_VERTICES.line,
    Polygon: MIN_VERTICES.polygon,
    Hole: MIN_VERTICES.polygon
}

export function useSketch() {
    const tool = ref<Tool | null>(null)
    const points = shallowRef<Position[]>([])
    const pointer = shallowRef<Position | null>(null)
    let snaps: Snap[] = []

    const clear = () => {
        points.value = []
        pointer.value = null
        snaps = []
    }

    const start = (chosen: Tool | null) => {
        clear()
        tool.value = chosen
    }

    // Says whether the drawing ends with this position.
    const add = (
        position: Position,
        snap: Snap | null,
        screen: Screen,
        [pixel, tolerance]: [Pixel, number]
    ): boolean => {
        const near = (other: Position | undefined, gap: number) => {
            const at = other && screen.pixel(other)
            return samePosition(other, position) || (!!at && distance(at, pixel) <= gap)
        }
        const ring = tool.value === 'Polygon' || tool.value === 'Hole'
        if (ring && points.value.length >= MIN_VERTICES.polygon) {
            if (near(points.value[0], tolerance)) return true
        }
        if (near(points.value.at(-1), SAME_PIXELS)) return false
        points.value = [...points.value, position]
        if (snap) snaps.push(snap)
        return tool.value === 'Point'
    }

    const back = () => {
        const dropped = points.value.at(-1)
        points.value = points.value.slice(0, -1)
        snaps = snaps.filter(({ position }) => !samePosition(position, dropped))
    }

    const complete = computed(
        () => tool.value !== null && points.value.length >= MINIMUM[tool.value]
    )

    return { tool, points, pointer, complete, start, add, back, snaps: () => snaps }
}
