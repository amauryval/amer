<script setup lang="ts">
import { computed } from 'vue'
import {
    ArchiveRestore,
    Cloud,
    Download,
    HardDrive,
    Pencil,
    Pin,
    PinOff,
    Trash2
} from '@lucide/vue'
import { archiveContentUrl, type Archive } from '@/api/archives'
import { buttonClasses } from '@/components/buttonTone'
import IconButton from '@/components/IconButton.vue'
import { formatDate, formatSize } from '@/i18n/formats'
import { t } from '@/i18n/text'
import { actionHue } from '@/components/iconHues'

const props = defineProps<{ archive: Archive; busy: boolean }>()
defineEmits<{ pin: []; unpin: []; restore: []; remove: [] }>()

const time = computed(() => formatDate(props.archive.made_at))
</script>

<template>
    <article class="flex flex-col gap-1 px-4 py-3 md:flex-row md:items-center md:gap-4">
        <div class="flex min-w-0 flex-1 flex-col gap-1">
            <div class="flex flex-wrap items-baseline gap-x-4 gap-y-1">
                <h3 class="font-semibold whitespace-nowrap tabular-nums md:w-36">{{ time }}</h3>
                <span class="md:w-44">{{ t(`archives.${archive.reason}`) }}</span>
                <span class="whitespace-nowrap text-base-content/65 tabular-nums md:w-20">{{
                    formatSize(archive.bytes)
                }}</span>
            </div>
            <div class="flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-base-content/65">
                <span v-if="archive.on_disk" class="flex items-center gap-1.5">
                    <HardDrive class="h-3.5 w-3.5" aria-hidden="true" />
                    {{ t('archives.onDisk') }}
                </span>
                <span v-if="archive.on_storage" class="flex items-center gap-1.5">
                    <Cloud class="h-3.5 w-3.5" aria-hidden="true" />
                    {{ t('archives.onStorage') }}
                </span>
                <span
                    v-if="archive.pinned"
                    class="flex min-w-0 items-center gap-1.5 font-medium text-base-content"
                >
                    <Pin class="h-3.5 w-3.5 shrink-0" aria-hidden="true" />
                    <span class="wrap-anywhere">{{ archive.label || t('archives.pinned') }}</span>
                </span>
            </div>
        </div>
        <div class="-mr-2 flex justify-end gap-1">
            <template v-if="archive.pinned">
                <IconButton
                    tone="plain"
                    :icon="Pencil"
                    :label="t('archives.relabel', { time })"
                    :disabled="busy"
                    @click="$emit('pin')"
                />
                <IconButton
                    tone="plain"
                    :icon="PinOff"
                    :label="t('archives.unpin', { time })"
                    :disabled="busy"
                    @click="$emit('unpin')"
                />
            </template>
            <IconButton
                v-else
                tone="plain"
                :icon="Pin"
                :label="t('archives.pin', { time })"
                :disabled="busy"
                @click="$emit('pin')"
            />
            <a
                :class="buttonClasses('plain')"
                :href="archiveContentUrl(archive.name)"
                :title="t('archives.download', { time })"
                :aria-label="t('archives.download', { time })"
            >
                <Download class="h-4.5 w-4.5" :class="actionHue(Download)" aria-hidden="true" />
            </a>
            <IconButton
                tone="remove"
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
