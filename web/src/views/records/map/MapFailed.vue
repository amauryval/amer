<script setup lang="ts">
import AlertMessage from '@/components/AlertMessage.vue'
import { t } from '@/i18n/text'
</script>

<template>
    <AlertMessage class="mt-4" type="error" :message="t('map.notLoaded')" />
</template>
