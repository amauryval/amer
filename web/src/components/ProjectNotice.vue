<script setup lang="ts">
import { t } from '@/i18n/text'
import AlertMessage from './AlertMessage.vue'
import { useProjectNotice } from './composables/useProjectNotice'
import DownloadMigration from './DownloadMigration.vue'

const { change } = useProjectNotice()
</script>

<template>
    <AlertMessage v-if="change" type="info" :message="t('notice.notInProject')">
        <DownloadMigration v-if="change.migration !== null" :number="change.migration" />
    </AlertMessage>
</template>
