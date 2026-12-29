<script setup lang="ts">
import { ChevronLeft } from '@lucide/vue'
import { t } from '@/i18n/text'
import IconButton from './IconButton.vue'
import { useListReturn } from './listReturn'

const { offered, close } = useListReturn()
</script>

<template>
    <IconButton
        v-if="offered"
        class="shrink-0 lg:hidden"
        tone="plain"
        :icon="ChevronLeft"
        :label="t('action.back')"
        @click="close"
    />
</template>
