<script setup lang="ts">
import { computed, onBeforeUnmount, ref } from 'vue'
import { tileTemplate, type Extent } from '@/api/tiles'
import type { Filter } from '@/api/records'
import type { Place } from '../mapAddress'
import { recentChanges } from '../recentChanges'
import type { Background } from './background'
import type { MapContent } from './geometryLayers'
import type { Picked } from './picking'
import TileMap from './TileMap.vue'

// The geometries of one field of a table on the map; made anew for another.
const props = defineProps<{
    table: string
    field: string
    filters: Filter[]
    background: Background
    place: Place | null
    defaultPlace: Place | null
    bounds: Extent['bounds']
    // Changed to ask the tiles again.
    revision: number
    selected: string[]
}>()
defineEmits<{
    place: [place: Place]
    pick: [picked: Picked | null]
    silent: [silent: boolean]
    failed: []
    unsupported: []
}>()

const recent = recentChanges(props.table)

// Once no tile is late any more, they are all asked again.
const waited = ref(0)
const late = recent.wait > 0 ? setTimeout(() => waited.value++, recent.wait) : undefined
onBeforeUnmount(() => clearTimeout(late))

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
</script>

<template>
    <TileMap
        :content="content"
        :background="background"
        :place="place"
        :default-place="defaultPlace"
        allow-default-view
        :bounds="bounds"
        :revision="revision + waited"
        @place="$emit('place', $event)"
        @pick="$emit('pick', $event)"
        @silent="$emit('silent', $event)"
        @failed="$emit('failed')"
        @unsupported="$emit('unsupported')"
    />
</template>
