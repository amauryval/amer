// Ties the editor to its MapLibre map: what is drawn, where the view goes, what is listened to.
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import type { Map as MapLibreMap } from 'maplibre-gl'
import { ApiError } from '@/api/http'
import { getExtent } from '@/api/tiles'
import type { FieldDefinition } from '@/api/schema'
import { mapColors, onThemeChange } from '../mapColors'
import { projectionOf } from '../projecting'
import type { Drawing } from './context'
import { addEditLayers, paintEditor } from './editLayers'
import { editTiles } from './editTiles'
import { bindGestures } from './gestures'
import { verticesOf } from './shapes'
import type { Screen } from './snapping'
import { useAround } from './useAround'
import { useGeometryEditor } from './useGeometryEditor'

const FIT = { padding: 40, maxZoom: 15, animate: false }

interface Asked {
    drawing: Drawing
    field: FieldDefinition
    text: () => string
    write: (text: string) => void
}

export function useEditMap({ drawing, field, text, write }: Asked) {
    const projection = projectionOf(field.srid ?? 4326)
    const table = drawing.table()
    const around = useAround({ table, field: field.name, recordId: drawing.recordId }, projection)
    const tiles = editTiles(table, field.name)

    let map: MapLibreMap | undefined
    let screen: Screen | null = null
    let styled = false
    let unbind: (() => void) | undefined
    let late: ReturnType<typeof setTimeout> | undefined
    const controller = new AbortController()
    const kept = drawing.form.place
    // Whether the pointer moved the view before the records' bounds were known.
    const moved = ref(false)

    const editor = useGeometryEditor({
        shape: () => field.shape ?? 'point',
        text,
        held: () => drawing.held(field.name),
        // The text first: the form keeps the records around with the one it holds.
        write: (step) => {
            write(step.text)
            drawing.keep(field.name, step.held)
        },
        around: () => around.records.value,
        status: () => around.status.value,
        covers: around.covers,
        screen: () => screen
    })

    const drawn = computed(() => [
        ...[drawing.recordId()].filter((id) => id !== ''),
        ...editor.view.value.changed.map(({ id }) => id)
    ])

    const paint = () => {
        if (!map || !projection) return
        map.getCanvas().style.cursor = editor.tool.value ? 'crosshair' : ''
        if (styled) paintEditor(map, editor.view.value, projection)
    }

    // The layers of the tiles first: those of the editor go over them.
    const redraw = () => {
        if (!map || !styled) return
        tiles.draw(map, drawn.value)
        addEditLayers(map, mapColors())
        paint()
    }

    const load = () => {
        if (map && styled) tiles.load(map)
    }

    const fit = () => {
        const geometry = editor.view.value.geometry
        if (!map || !projection || !geometry) return
        const positions = verticesOf(geometry)
            .map((position) => projection.toMap(position))
            .filter(([lng, lat]) => Number.isFinite(lng) && Math.abs(lat) <= 90)
        const lngs = positions.map(([lng]) => lng)
        const lats = positions.map(([, lat]) => lat)
        if (positions.length === 0) return
        map.fitBounds(
            [
                [Math.min(...lngs), Math.min(...lats)],
                [Math.max(...lngs), Math.max(...lats)]
            ],
            FIT
        )
    }

    const fitRecords = async () => {
        try {
            const { bounds } = await getExtent(table, field.name, [], controller.signal)
            if (bounds && !moved.value) map?.fitBounds(bounds, FIT)
        } catch (error) {
            // The map stays on the world.
            if (!(error instanceof ApiError) && !controller.signal.aborted) throw error
        }
    }

    const screenOf = (instance: MapLibreMap): Screen | null =>
        projection && {
            pixel: (position) => {
                const [lng, lat] = projection.toMap(position)
                if (!Number.isFinite(lng) || !(Math.abs(lat) <= 90)) return null
                const { x, y } = instance.project([lng, lat])
                return [x, y]
            },
            position: (pixel) => {
                const { lng, lat } = instance.unproject(pixel).wrap()
                const [x, y] = projection.fromMap([lng, lat])
                return Number.isFinite(x) && Number.isFinite(y) ? [x, y] : null
            }
        }

    const keep = (instance: MapLibreMap) => {
        // A map being removed tells nothing more.
        if (controller.signal.aborted) return
        const { lat, lng } = instance.getCenter().wrap()
        kept.value = { zoom: instance.getZoom(), latitude: lat, longitude: lng }
    }

    // A map made again stays where the former one stood, another frames what there is.
    const frame = () => {
        if (kept.value) return
        if (editor.view.value.geometry) fit()
        else if (!drawing.place()) void fitRecords()
    }

    const mapReady = (instance: MapLibreMap) => {
        map = instance
        screen = screenOf(instance)
        unbind = bindGestures(instance, editor)
        instance.on('movestart', (event) => {
            if ('originalEvent' in event && event.originalEvent) moved.value = true
        })
        instance.on('moveend', () => {
            around.look(instance)
            keep(instance)
        })
        frame()
        // Kept from the start: a map never moved is not framed anew either.
        if (editor.view.value.geometry) keep(instance)
        around.look(instance)
        if (tiles.wait > 0) late = setTimeout(load, tiles.wait)
    }

    const styleReady = () => {
        styled = true
        load()
        redraw()
    }

    watch(editor.view, paint)
    watch(
        () => drawn.value.join(),
        () => {
            if (map && styled) tiles.hide(map, drawn.value)
        }
    )
    onBeforeUnmount(onThemeChange(redraw))
    onBeforeUnmount(() => {
        clearTimeout(late)
        controller.abort()
        unbind?.()
    })

    return {
        editor,
        status: around.status,
        projectable: projection !== null,
        mapReady,
        styleReady,
        fit
    }
}
