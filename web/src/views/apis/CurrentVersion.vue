<script setup lang="ts">
import { computed } from 'vue'
import { ArrowRight, Copy } from '@lucide/vue'
import { apiAddress, nextVersion, wholeUrl } from '@/api/apis'
import { useCopy } from '@/components/composables/useCopy'
import IconButton from '@/components/IconButton.vue'
import { countText, t } from '@/i18n/text'
import { lastUseText } from './apiTexts'

// The current version of an API. `tables` counts those it serves.
const props = defineProps<{
    api: string
    name: string
    usedAt: string | null
    tables: number
    main: boolean
    freezing: boolean
    follows: boolean
}>()
defineEmits<{ freeze: [] }>()
const copy = useCopy()
const address = computed(() => apiAddress(props.api, props.name))
</script>

<template>
    <div class="panel flex shrink-0 flex-col gap-2 rounded-box px-3 py-2">
        <div class="flex items-center gap-2">
            <div class="flex min-w-0 flex-1 flex-col gap-1">
                <span class="flex items-center justify-between gap-3">
                    <span class="ident truncate text-sm font-semibold">{{ name }}</span>
                    <span class="badge badge-sm badge-info">{{ t('apis.current') }}</span>
                </span>
                <code class="ident text-xs break-all">{{ address }}</code>
                <span class="flex flex-wrap gap-x-3 text-xs text-base-content/65">
                    <span>{{ countText('apis.tableCount', tables) }}</span>
                    <span>{{ lastUseText({ last_used_at: usedAt }) }}</span>
                    <span v-if="follows">{{ t('apis.follows') }}</span>
                </span>
            </div>
            <IconButton
                tone="plain"
                :icon="Copy"
                :label="t('apis.copyAddress', { name })"
                @click="copy(wholeUrl(address))"
            />
        </div>
        <IconButton
            :tone="main ? 'main' : 'plain'"
            named
            :class="{ 'border border-(--edge)': !main }"
            :icon="ArrowRight"
            :label="t('apis.next', { name: nextVersion(name) })"
            :disabled="freezing"
            @click="$emit('freeze')"
        />
    </div>
</template>
