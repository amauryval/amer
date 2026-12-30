<script setup lang="ts">
import type { Extent } from '@/api/tiles'
import LoadingSpinner from '@/components/LoadingSpinner.vue'
import { t } from '@/i18n/text'
import type { Background } from './background'
import MapNotices from './MapNotices.vue'

// The map, what is said over it, and beside it what was clicked.
defineProps<{
    background: Background | null
    extent: Extent | null
    filtered: boolean
    loading: boolean
    silent: boolean
    // What is said when nothing has a geometry.
    none: string
}>()
defineEmits<{ clear: [] }>()
</script>

<template>
    <div class="panel flex min-h-80 flex-1 flex-col overflow-hidden rounded-box md:flex-row">
        <div class="relative flex min-h-0 min-w-0 flex-1 flex-col">
            <slot v-if="background" name="map" :background="background" />
            <LoadingSpinner v-else :message="t('common.loading')" />
            <MapNotices
                :extent="extent"
                :filtered="filtered"
                :loading="loading"
                :silent="silent"
                :none="none"
                @clear="$emit('clear')"
            />
        </div>
        <slot name="panel" />
    </div>
</template>
