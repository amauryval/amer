<script setup lang="ts">
import { Download } from '@lucide/vue'
import { contentUrl, type AmerFile } from '@/api/files'
import { t } from '@/i18n/text'
import { buttonClasses } from './buttonTone'
import { actionHue } from './iconHues'

// The content of a file, to be kept.
defineProps<{ file: AmerFile }>()
</script>

<template>
    <a
        :class="buttonClasses('plain')"
        :href="contentUrl(file, { download: true })"
        :title="t('files.download', { name: file.name })"
        :aria-label="t('files.download', { name: file.name })"
    >
        <Download class="h-4.5 w-4.5" :class="actionHue(Download)" aria-hidden="true" />
    </a>
</template>
