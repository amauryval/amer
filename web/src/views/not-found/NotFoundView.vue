<script setup lang="ts">
import { House } from '@lucide/vue'
import BeaconMark from '@/components/BeaconMark.vue'
import IconLink from '@/components/IconLink.vue'
import { t } from '@/i18n/text'
</script>

<template>
    <div class="mx-auto w-full max-w-2xl px-3 py-6 sm:px-6 sm:py-12">
        <div
            data-theme="ink"
            class="night-sea overflow-hidden rounded-box text-center text-night-content"
        >
            <div class="flex flex-col items-center gap-3 px-6 py-12">
                <BeaconMark class="h-20 w-20 text-night-muted [&_circle]:opacity-30" />
                <h2 class="text-2xl font-semibold tracking-tight">{{ t('notFound.lost') }}</h2>
                <p class="text-night-muted">{{ t('notFound.hint') }}</p>
                <IconLink
                    class="mt-2 border-night-content/30"
                    tone="plain"
                    named
                    :icon="House"
                    :label="t('notFound.back')"
                    :to="{ name: 'state' }"
                />
            </div>
            <div class="chart-edge chart-edge-night" aria-hidden="true" />
        </div>
    </div>
</template>
