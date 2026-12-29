<script setup lang="ts">
import { X } from '@lucide/vue'
import IconButton from '@/components/IconButton.vue'
import { formatNumber } from '@/i18n/formats'
import { t } from '@/i18n/text'
import type { Upload } from './useUploads'

defineProps<{ uploads: Upload[] }>()
const emit = defineEmits<{ stop: [key: number] }>()
</script>

<template>
    <ul v-if="uploads.length > 0" class="w-full divide-y divide-(--rule)">
        <li
            v-for="upload in uploads"
            :key="upload.key"
            class="flex items-center gap-2 py-1 pr-1 pl-3"
        >
            <div class="flex min-w-0 grow flex-col">
                <span class="truncate text-sm">{{ upload.name }}</span>
                <progress
                    class="progress w-full progress-info"
                    :value="upload.progress"
                    max="1"
                    :aria-label="t('files.sending', { name: upload.name })"
                />
            </div>
            <span class="text-xs tabular-nums">{{ formatNumber(upload.progress, 'percent') }}</span>
            <IconButton
                tone="remove"
                :icon="X"
                :label="t('files.stop', { name: upload.name })"
                @click="emit('stop', upload.key)"
            />
        </li>
    </ul>
</template>
