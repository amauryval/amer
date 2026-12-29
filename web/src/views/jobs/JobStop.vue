<script setup lang="ts">
import { Square } from '@lucide/vue'
import IconButton from '@/components/IconButton.vue'
import { t } from '@/i18n/text'
import { jobTitle } from './jobTexts'

defineProps<{ name: string; canceling: boolean; busy: boolean }>()
defineEmits<{ stop: [] }>()
</script>

<template>
    <span v-if="canceling" role="status" class="text-sm">{{ t('jobs.canceling') }}</span>
    <IconButton
        v-else
        tone="danger"
        :icon="Square"
        :label="t('jobs.stop', { name: jobTitle(name) })"
        :disabled="busy"
        @click="$emit('stop')"
    />
</template>
