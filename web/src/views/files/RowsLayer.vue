<script setup lang="ts">
import { onBeforeUnmount, watch } from 'vue'
import type { GeoJSONSource, Map as MapLibreMap, MapMouseEvent } from 'maplibre-gl'
import type { Background } from '@/views/records/map/background'
import BaseMap from '@/views/records/map/BaseMap.vue'
import { layersOf, MAX_ZOOM } from '@/views/records/map/geometryLayers'
import { mapColors, onThemeChange } from '@/views/records/map/mapColors'
import { hitsOf, pickOf } from '@/views/records/map/picking'
import type { Bounds, RowFeature } from './rowFeatures'

// The geometries given, framed, on a map; a click tells the rows under it.
const props = defineProps<{
    background: Background
    features: RowFeature[]
    bounds: Bounds | null
    selected: string[]
}>()
const emit = defineEmits<{ pick: [ids: string[]]; silent: [silent: boolean]; unsupported: [] }>()

const SOURCE = 'amer-rows'
// A finger is less precise than a mouse.
const TOLERANCE = window.matchMedia?.('(pointer: coarse)').matches ? 16 : 6
const FIT = { padding: 40, maxZoom: 15, animate: false }

let map: MapLibreMap | undefined
let styled = false

const layers = () =>
    layersOf(SOURCE, { changedIds: [], hidden: [], selected: props.selected }, mapColors())

const draw = () => {
    if (!map || !styled) return
    const data = { type: 'FeatureCollection' as const, features: props.features }
    const source = map.getSource<GeoJSONSource>(SOURCE)
    if (source) source.setData(data)
    else map.addSource(SOURCE, { type: 'geojson', data })
    for (const layer of layers()) {
        if (map.getLayer(layer.id)) map.removeLayer(layer.id)
        map.addLayer(layer)
    }
    if (map.getLayer('amer-plain')) {
        map.setPaintProperty('amer-plain', 'background-color', mapColors().plain)
    }
}

const fit = () => {
    if (map && props.bounds) map.fitBounds(props.bounds, FIT)
}

const click = (instance: MapLibreMap, { point, lngLat }: MapMouseEvent) => {
    if (!styled) return
    const found = instance.queryRenderedFeatures(
        [
            [point.x - TOLERANCE, point.y - TOLERANCE],
            [point.x + TOLERANCE, point.y + TOLERANCE]
        ],
        { layers: layers().map(({ id }) => id) }
    )
    const picked = pickOf(hitsOf(found, [lngLat.lng, lngLat.lat]), instance.getZoom(), MAX_ZOOM)
    emit('pick', picked?.kind === 'records' ? picked.ids : [])
}

const mapReady = (instance: MapLibreMap) => {
    map = instance
    instance.on('click', (event) => click(instance, event))
    fit()
}

const styleReady = () => {
    styled = true
    draw()
}

watch(() => props.features, draw)
watch(() => props.selected.join(), draw)
watch(() => JSON.stringify(props.bounds), fit)
onBeforeUnmount(onThemeChange(draw))
</script>

<template>
    <BaseMap
        :background="background"
        :place="null"
        @map-ready="mapReady"
        @style-ready="styleReady"
        @silent="emit('silent', $event)"
        @unsupported="emit('unsupported')"
    />
</template>
