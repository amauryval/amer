<script setup lang="ts">
import { onBeforeUnmount, ref, watch } from 'vue'
import type { Map as MapLibreMap, MapMouseEvent } from 'maplibre-gl'
import type { Extent } from '@/api/tiles'
import { placeText, type Place } from '../mapAddress'
import { updateSettings } from '@/api/settings'
import { readFailure } from '@/api/http'
import { useToast } from '@/components/composables/useToast'
import { errorText, t } from '@/i18n/text'
import type { Background } from './background'
import BaseMap from './BaseMap.vue'
import {
    drawLayers,
    geometryLayerIds,
    loadTiles,
    MAX_ZOOM,
    type MapContent
} from './geometryLayers'
import { mapColors, onThemeChange } from './mapColors'
import { hitsOf, pickOf, type Picked } from './picking'

// The vector tiles of one geometry on the map; made anew for another.
const props = defineProps<{
    content: MapContent
    background: Background
    place: Place | null
    defaultPlace?: Place | null
    allowDefaultView?: boolean
    bounds: Extent['bounds']
    // Changed to ask the tiles again.
    revision: number
}>()
const emit = defineEmits<{
    place: [place: Place]
    pick: [picked: Picked | null]
    silent: [silent: boolean]
    failed: []
    unsupported: []
}>()

// A finger is less precise than a mouse.
const TOLERANCE = window.matchMedia?.('(pointer: coarse)').matches ? 16 : 6
const FIT = { padding: 40, maxZoom: 15, animate: false }

let map: MapLibreMap | undefined
let styled = false
const ready = ref(false)
const savingView = ref(false)
const { pushToast } = useToast()

const saveDefaultView = async () => {
    if (!map || savingView.value) return
    const { lat, lng } = map.getCenter().wrap()
    savingView.value = true
    try {
        await updateSettings({
            map_view: placeText({ latitude: lat, longitude: lng, zoom: map.getZoom() })
        })
        pushToast(t('settings.savedMapView'))
    } catch (error) {
        pushToast(errorText(readFailure(error)), 'failed')
    } finally {
        savingView.value = false
    }
}
// A place of the address, or of what is shown once framed: only then is it kept.
let placed = props.place !== null

const draw = () => {
    if (map && styled) drawLayers(map, props.content, mapColors())
}

const load = () => {
    if (map && styled) loadTiles(map, props.content)
}

const styleReady = () => {
    styled = true
    load()
    draw()
}

const fit = () => {
    if (!map || placed || !props.bounds) return
    placed = true
    map.fitBounds(props.bounds, FIT)
}

const click = (instance: MapLibreMap, { point, lngLat }: MapMouseEvent) => {
    if (!styled) return
    const features = instance.queryRenderedFeatures(
        [
            [point.x - TOLERANCE, point.y - TOLERANCE],
            [point.x + TOLERANCE, point.y + TOLERANCE]
        ],
        { layers: geometryLayerIds(instance) }
    )
    const hits = hitsOf(features, [lngLat.lng, lngLat.lat], props.content.naming)
    const picked = pickOf(hits, instance.getZoom(), MAX_ZOOM)
    if (picked?.kind === 'zoom') instance.easeTo({ center: picked.at, zoom: picked.zoom })
    else emit('pick', picked)
}

const mapReady = (instance: MapLibreMap) => {
    map = instance
    ready.value = true
    instance.on('click', (event) => click(instance, event))
    instance.on('moveend', (event) => {
        if (!placed && !('originalEvent' in event && event.originalEvent)) return
        placed = true
        const { lat, lng } = instance.getCenter().wrap()
        emit('place', { zoom: instance.getZoom(), latitude: lat, longitude: lng })
    })
    instance.on('error', (event) => {
        const source = 'sourceId' in event ? event.sourceId : undefined
        if (typeof source === 'string' && source.startsWith('amer-')) emit('failed')
    })
    fit()
}

// As one string: the same addresses given anew ask nothing.
watch(() => `${props.content.records} ${props.revision}`, load)
watch(() => props.content.selected.join(), draw)
watch(() => props.bounds, fit)
onBeforeUnmount(onThemeChange(draw))
</script>

<template>
    <BaseMap
        :background="background"
        :place="place"
        :default-place="defaultPlace"
        @map-ready="mapReady"
        @style-ready="styleReady"
        @silent="emit('silent', $event)"
        @unsupported="emit('unsupported')"
    />
    <button
        v-if="allowDefaultView && ready"
        type="button"
        class="btn btn-sm self-start m-2"
        :disabled="savingView"
        @click="saveDefaultView"
    >
        {{ t('settings.useMapView') }}
    </button>
</template>
