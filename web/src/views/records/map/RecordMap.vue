<script setup lang="ts">
import { computed, onBeforeUnmount, watch } from 'vue'
import type { Map as MapLibreMap, MapMouseEvent } from 'maplibre-gl'
import type { Extent } from '@/api/tiles'
import { tileTemplate } from '@/api/tiles'
import type { Filter } from '@/api/records'
import type { Place } from '../mapAddress'
import { recentChanges } from '../recentChanges'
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

// The geometries of one field of a table on the map; made anew for another.
const props = defineProps<{
    table: string
    field: string
    filters: Filter[]
    background: Background
    place: Place | null
    bounds: Extent['bounds']
    // Changed to ask the tiles again.
    revision: number
    selected: string[]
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
let late: ReturnType<typeof setTimeout> | undefined
// A place of the address, or of the records once shown: only then is it kept.
let placed = props.place !== null

const recent = recentChanges(props.table)

const content = computed((): MapContent => {
    const among: Filter[] = recent.ids.map((value) => ({ field: 'id', operator: 'in', value }))
    const tiles = (filters: Filter[]) => tileTemplate(props.table, props.field, filters)
    return {
        field: props.field,
        records: tiles(props.filters),
        changed: among.length > 0 ? tiles([...props.filters, ...among]) : null,
        changedIds: recent.ids,
        hidden: [],
        selected: props.selected
    }
})

const draw = () => {
    if (map && styled) drawLayers(map, content.value, mapColors())
}

const load = () => {
    if (map && styled) loadTiles(map, content.value)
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
    const hits = hitsOf(features, [lngLat.lng, lngLat.lat])
    const picked = pickOf(hits, instance.getZoom(), MAX_ZOOM)
    if (picked?.kind === 'zoom') instance.easeTo({ center: picked.at, zoom: picked.zoom })
    else emit('pick', picked)
}

const mapReady = (instance: MapLibreMap) => {
    map = instance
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
    if (recent.wait > 0) late = setTimeout(load, recent.wait)
    fit()
}

watch(() => [content.value.records, props.revision], load)
watch(() => props.selected.join(), draw)
watch(() => props.bounds, fit)
onBeforeUnmount(onThemeChange(draw))
onBeforeUnmount(() => clearTimeout(late))
</script>

<template>
    <BaseMap
        :background="background"
        :place="place"
        @map-ready="mapReady"
        @style-ready="styleReady"
        @silent="emit('silent', $event)"
        @unsupported="emit('unsupported')"
    />
</template>
