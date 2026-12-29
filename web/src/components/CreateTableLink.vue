<script setup lang="ts">
import { Plus } from '@lucide/vue'
import { t } from '@/i18n/text'
import IconLink from './IconLink.vue'
</script>

<template>
    <IconLink
        tone="plain"
        :icon="Plus"
        :label="t('tables.add')"
        :to="{ name: 'tables', query: { create: '1' } }"
    />
</template>
