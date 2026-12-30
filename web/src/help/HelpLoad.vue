<script setup lang="ts">
import { RotateCw } from '@lucide/vue'
import AlertMessage from '@/components/AlertMessage.vue'
import IconButton from '@/components/IconButton.vue'
import LoadingSpinner from '@/components/LoadingSpinner.vue'
import { t } from '@/i18n/text'

// The chapters not there yet: under way, or failed.
defineProps<{ failed: boolean }>()
defineEmits<{ retry: [] }>()
</script>

<template>
    <AlertMessage v-if="failed" type="error" :message="t('help.failed')">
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
