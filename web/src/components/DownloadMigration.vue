<script setup lang="ts">
import { Download } from '@lucide/vue'
import { migrationUrl } from '@/api/schema'
import { t } from '@/i18n/text'

defineProps<{ number: number }>()
</script>

<template>
    <a
        class="btn btn-sm btn-square btn-ghost"
        :href="migrationUrl(number)"
        download
        :title="t('notice.download', { number })"
        :aria-label="t('notice.download', { number })"
    >
        <Download class="h-4 w-4" aria-hidden="true" />
    </a>
</template>
