<script setup lang="ts">
import { t } from '@/i18n/text'
</script>

<!-- Over what takes the files held above it. -->
<template>
    <div
        class="pointer-events-none absolute -inset-px z-30 flex items-center justify-center rounded-field border-2 border-mark bg-[color-mix(in_oklch,var(--mark)_12%,var(--color-base-100))] text-sm font-medium"
    >
        {{ t('files.release') }}
    </div>
</template>
