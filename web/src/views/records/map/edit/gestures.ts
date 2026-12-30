// The mouse, the finger and the keys on the map, told to the editor.
import type { Map as MapLibreMap, MapMouseEvent, MapTouchEvent } from 'maplibre-gl'
import { distance, type Pixel } from './snapping'
import type { GeometryEditor } from './useGeometryEditor'

// A finger is less precise than a mouse: how far a handle is grabbed, and how far a press moves
// before it is a drag.
const coarse = window.matchMedia?.('(pointer: coarse)').matches
export const TOLERANCE = coarse ? 21 : 11
const SLOP = coarse ? 8 : 3

const pixelOf = ({ point }: MapMouseEvent | MapTouchEvent): Pixel => [point.x, point.y]

export const bindGestures = (map: MapLibreMap, editor: GeometryEditor) => {
    const container = map.getContainer()
    // While the form saves.
    const locked = () => container.closest('fieldset:disabled') !== null
    let start: Pixel | null = null
    let moved = false

    const press = (event: MapMouseEvent | MapTouchEvent) => {
        if (locked() || !editor.press(pixelOf(event), TOLERANCE)) return
        event.preventDefault()
        start = pixelOf(event)
        moved = false
    }

    const move = (pixel: Pixel) => {
        if (!start) return
        moved ||= distance(start, pixel) > SLOP
        if (moved) editor.dragTo(pixel)
    }

    const end = () => {
        if (!start) return
        start = null
        editor.release()
    }

    const giveUp = () => {
        start = null
        editor.giveUp()
    }

    const onMouseDown = (event: MapMouseEvent) => {
        if (event.originalEvent.button === 0) press(event)
    }

    // A button released outside the map told it nothing.
    const onMouseMove = (event: MapMouseEvent) => {
        if (!start) editor.hover(pixelOf(event))
        else if (event.originalEvent.buttons === 0) end()
        else move(pixelOf(event))
    }

    const onTouchStart = (event: MapTouchEvent) => {
        if (event.points.length > 1) giveUp()
        else press(event)
    }

    const onTouchMove = (event: MapTouchEvent) => {
        if (event.points.length > 1) return giveUp()
        if (!start) return
        event.preventDefault()
        move(pixelOf(event))
    }

    const onClick = (event: MapMouseEvent) => {
        if (!locked()) editor.tap(pixelOf(event), TOLERANCE)
    }

    const onDoubleClick = (event: MapMouseEvent) => {
        if (!editor.tool.value) return
        event.preventDefault()
        if (!locked()) editor.finish()
    }

    const onMenu = (event: MapMouseEvent) => {
        event.preventDefault()
        if (!locked()) editor.removeAt(pixelOf(event), TOLERANCE)
    }

    const keys: Record<string, () => void> = {
        Enter: editor.finish,
        Backspace: editor.back,
        Escape: editor.cancel
    }

    // The keys of the map itself, not of its buttons.
    const onKey = (event: KeyboardEvent) => {
        const action = keys[event.key]
        if (!action || event.target !== map.getCanvas() || locked()) return
        // Without a drawing to give up, Escape is for what holds the map.
        if (event.key === 'Escape' && !editor.tool.value) return
        event.preventDefault()
        action()
    }

    map.on('mousedown', onMouseDown)
    map.on('mousemove', onMouseMove)
    map.on('mouseup', end)
    map.on('touchstart', onTouchStart)
    map.on('touchmove', onTouchMove)
    map.on('touchend', end)
    map.on('touchcancel', giveUp)
    map.on('click', onClick)
    map.on('dblclick', onDoubleClick)
    map.on('contextmenu', onMenu)
    map.doubleClickZoom.disable()
    container.addEventListener('keydown', onKey)

    return () => {
        map.off('mousedown', onMouseDown)
        map.off('mousemove', onMouseMove)
        map.off('mouseup', end)
        map.off('touchstart', onTouchStart)
        map.off('touchmove', onTouchMove)
        map.off('touchend', end)
        map.off('touchcancel', giveUp)
        map.off('click', onClick)
        map.off('dblclick', onDoubleClick)
        map.off('contextmenu', onMenu)
        container.removeEventListener('keydown', onKey)
    }
}
