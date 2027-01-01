<script setup lang="ts">
import { computed } from 'vue'
import {
    Check,
    CircleMinus,
    Donut,
    Eraser,
    Magnet,
    MapPin,
    Pentagon,
    Redo2,
    Scan,
    Spline,
    SquareMinus,
    Undo2,
    Waypoints,
    X
} from '@lucide/vue'
import type { Shape } from '@/api/schema'
import IconButton from '@/components/IconButton.vue'
import { t } from '@/i18n/text'
import type { GeometryEditor } from './useGeometryEditor'

const props = defineProps<{ editor: GeometryEditor; shape: Shape }>()
defineEmits<{ fit: [] }>()

const DRAW_TOOLS = {
    Point: { icon: MapPin, label: 'map.edit.point' },
    LineString: { icon: Spline, label: 'map.edit.line' },
    Polygon: { icon: Pentagon, label: 'map.edit.polygon' },
    Hole: { icon: Donut, label: 'map.edit.hole' }
} as const

// What is on must be seen at a glance.
const PRESSED = 'border-mark! bg-base-content/10 text-mark!'

const TOOLS_OF: Record<Shape, (keyof typeof DRAW_TOOLS)[]> = {
    point: ['Point'],
    linestring: ['LineString'],
    polygon: ['Polygon', 'Hole'],
    geometrycollection: ['Point', 'LineString', 'Polygon', 'Hole']
}

const {
    tool,
    complete,
    canUndo,
    canRedo,
    canHole,
    canRemoveVertex,
    canRemovePart,
    snapping,
    topology,
    topologyOn,
    topologyAvailable,
    view
} = props.editor

const tools = computed(() => TOOLS_OF[props.shape])
</script>

<template>
    <div class="flex flex-wrap items-center gap-1" role="toolbar" :aria-label="t('map.edit.tools')">
        <IconButton
            v-for="name in tools"
            :key="name"
            tone="plain"
            :class="{ [PRESSED]: tool === name }"
            :icon="DRAW_TOOLS[name].icon"
            :label="t(DRAW_TOOLS[name].label)"
            :aria-pressed="tool === name"
            :disabled="name === 'Hole' && !canHole"
            @click="editor.startTool(name)"
        />
        <p v-if="tool" class="basis-full text-sm" role="status">
            {{ t('map.edit.activeTool', { tool: t(DRAW_TOOLS[tool].label) }) }}
        </p>
        <template v-if="tool">
            <IconButton
                tone="plain"
                named
                :icon="Check"
                :label="t('map.edit.finish')"
                :disabled="!complete"
                @click="editor.finish"
            />
            <IconButton
                tone="plain"
                named
                :icon="X"
                :label="t('map.edit.cancel')"
                @click="editor.cancel"
            />
        </template>
        <template v-else>
            <IconButton
                tone="remove"
                :icon="CircleMinus"
                :label="t('map.edit.removeVertex')"
                :disabled="!canRemoveVertex"
                @click="editor.removeSelected"
            />
            <IconButton
                tone="remove"
                :icon="SquareMinus"
                :label="t('map.edit.removePart')"
                :disabled="!canRemovePart"
                @click="editor.removeSelectedPart"
            />
        </template>
        <IconButton
            tone="plain"
            :icon="Undo2"
            :label="t('map.edit.undo')"
            :disabled="!canUndo"
            @click="editor.undo"
        />
        <IconButton
            tone="plain"
            :icon="Redo2"
            :label="t('map.edit.redo')"
            :disabled="!canRedo"
            @click="editor.redo"
        />
        <IconButton
            tone="remove"
            :icon="Eraser"
            :label="t('map.edit.clear')"
            :disabled="!view.geometry"
            @click="editor.clear"
        />
        <IconButton
            tone="plain"
            :class="{ [PRESSED]: snapping }"
            :icon="Magnet"
            :label="t('map.edit.snap')"
            :aria-pressed="snapping"
            @click="snapping = !snapping"
        />
        <IconButton
            tone="plain"
            :class="{ [PRESSED]: topologyOn }"
            :icon="Waypoints"
            :label="t('map.edit.topology')"
            :aria-pressed="topologyOn"
            :disabled="!topologyAvailable"
            @click="topology = !topology"
        />
        <IconButton
            tone="plain"
            :icon="Scan"
            :label="t('map.edit.fit')"
            :disabled="!view.geometry"
            @click="$emit('fit')"
        />
    </div>
</template>
