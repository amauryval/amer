<script setup lang="ts">
import { computed } from 'vue'
import { X } from '@lucide/vue'
import IconButton from '@/components/IconButton.vue'
import { t } from '@/i18n/text'
import type { FieldDraft } from './draft'

// A key takes no new default: one it already has is only shown, and removed.
const field = defineModel<FieldDraft>({ required: true })

const shown = computed(() => {
    const { original, type, defaultText } = field.value
    return original?.default !== undefined && original.type === type ? defaultText : ''
})
</script>

<template>
    <div v-if="shown" class="flex flex-wrap items-center gap-2 text-sm">
        <span class="min-w-0 break-all">
            {{ t('links.savedDefault') }}
            <span class="ident">{{ shown }}</span>
        </span>
        <IconButton
            tone="plain"
            named
            :icon="X"
            :label="t('links.removeDefault')"
            @click="field.defaultText = ''"
        />
    </div>
</template>
