<script setup lang="ts">
import { computed } from 'vue'
import { ArchiveRestore, Download, Pencil, Pin, PinOff, Trash2 } from '@lucide/vue'
import { archiveContentUrl, type Archive } from '@/api/archives'
import { TONE_CLASSES } from '@/components/buttonTone'
import IconButton from '@/components/IconButton.vue'
import { formatDate, formatSize } from '@/i18n/formats'
import { t } from '@/i18n/text'

const props = defineProps<{ archive: Archive; busy: boolean }>()
defineEmits<{ pin: []; unpin: []; restore: []; remove: [] }>()

const time = computed(() => formatDate(props.archive.made_at))
</script>

<template>
    <article
        class="glass-panel flex flex-col gap-3 rounded-lg border p-4 sm:flex-row sm:items-center"
    >
        <div class="flex min-w-0 flex-1 flex-col gap-1">
            <h2 class="font-semibold">{{ time }}</h2>
            <p class="text-sm text-base-content/65">
                <span>{{ t(`archives.${archive.reason}`) }}</span>
                ·
                <span>{{ formatSize(archive.bytes) }}</span>
            </p>
            <div class="flex flex-wrap items-center gap-2">
                <span v-if="archive.on_disk" class="badge badge-sm">{{
                    t('archives.onDisk')
                }}</span>
                <span v-if="archive.on_storage" class="badge badge-sm">{{
                    t('archives.onStorage')
                }}</span>
                <span v-if="archive.pinned" class="flex min-w-0 items-center gap-1 text-sm">
                    <Pin class="h-4 w-4 shrink-0" aria-hidden="true" />
                    <span class="wrap-anywhere">{{ archive.label || t('archives.pinned') }}</span>
                </span>
            </div>
        </div>
        <div class="flex flex-wrap justify-end gap-2">
            <template v-if="archive.pinned">
                <IconButton
                    tone="open"
                    :icon="Pencil"
                    :label="t('archives.relabel', { time })"
                    :disabled="busy"
                    @click="$emit('pin')"
                />
                <IconButton
                    tone="move"
                    :icon="PinOff"
                    :label="t('archives.unpin', { time })"
                    :disabled="busy"
                    @click="$emit('unpin')"
                />
            </template>
            <IconButton
                v-else
                tone="save"
                :icon="Pin"
                :label="t('archives.pin', { time })"
                :disabled="busy"
                @click="$emit('pin')"
            />
            <a
                class="btn btn-square btn-sm"
                :class="TONE_CLASSES.open"
                :href="archiveContentUrl(archive.name)"
                :title="t('archives.download', { time })"
                :aria-label="t('archives.download', { time })"
            >
                <Download class="h-4 w-4" aria-hidden="true" />
            </a>
            <IconButton
                tone="move"
                :icon="ArchiveRestore"
                :label="t('archives.restoreOne', { time })"
                :disabled="busy"
                @click="$emit('restore')"
            />
            <IconButton
                tone="remove"
                :icon="Trash2"
                :label="t(archive.pinned ? 'archives.removePinned' : 'archives.remove', { time })"
                :disabled="busy || archive.pinned"
                @click="$emit('remove')"
            />
        </div>
    </article>
</template>
