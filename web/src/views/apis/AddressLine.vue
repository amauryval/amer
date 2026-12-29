<script setup lang="ts">
import { Copy } from '@lucide/vue'
import { useCopy } from '@/components/composables/useCopy'
import IconButton from '@/components/IconButton.vue'
import { t } from '@/i18n/text'

// `address` is shown, `url` copied.
defineProps<{ action: string; address: string; url: string; method?: string }>()
const copy = useCopy()
</script>

<template>
    <li class="flex items-center gap-2 py-1">
        <div class="flex min-w-0 flex-1 flex-wrap items-center gap-x-3 gap-y-1">
            <span class="flex shrink-0 items-center gap-2 text-sm sm:w-56">
                <span v-if="method" class="badge badge-sm badge-ghost ident w-16">{{
                    method
                }}</span>
                {{ action }}
            </span>
            <code class="ident min-w-0 text-xs break-all">{{ address }}</code>
        </div>
        <IconButton
            tone="plain"
            :icon="Copy"
            :label="t('apis.copyLine', { what: method ? `${method} ${address}` : address })"
            @click="copy(url)"
        />
    </li>
</template>
