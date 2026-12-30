<script setup lang="ts">
import { useRoute } from 'vue-router'
import { Table2 } from '@lucide/vue'
import { isDataFile } from '@/api/dataFiles'
import type { AmerFile } from '@/api/files'
import IconLink from '@/components/IconLink.vue'
import { t } from '@/i18n/text'
import { dataRoute } from './dataRoute'

// Only for a file read as a table.
defineProps<{ file: AmerFile }>()

const route = useRoute()
</script>

<template>
    <IconLink
        v-if="isDataFile(file)"
        tone="plain"
        class="shrink-0"
        :icon="Table2"
        :label="t('data.view')"
        :to="dataRoute(file.id, route.fullPath)"
        @click.stop
    />
</template>
