<script setup lang="ts">
import { onBeforeUnmount, onMounted, useTemplateRef } from 'vue'
import * as maplibregl from 'maplibre-gl'
import workerUrl from 'maplibre-gl/dist/maplibre-gl-worker.mjs?url'
import 'maplibre-gl/dist/maplibre-gl.css'
import { t } from '@/i18n/text'
import type { Place } from '../mapAddress'
import { plainStyle, styleOf, type Background } from './background'
import { MAX_ZOOM } from './geometryLayers'
import { mapColors } from './mapColors'

// A MapLibre map over its background; a plain one when that one does not answer.
const props = defineProps<{
    background: Background
    place: Place | null
    defaultPlace?: Place | null
}>()
const emit = defineEmits<{
    'map-ready': [map: maplibregl.Map]
    'style-ready': [map: maplibregl.Map]
    silent: [silent: boolean]
    unsupported: []
}>()

const STYLE_WAIT_MS = 10_000
const WORLD: Place = { zoom: 1, latitude: 20, longitude: 0 }

const container = useTemplateRef<HTMLDivElement>('container')
let map: maplibregl.Map | undefined
let waiting: ReturnType<typeof setTimeout> | undefined

const create = (element: HTMLElement) => {
    const { zoom, latitude, longitude } = props.place ?? props.defaultPlace ?? WORLD
    maplibregl.setWorkerUrl(workerUrl)
    return new maplibregl.Map({
        container: element,
        style: styleOf(props.background, mapColors().plain),
        center: [longitude, latitude],
        zoom,
        maxZoom: MAX_ZOOM,
        dragRotate: false,
        pitchWithRotate: false,
        touchPitch: false,
        attributionControl: false,
        locale: {
            'Map.Title': t('map.canvas'),
            'NavigationControl.ZoomIn': t('map.zoomIn'),
            'NavigationControl.ZoomOut': t('map.zoomOut'),
            'AttributionControl.ToggleAttribution': t('map.attribution')
        }
    })
}

const watchBackground = (instance: maplibregl.Map) => {
    let styled = false
    // One tile received: the background answers, a missing one elsewhere says nothing.
    let answered = false
    const fallBack = () => {
        clearTimeout(waiting)
        styled = true
        emit('silent', true)
        instance.setStyle(plainStyle(mapColors().plain), { diff: false })
    }
    waiting = setTimeout(fallBack, STYLE_WAIT_MS)
    instance.on('style.load', () => {
        styled = true
        clearTimeout(waiting)
        emit('style-ready', instance)
    })
    instance.on('sourcedata', (event) => {
        if (!event.tile || event.sourceId.startsWith('amer-') || answered) return
        answered = true
        emit('silent', false)
    })
    instance.on('error', (event) => {
        const source = 'sourceId' in event ? event.sourceId : undefined
        if (typeof source === 'string') {
            if (!source.startsWith('amer-') && !answered) emit('silent', true)
        } else if (!styled) fallBack()
    })
}

onMounted(() => {
    if (!container.value) return
    try {
        map = create(container.value)
    } catch {
        return emit('unsupported')
    }
    map.touchZoomRotate.disableRotation()
    map.keyboard.disableRotation()
    map.addControl(new maplibregl.NavigationControl({ showCompass: false }), 'top-right')
    map.addControl(
        new maplibregl.AttributionControl({
            compact: false,
            customAttribution: props.background.attribution
        }),
        'bottom-right'
    )
    map.addControl(new maplibregl.ScaleControl({ maxWidth: 80 }), 'bottom-left')
    watchBackground(map)
    emit('map-ready', map)
})

onBeforeUnmount(() => {
    clearTimeout(waiting)
    map?.remove()
})
</script>

<template>
    <!-- isolate: the controls never rise above what is laid over the map. -->
    <div class="relative isolate min-h-0 min-w-0 flex-1 overflow-hidden">
        <!-- MapLibre sets its own position on its container: the size comes from the parent. -->
        <div class="absolute inset-0">
            <div ref="container" class="h-full w-full" />
        </div>
    </div>
</template>

<style scoped>
:deep(.maplibregl-ctrl-attrib),
:deep(.maplibregl-ctrl-scale) {
    background: color-mix(in oklab, var(--color-base-100) 85%, transparent);
    color: var(--color-base-content);
    border-color: var(--color-base-content);
}

:deep(.maplibregl-ctrl-attrib a) {
    color: inherit;
    text-decoration: underline;
}
</style>
