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
    Paperclip,
    ToggleLeft,
    Type,
    Waypoints
} from '@lucide/vue'
import type { FieldType } from '@/api/schema'
import { kindName } from './fieldKinds'

const props = defineProps<{ type: FieldType; choices?: boolean }>()

const ICONS: Record<FieldType, Component> = {
    text: Type,
    integer: Hash,
    decimal: DecimalsArrowRight,
    boolean: ToggleLeft,
    date: Calendar,
    instant: CalendarClock,
    json: Braces,
    relation: Link2,
    relations: Waypoints,
    file: Paperclip,
    files: Files,
    '': CircleHelp
}

const name = computed(() => kindName(props.type, props.choices))
const icon = computed(() => (props.choices ? ListChecks : ICONS[props.type]))
</script>

<template>
    <span
        class="inline-flex shrink-0 text-base-content/60"
        role="img"
        :title="name"
        :aria-label="name"
    >
        <component :is="icon" class="h-3.5 w-3.5" aria-hidden="true" />
    </span>
</template>
