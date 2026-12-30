<script setup lang="ts">
import { computed } from 'vue'
import { isDataFile } from '@/api/dataFiles'
import { thumbnailUrl } from '@/api/files'
import { t } from '@/i18n/text'
import ViewDataLink from '@/views/files/ViewDataLink.vue'
import FileThumb from './FileThumb.vue'
import type { HeldFile } from './recordCells'

const props = defineProps<{ files: HeldFile[] }>()

const SHOWN_IMAGES = 3

const pictured = ({ file }: HeldFile) => file !== null && thumbnailUrl(file) !== null

// Images stand side by side; anything else is named, one at a time.
const shown = computed(() => props.files.slice(0, props.files.every(pictured) ? SHOWN_IMAGES : 1))
const hidden = computed(() =>
    props.files
        .slice(shown.value.length)
        .map(({ name }) => name)
        .join(', ')
)
const names = computed(() => props.files.map(({ name }) => name).join(', '))
</script>

<template>
    <span class="flex min-w-0 items-center gap-1.5" :title="names">
        <template v-for="held in shown" :key="held.id">
            <FileThumb v-if="held.file" :file="held.file" small />
            <span :class="pictured(held) ? 'sr-only' : 'min-w-0 truncate'">{{ held.name }}</span>
            <ViewDataLink v-if="held.file && isDataFile(held.file)" :file="held.file" />
        </template>
        <template v-if="files.length > shown.length">
            <span class="sr-only">{{ hidden }}</span>
            <span class="text-xs text-base-content/65 tabular-nums" aria-hidden="true">{{
                t('records.more', { count: files.length - shown.length })
            }}</span>
        </template>
    </span>
</template>
