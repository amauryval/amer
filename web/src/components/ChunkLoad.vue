<script setup lang="ts">
import { RotateCw } from '@lucide/vue'
import { t } from '@/i18n/text'
import AlertMessage from './AlertMessage.vue'
import IconButton from './IconButton.vue'
import LoadingSpinner from './LoadingSpinner.vue'

// Texts not there yet: under way, or failed, `message` saying which.
defineProps<{ failed: boolean; message: string }>()
defineEmits<{ retry: [] }>()
</script>

<template>
    <AlertMessage v-if="failed" type="error" :message="message">
        <IconButton
            tone="plain"
            named
            :icon="RotateCw"
            :label="t('common.retry')"
            @click="$emit('retry')"
        />
    </AlertMessage>
    <LoadingSpinner v-else :message="t('common.loading')" />
</template>
