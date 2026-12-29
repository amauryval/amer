<script setup lang="ts">
import { computed } from 'vue'
import { LayoutGrid, Maximize, Plus, ZoomIn, ZoomOut } from '@lucide/vue'
import { buttonClasses } from '@/components/buttonTone'
import IconButton from '@/components/IconButton.vue'
import { formatNumber } from '@/i18n/formats'
import { t } from '@/i18n/text'

const props = defineProps<{ zoom: number; arrangeable: boolean; main: boolean }>()
const emit = defineEmits<{
    create: []
    zoomIn: []
    zoomOut: []
    actualSize: []
    fit: []
    arrange: []
}>()

const percent = computed(() => formatNumber(Math.round(props.zoom * 100)))
</script>

<template>
    <div class="flex shrink-0 flex-wrap items-center justify-between gap-2">
        <IconButton
            :tone="main ? 'main' : 'plain'"
            named
            class="max-sm:btn-square max-sm:[&>span]:hidden"
            :icon="Plus"
            :label="t('tables.add')"
            @click="emit('create')"
        />
        <div class="relative ml-auto flex items-center gap-1">
            <IconButton
                tone="plain"
                :icon="ZoomOut"
                :label="t('diagram.zoomOut')"
                @click="emit('zoomOut')"
            />
            <button
                type="button"
                :class="[buttonClasses('plain', true), 'min-w-16 tabular-nums max-sm:px-1']"
                :title="t('diagram.resetZoom', { percent })"
                :aria-label="t('diagram.resetZoom', { percent })"
                @click="emit('actualSize')"
            >
                {{ t('diagram.percent', { percent }) }}
            </button>
            <IconButton
                tone="plain"
                :icon="ZoomIn"
                :label="t('diagram.zoomIn')"
                @click="emit('zoomIn')"
            />
            <IconButton
                tone="plain"
                :icon="Maximize"
                :label="t('diagram.fit')"
                @click="emit('fit')"
            />
            <IconButton
                v-if="arrangeable"
                tone="plain"
                named
                class="max-sm:btn-square max-sm:[&>span]:hidden"
                :icon="LayoutGrid"
                :label="t('diagram.arrange')"
                @click="emit('arrange')"
            />
        </div>
    </div>
</template>
