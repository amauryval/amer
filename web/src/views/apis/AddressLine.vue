<script setup lang="ts">
import { Copy } from '@lucide/vue'
import { useCopy } from '@/components/composables/useCopy'
import IconButton from '@/components/IconButton.vue'
import { t } from '@/i18n/text'

// `address` is shown, `url` copied.
defineProps<{ action?: string; address: string; url?: string; method?: string; status?: string }>()
const copy = useCopy()
</script>

<template>
    <li class="flex flex-wrap items-center gap-x-2 gap-y-1 py-1">
        <slot />
        <span v-if="method" class="badge badge-sm badge-ghost ident w-16 shrink-0">{{
            method
        }}</span>
        <div class="flex min-w-0 flex-1 flex-wrap items-baseline gap-x-3 gap-y-1">
            <code class="ident min-w-0 text-xs break-all">{{ address }}</code>
            <span v-if="action" class="text-xs text-base-content/65">{{ action }}</span>
            <span v-if="status" class="text-xs text-base-content/65">{{ status }}</span>
        </div>
        <IconButton
            v-if="url"
            tone="plain"
            :icon="Copy"
            :label="t('apis.copyLine', { what: method ? `${method} ${address}` : address })"
            @click="copy(url)"
        />
    </li>
</template>
