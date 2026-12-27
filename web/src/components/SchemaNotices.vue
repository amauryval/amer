<script setup lang="ts">
import type { Schema } from '@/api/schema'
import { t } from '@/i18n/text'
import AlertMessage from './AlertMessage.vue'
import ProjectNotice from './ProjectNotice.vue'

defineProps<{ readOnly: Schema['read_only'] }>()
</script>

<template>
    <AlertMessage v-if="readOnly" type="warning" :message="t(`schema.${readOnly}`)" />
    <ProjectNotice />
</template>
