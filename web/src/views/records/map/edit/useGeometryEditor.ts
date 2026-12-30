// The editor of a geometry, in the coordinates of its field: the map only draws it and tells
// where the pointer is, so that what is not moved is never converted.
import { computed, ref, shallowRef } from 'vue'
import type { Shape } from '@/api/schema'
import type { Held } from '../../useHeldChanges'
import type { AroundStatus } from './useAround'
import { draggedTo, handleAt, putOnEdges, startDrag, type Drag, type Handle } from './drag'
import { addDrawn, removePart, removeVertex, turnChanged, type Tool } from './edits'
import {
    geometryFrom,
    membersOf,
    readGeometry,
    vertexAt,
    verticesOf,
    type Geometry,
    type Position,
    type VertexRef
} from './shapes'
import { snapAt, type Pixel, type Screen, type Snap } from './snapping'
import { droppedAt, merged, removedAt, sharedVertices, type Neighbour } from './topology'
import { useHistory, type Value } from './useHistory'
import { useSketch } from './useSketch'

export interface Sources extends Value {
    shape: () => Shape
    around: () => Neighbour[]
    status: () => AroundStatus
    // Whether the records around a position are known.
    covers: (position: Position) => boolean
    // Null until the map is made.
    screen: () => Screen | null
}

const parsed = (held: Held): Neighbour[] => {
    const geometry = geometryFrom(JSON.parse(held.text))
    return geometry ? [{ id: held.id, version: held.version, geometry }] : []
}

const hasPolygon = (geometry: Geometry) =>
    membersOf(geometry).some(({ type }) => type === 'Polygon' || type === 'MultiPolygon')

