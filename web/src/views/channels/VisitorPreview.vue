<script setup lang="ts">
import { Eye } from '@lucide/vue'
import IconButton from '@/components/IconButton.vue'
import { countText, t } from '@/i18n/text'
import { usePreview } from './usePreview'
import type { TableChannelState } from './useChannelDrafts'

const props = defineProps<{ state: TableChannelState }>()

const { draft } = props.state
const { shown, loading, run } = usePreview(props.state)
</script>

<template>
    <section class="space-y-3 rounded-box bg-base-200 p-3">
        <h3 class="text-base font-semibold">{{ t('channels.previewTitle') }}</h3>
        <IconButton
            tone="plain"
            named
            class="border border-(--edge)"
            :icon="Eye"
            :label="t('channels.preview')"
            :disabled="loading"
            @click="run"
        />
        <div v-if="shown" class="space-y-1 text-sm" aria-live="polite">
            <p v-if="draft && !draft.api">{{ t('channels.previewOff') }}</p>
            <p>{{ countText('channels.previewCount', shown.count) }}</p>
            <p v-if="shown.more">{{ t('channels.previewMore') }}</p>
            <pre
                class="ident max-h-96 overflow-auto rounded-md bg-base-100 p-3 text-xs"
                tabindex="0"
                :aria-label="t('channels.previewAnswer')"
                >{{ shown.json }}</pre
            >
        </div>
    </section>
</template>
