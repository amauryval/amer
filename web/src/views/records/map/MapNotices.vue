<script setup lang="ts">
import { FilterX } from '@lucide/vue'
import type { Extent } from '@/api/tiles'
import IconButton from '@/components/IconButton.vue'
import { t } from '@/i18n/text'

// What is said over the map: nothing to show, or a background that does not answer.
defineProps<{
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
    <div class="pointer-events-none absolute top-2 right-12 left-2 z-10 flex flex-col gap-1">
        <span
            v-if="loading"
            role="status"
            :aria-label="t('common.loading')"
            class="loading loading-sm loading-spinner"
        />
        <div
            v-if="extent && extent.count === 0"
            class="pointer-events-auto panel flex flex-wrap items-center gap-2 self-start rounded-field bg-base-100 px-3 py-2 text-sm"
            role="status"
        >
            <span>{{ filtered ? t('map.noneFiltered') : none }}</span>
            <IconButton
                v-if="filtered"
                tone="plain"
                named
                :icon="FilterX"
                :label="t('filters.clear')"
                @click="$emit('clear')"
            />
        </div>
        <p
            v-else-if="extent && extent.bounds === null"
            class="panel self-start rounded-field bg-base-100 px-3 py-2 text-sm"
            role="status"
        >
            {{ t('map.unplaced') }}
        </p>
        <p
            v-if="silent"
            class="self-start rounded-field bg-base-100/90 px-2 py-1 text-xs"
            role="status"
        >
            {{ t('map.silent') }}
        </p>
    </div>
</template>
