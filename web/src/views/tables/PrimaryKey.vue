<script setup lang="ts">
import { KeyRound } from '@lucide/vue'
import { t } from '@/i18n/text'

const COLUMN = 'id'
</script>

<template>
    <p class="flex items-center gap-2 text-sm">
        <KeyRound class="h-4 w-4 shrink-0 text-base-content/65" aria-hidden="true" />
        <span class="font-semibold">{{ COLUMN }}</span>
        <span class="text-base-content/65">{{ t('tables.primaryKey') }}</span>
    </p>
</template>
