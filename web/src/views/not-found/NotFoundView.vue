<script setup lang="ts">
import { House } from '@lucide/vue'
import { t } from '@/i18n/text'
</script>

<template>
    <div class="flex flex-col items-center gap-3 px-4 py-16 text-center">
        <p class="text-base-content/70">{{ t('notFound.hint') }}</p>
        <RouterLink
            :to="{ name: 'state' }"
            class="btn btn-sm btn-square btn-neutral mt-2"
            :title="t('notFound.back')"
            :aria-label="t('notFound.back')"
        >
            <House class="h-4 w-4" aria-hidden="true" />
        </RouterLink>
    </div>
</template>
