<script setup lang="ts">
import { computed } from 'vue'
import { ArrowRight, Copy } from '@lucide/vue'
import { nextVersion, versionAddress, versionUrl } from '@/api/versions'
import { useCopy } from '@/components/composables/useCopy'
import IconButton from '@/components/IconButton.vue'
import { countText, t } from '@/i18n/text'
import { lastUseText } from './versionTexts'

// The version following the tables: read here, never opened. `tables` counts those it serves.
const props = defineProps<{
    name: string
    usedAt: string | null
    tables: number
    main: boolean
    freezing: boolean
}>()
defineEmits<{ freeze: [] }>()
const copy = useCopy()
const address = computed(() => versionAddress(props.name))
</script>

<template>
    <div class="panel flex shrink-0 flex-col gap-2 rounded-box px-3 py-2">
        <div class="flex items-center gap-2">
            <div class="flex min-w-0 flex-1 flex-col gap-1">
                <span class="flex items-center justify-between gap-3">
                    <span class="ident truncate text-sm font-semibold">{{ name }}</span>
                    <span class="badge badge-sm badge-info">{{ t('versions.current') }}</span>
                </span>
                <code class="ident text-xs break-all">{{ address }}</code>
                <span class="flex flex-wrap gap-x-3 text-xs text-base-content/65">
                    <span>{{ countText('versions.tableCount', tables) }}</span>
                    <span>{{ lastUseText({ last_used_at: usedAt }) }}</span>
                    <span>{{ t('versions.follows') }}</span>
                </span>
            </div>
            <IconButton
                tone="plain"
                :icon="Copy"
                :label="t('versions.copyAddress', { name })"
                @click="copy(versionUrl(name))"
            />
        </div>
        <IconButton
            :tone="main ? 'main' : 'plain'"
            named
            :class="{ 'border border-(--edge)': !main }"
            :icon="ArrowRight"
            :label="t('versions.next', { name: nextVersion(name) })"
            :disabled="freezing"
            @click="$emit('freeze')"
        />
    </div>
</template>
