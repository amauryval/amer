import { effectScope, ref, shallowRef, type EffectScope } from 'vue'
import { afterEach, vi } from 'vitest'
import type { Map as MapLibreMap } from 'maplibre-gl'
import type { Shape } from '@/api/schema'
import type { Held } from '../../../useHeldChanges'
import type { Place } from '../../../mapAddress'
import type { Drawing, MapForm } from '../context'
import type { AroundStatus } from '../useAround'
import type { Pixel, Screen } from '../snapping'
import type { Position } from '../shapes'
import type { Neighbour } from '../topology'
import type { Step } from '../useHistory'
import { useGeometryEditor } from '../useGeometryEditor'

export interface Given {
    text?: string
    shape?: Shape
    held?: Held[]
    around?: Neighbour[]
    status?: AroundStatus
    covers?: (position: Position) => boolean
}

// One unit of the field is one pixel.
export const screen: Screen = {
    pixel: (position) => [position[0], position[1]],
    position: ([x, y]) => [x, y]
}

// The editor of a field, its text and its held records as refs: a step written sets them.
export const setupEditor = () => {
    let scope: EffectScope | undefined
    afterEach(() => {
        scope?.stop()
        scope = undefined
    })
    return (given: Given = {}) => {
        const text = ref(given.text ?? '')
        const held = shallowRef<Held[]>(given.held ?? [])
        const status = ref<AroundStatus>(given.status ?? 'read')
        const around = given.around ?? []
        const write = vi.fn((step: Step) => {
            text.value = step.text
            held.value = step.held
        })
        scope = effectScope()
        const editor = scope.run(() =>
            useGeometryEditor({
                shape: () => given.shape ?? 'point',
                text: () => text.value,
                held: () => held.value,
                write,
                around: () => around,
                status: () => status.value,
                covers: given.covers ?? (() => true),
                screen: () => screen
            })
        )
        if (!editor) throw new Error('the editor is not made')
        return { text, held, status, write, editor }
    }
}

export interface View {
    west: number
    south: number
    east: number
    north: number
}

export const VIEW: View = { west: 2, south: 48, east: 3, north: 49 }

// A MapLibre map of the calls the editor and its gestures make: the test fires the listeners.
export const fakeMap = (view: View = VIEW) => {
    const container = document.createElement('div')
    const canvas = document.createElement('canvas')
    container.append(canvas)
    const on = vi.fn()
    const off = vi.fn()
    const fitBounds = vi.fn()
    const map = {
        on,
        off,
        getContainer: () => container,
        getCanvas: () => canvas,
        doubleClickZoom: { disable: vi.fn() },
        getCenter: () => ({
            wrap: () => ({ lng: (view.west + view.east) / 2, lat: (view.south + view.north) / 2 })
        }),
        getZoom: () => 5,
        getBounds: () => ({
            getWest: () => view.west,
            getSouth: () => view.south,
            getEast: () => view.east,
            getNorth: () => view.north
        }),
        fitBounds,
        project: ([lng, lat]: number[]) => ({ x: lng, y: lat }),
        unproject: ([x, y]: number[]) => ({ lng: x, lat: y, wrap: () => ({ lng: x, lat: y }) })
    }
    const fire = (name: string, event: object) => {
        for (const [given, handler] of on.mock.calls) if (given === name) handler(event)
    }
    return { map: map as unknown as MapLibreMap, container, canvas, on, off, fire, fitBounds }
}

export const pointer = ([x, y]: Pixel) => ({
    point: { x, y },
    originalEvent: { button: 0, buttons: 1 },
    preventDefault: vi.fn()
})

// The form a map of a geometry field is given, each part a test may change.
export const fakeForm = (given: Partial<MapForm> = {}): MapForm => ({
    full: ref(false),
    place: ref<Place | null>(null),
    sketching: ref(false),
    dirty: () => false,
    fresh: () => false,
    saving: () => false,
    waiting: () => [],
    others: () => 0,
    refused: () => ({ warning: '', error: '', failure: null, problems: [] }),
    save: vi.fn(),
    undo: vi.fn(),
    ...given
})

export const fakeDrawing = (open = ref(''), form = fakeForm()): Drawing => ({
    table: () => 'items',
    recordId: () => '',
    place: () => null,
    open,
    held: () => [],
    keep: vi.fn(),
    form
})