export function useGeometryEditor(sources: Sources) {
    const snapping = ref(true)
    const topology = ref(false)
    const selected = shallowRef<VertexRef | null>(null)
    const preview = shallowRef<{ geometry: Geometry; changed: Neighbour[] } | null>(null)
    const snapped = shallowRef<Snap | null>(null)
    // A hole drawn outside every polygon.
    const refused = ref(false)
    const sketch = useSketch()
    let pressed: Handle | null = null
    let drag: Drag | null = null

    const giveUp = () => {
        pressed = null
        drag = null
        preview.value = null
        snapped.value = null
    }

    const startTool = (tool: Tool | null) => {
        giveUp()
        selected.value = null
        refused.value = false
        sketch.start(tool === sketch.tool.value ? null : tool)
    }

    const history = useHistory(sources, () => startTool(null))

    const read = computed(() => readGeometry(sources.text(), sources.shape()))
    const geometry = computed(() => (read.value.kind === 'geometry' ? read.value.geometry : null))
    const held = computed(() => sources.held().flatMap(parsed))
    const neighbours = computed(() => merged(sources.around(), held.value))
    const topologyAvailable = computed(
        () => sources.status() !== 'many' && sources.status() !== 'failed'
    )
    const topologyOn = computed(() => topology.value && topologyAvailable.value)
    const linkable = () => (topologyOn.value ? neighbours.value : [])
    // With topological editing on, nothing is changed where the records around are not known yet.
    const holding = (position: Position) => topologyOn.value && !sources.covers(position)
    // What the topological editing ties to the records around, told before anything moves.
    const shared = computed(() =>
        topologyOn.value && geometry.value ? sharedVertices(geometry.value, neighbours.value) : []
    )

    // What the records around become, those back to what they were left out.
    const heldAfter = (changed: Neighbour[]): Held[] =>
        changed.reduce((kept, one) => {
            const before = neighbours.value.find(({ id }) => id === one.id)
            const former = kept.find(({ id }) => id === one.id)
            const original = sources.around().find(({ id }) => id === one.id)
            const text = JSON.stringify(turnChanged(before?.geometry ?? null, one.geometry))
            if (original && JSON.stringify(original.geometry) === text) {
                return kept.filter(({ id }) => id !== one.id)
            }
            return merged(kept, [{ id: one.id, version: former?.version ?? one.version, text }])
        }, sources.held())

    const commit = (next: Geometry | null, changed: Neighbour[] = []) => {
        const text = next ? JSON.stringify(turnChanged(geometry.value, next)) : ''
        selected.value = null
        refused.value = false
        history.record({ text, held: heldAfter(changed) })
    }

    // Where the pointer stands for the field, snapped when something is near.
    const resolve = (pixel: Pixel, own: Position[], skip: string[] = []): Position | null => {
        const screen = sources.screen()
        if (!screen) return null
        const usable = snapping.value && sources.status() !== 'many'
        const around = neighbours.value.filter(({ id }) => !skip.includes(id))
        const targets = around.map((one) => one.geometry)
        snapped.value = usable ? snapAt(pixel, targets, own, screen) : null
        return snapped.value?.position ?? screen.position(pixel)
    }

    const handleNear = (pixel: Pixel, tolerance: number) => {
        const screen = sources.screen()
        if (!screen || !geometry.value || sketch.tool.value) return null
        return handleAt(geometry.value, pixel, screen, tolerance)
    }

    // True when a handle is held: the map must not move under the pointer.
    const press = (pixel: Pixel, tolerance: number) => {
        const handle = handleNear(pixel, tolerance)
        pressed = handle && !holding(handle.at) ? handle : null
        return handle !== null
    }

    const dragTo = (pixel: Pixel) => {
        if (!pressed || !geometry.value) return
        drag ??= startDrag(geometry.value, pressed, topologyOn.value ? neighbours.value : null)
        const linked = drag.links.map(({ neighbour }) => neighbour.id)
        const position = resolve(pixel, drag.own, linked)
        if (position) preview.value = draggedTo(drag, position)
        selected.value = null
    }

    const release = () => {
        const done = preview.value
        const snap = snapped.value
        const linked = drag?.links.map(({ neighbour }) => neighbour.id) ?? []
        giveUp()
        if (!done) return
        const others = linkable().filter(({ id }) => !linked.includes(id))
        const added = snap ? putOnEdges(others, [snap]) : []
        commit(done.geometry, [...done.changed, ...added])
    }

    const drawnVertices = () => [
        ...sketch.points.value,
        ...(geometry.value ? verticesOf(geometry.value) : [])
    ]

    const finish = () => {
        const tool = sketch.tool.value
        if (!tool || !sketch.complete.value) return
        const collection = sources.shape() === 'geometrycollection'
        const next = addDrawn(geometry.value, tool, sketch.points.value, collection)
        const changed = putOnEdges(linkable(), sketch.snaps())
        startTool(null)
        if (next) commit(next, changed)
        else refused.value = true
    }

    // A click or a finger: the next point of a drawing, else the vertex chosen.
    const tap = (pixel: Pixel, tolerance: number) => {
        const screen = sources.screen()
        if (!screen) return
        if (!sketch.tool.value) {
            const handle = handleNear(pixel, tolerance)
            selected.value = handle && !handle.edge ? handle.ref : null
            return
        }
        const position = resolve(pixel, drawnVertices())
        if (position && sketch.add(position, snapped.value, screen, [pixel, tolerance])) finish()
    }

    const hover = (pixel: Pixel) => {
        if (sketch.tool.value) sketch.pointer.value = resolve(pixel, drawnVertices())
    }

    const changedBy = (change: typeof removeVertex, ref: VertexRef) => {
        const current = geometry.value
        const vertex = current && vertexAt(current, ref)
        if (!vertex || holding(vertex)) return
        const next = change(current, ref)
        if (next === current) return
        // A part removed is that of this geometry alone, a vertex that of all who share it.
        if (change === removePart || !topologyOn.value) return commit(next)
        commit(droppedAt(next, vertex), removedAt(linkable(), vertex))
    }

    const removeAt = (pixel: Pixel, tolerance: number) => {
        const handle = handleNear(pixel, tolerance)
        if (handle && !handle.edge) changedBy(removeVertex, handle.ref)
    }

    const removeSelected = () => {
        if (selected.value) changedBy(removeVertex, selected.value)
    }

    const removeSelectedPart = () => {
        if (selected.value) changedBy(removePart, selected.value)
    }

    const removable = (change: typeof removeVertex) =>
        !!geometry.value &&
        !!selected.value &&
        change(geometry.value, selected.value) !== geometry.value

    const sketching = computed(() => sketch.points.value.length > 0)

    // A point of the drawing under way first: by finger there is no other way to take it back.
    const undo = () => {
        if (sketching.value) sketch.back()
        else history.undo()
    }

    const clear = () => {
        startTool(null)
        commit(null)
    }

    const back = () => {
        if (sketch.tool.value) sketch.back()
        else removeSelected()
    }

    const cancel = () => startTool(null)

    const view = computed(() => ({
        geometry: preview.value?.geometry ?? geometry.value,
        changed: merged(held.value, preview.value?.changed ?? []),
        tool: sketch.tool.value,
        points: sketch.points.value,
        pointer: sketch.pointer.value,
        selected:
            selected.value && geometry.value ? vertexAt(geometry.value, selected.value) : undefined,
        snapped: snapped.value,
        // They move with the drag: their marks would stay behind.
        shared: preview.value ? [] : shared.value
    }))

    return {
        read,
        view,
        snapping,
        topology,
        topologyOn,
        topologyAvailable,
        shared,
        refused,
        tool: sketch.tool,
        complete: sketch.complete,
        canUndo: computed(() => sketching.value || history.canUndo.value),
        canRedo: computed(() => !sketching.value && history.canRedo.value),
        canHole: computed(() => !!geometry.value && hasPolygon(geometry.value)),
        canRemoveVertex: computed(() => removable(removeVertex)),
        canRemovePart: computed(() => removable(removePart)),
        undo,
        redo: history.redo,
        clear,
        startTool,
        finish,
        cancel,
        back,
        press,
        dragTo,
        release,
        giveUp,
        tap,
        hover,
        removeAt,
        removeSelected,
        removeSelectedPart
    }
}

export type GeometryEditor = ReturnType<typeof useGeometryEditor>
