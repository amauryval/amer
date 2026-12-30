<script setup lang="ts">
import { computed, type Component } from 'vue'
import {
    Braces,
    Calendar,
    CalendarClock,
    CircleHelp,
    DecimalsArrowRight,
    Files,
    Hash,
    Link2,
    ListChecks,
    MapPin,
    Paperclip,
    Pentagon,
    Shapes,
    Spline,
    ToggleLeft,
    Type,
    Waypoints
} from '@lucide/vue'
import type { FieldType, Shape } from '@/api/schema'
import { kindName } from './fieldKinds'
import { FIELD_HUES } from './iconHues'

const props = defineProps<{ type: FieldType; choices?: boolean; shape?: Shape }>()

const ICONS: Record<FieldType, Component> = {
    text: Type,
    integer: Hash,
    decimal: DecimalsArrowRight,
    boolean: ToggleLeft,
    date: Calendar,
    instant: CalendarClock,
    json: Braces,
    geometry: MapPin,
    relation: Link2,
    relations: Waypoints,
    file: Paperclip,
    files: Files,
    '': CircleHelp
}

const SHAPE_ICONS: Record<Shape, Component> = {
    point: MapPin,
    linestring: Spline,
    polygon: Pentagon,
    geometrycollection: Shapes
}

const name = computed(() => kindName(props.type, props.choices, props.shape))
const icon = computed(() => {
    if (props.shape) return SHAPE_ICONS[props.shape]
    return props.choices ? ListChecks : ICONS[props.type]
})
const hue = computed(() => FIELD_HUES[props.shape ? 'geometry' : props.type])
</script>

<template>
    <span class="inline-flex shrink-0" :class="hue" role="img" :title="name" :aria-label="name">
        <component :is="icon" class="h-4 w-4" aria-hidden="true" />
    </span>
</template>
