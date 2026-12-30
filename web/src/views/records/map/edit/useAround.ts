// The records around, read exactly by the rectangle in view, which the drawing snaps to.
import { onBeforeUnmount, ref, shallowRef } from 'vue'
import type { Map as MapLibreMap } from 'maplibre-gl'
import { ApiError } from '@/api/http'
import { idOf, listRecords, versionOf, type RecordData } from '@/api/records'
import type { Projection } from '../projecting'
import { geometryFrom, type Position } from './shapes'
import type { Neighbour } from './topology'

export type AroundStatus = 'reading' | 'read' | 'many' | 'failed'

export const AROUND_LIMIT = 2000
const WAIT_MS = 300
// A rectangle of degrees is curved in the field's coordinates: its edges are sampled.
const SAMPLES = 8

interface Asked {
    table: string
    field: string
    recordId: () => string
}

type Rectangle = [number, number, number, number]

// xmin, ymin, xmax, ymax of the view in the field's coordinates, null when none can be told.
const rectangleOf = (map: MapLibreMap, projection: Projection): Rectangle | null => {
    const bounds = map.getBounds()
    const [west, south] = [bounds.getWest(), bounds.getSouth()]
    const [width, height] = [bounds.getEast() - west, bounds.getNorth() - south]
    const xs: number[] = []
    const ys: number[] = []
    for (let i = 0; i <= SAMPLES; i++) {
        const lng = west + (width * i) / SAMPLES
        const lat = south + (height * i) / SAMPLES
        const edges: [number, number][] = [
            [lng, south],
            [lng, south + height],
            [west, lat],
            [west + width, lat]
        ]
        for (const edge of edges) {
            const [x, y] = projection.fromMap(edge)
            if (!Number.isFinite(x) || !Number.isFinite(y)) continue
            xs.push(x)
            ys.push(y)
        }
    }
    if (xs.length === 0) return null
    return [Math.min(...xs), Math.min(...ys), Math.max(...xs), Math.max(...ys)]
}

export function useAround(asked: Asked, projection: Projection | null) {
    const records = shallowRef<Neighbour[]>([])
    const status = ref<AroundStatus>('reading')
    // The rectangle the records were last read in.
    let area: Rectangle | null = null
    let underWay: AbortController | null = null
    let waiting: ReturnType<typeof setTimeout> | undefined

    const neighbourOf = (item: RecordData): Neighbour[] => {
        const geometry = geometryFrom(item[asked.field])
        const id = idOf(item)
        if (!geometry || id === asked.recordId()) return []
        return [{ id, version: versionOf(item), geometry }]
    }

    const read = async (map: MapLibreMap) => {
        const controller = new AbortController()
        underWay = controller
        const rectangle = projection && rectangleOf(map, projection)
        try {
            const value = rectangle?.join() ?? ''
            const filters = [{ field: asked.field, operator: 'bbox' as const, value }]
            const page = rectangle
                ? await listRecords(
                      asked.table,
                      { limit: AROUND_LIMIT, filters },
                      controller.signal
                  )
                : { items: [], next: null }
            if (underWay !== controller) return
            area = page.next === null ? rectangle : null
            status.value = page.next === null ? 'read' : 'many'
            records.value = page.next === null ? page.items.flatMap(neighbourOf) : []
        } catch (error) {
            if (underWay !== controller) return
            if (!(error instanceof ApiError)) throw error
            area = null
            status.value = 'failed'
            records.value = []
        }
    }

    const stop = () => {
        clearTimeout(waiting)
        underWay?.abort()
        underWay = null
    }

    // The former records stay until the answer.
    const look = (map: MapLibreMap) => {
        stop()
        status.value = 'reading'
        waiting = setTimeout(() => void read(map), WAIT_MS)
    }

    // Whether the records around a position are known, those of the last answer while another comes.
    const covers = ([x = NaN, y = NaN]: Position) =>
        area !== null && x >= area[0] && y >= area[1] && x <= area[2] && y <= area[3]

    onBeforeUnmount(stop)

    return { records, status, look, covers }
}
