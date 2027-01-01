<script setup lang="ts">
import { onMounted, useTemplateRef } from 'vue'
import type { RetentionPreview } from '@/api/settings'
import { t } from '@/i18n/text'

defineProps<{ copies: RetentionPreview; busy: boolean }>()
defineEmits<{ confirm: []; cancel: [] }>()
const title = useTemplateRef<HTMLElement>('title')
onMounted(() => title.value?.focus())
</script>

<template>
    <section class="panel flex flex-col gap-3 rounded-box p-4">
        <h2 ref="title" tabindex="-1" class="font-semibold">{{ t('settings.previewTitle') }}</h2>
        <p>{{ t('settings.previewHint') }}</p>
        <div v-for="target in ['disk', 'storage'] as const" :key="target">
            <h3 class="font-medium">{{ t(`settings.${target}`) }}</h3>
            <p v-if="target === 'storage' && copies.storage_error">
                {{ t('settings.previewStorageError') }}
            </p>
            <p v-else-if="copies[target].length === 0">{{ t('settings.previewNone') }}</p>
            <ul v-else class="max-h-40 list-inside list-disc overflow-auto break-all text-sm">
                <li v-for="name in copies[target]" :key="name">{{ name }}</li>
            </ul>
        </div>
        <div class="flex flex-wrap gap-2">
            <button
                type="button"
                class="btn btn-primary"
                :disabled="busy"
                @click="$emit('confirm')"
            >
                {{ t('settings.confirmRetention') }}
            </button>
            <button type="button" class="btn btn-ghost" :disabled="busy" @click="$emit('cancel')">
                {{ t('action.cancel') }}
            </button>
        </div>
    </section>
</template>
