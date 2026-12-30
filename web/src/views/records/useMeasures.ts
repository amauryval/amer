// The measures of the geometry asked about, read while one is.
import { onBeforeUnmount, ref, shallowRef, watch } from 'vue'
import { measureGeometry, type Measures } from '@/api/geometry'
import { toFailure, type Failure } from '@/api/http'
import type { Geometry } from './map/edit/shapes'

export interface Measured {
    srid: number
    geometry: Geometry
}

export function useMeasures(asked: () => Measured | null) {
    const measures = shallowRef<Measures | null>(null)
    const failure = shallowRef<Failure | null>(null)
    const loading = ref(false)
    let underWay: AbortController | null = null

    const stop = () => {
        underWay?.abort()
        underWay = null
    }

    const read = async ({ srid, geometry }: Measured) => {
        const controller = new AbortController()
        underWay = controller
        try {
            const answer = await measureGeometry(srid, geometry, controller.signal)
            if (underWay !== controller) return
            measures.value = answer
        } catch (error) {
            if (underWay !== controller) return
            failure.value = toFailure(error)
        }
        loading.value = false
    }

    watch(
        () => JSON.stringify(asked()),
        () => {
            stop()
            measures.value = null
            failure.value = null
            const wanted = asked()
            loading.value = wanted !== null
            if (wanted) void read(wanted)
        },
        { immediate: true }
    )
    onBeforeUnmount(stop)

    return { measures, failure, loading }
}
