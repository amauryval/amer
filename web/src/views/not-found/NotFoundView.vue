<script setup lang="ts">
import { House } from '@lucide/vue'
import IconLink from '@/components/IconLink.vue'
import { t } from '@/i18n/text'
</script>

<template>
    <div class="flex flex-col items-center gap-3 px-4 py-16 text-center">
        <p class="text-base-content/70">{{ t('notFound.hint') }}</p>
        <IconLink
            class="mt-2"
            tone="open"
            :icon="House"
            :label="t('notFound.back')"
            :to="{ name: 'state' }"
        />
    </div>
</template>
