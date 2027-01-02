<script setup lang="ts">
import { addressOf } from '@/api/address'
import BeaconMark from '@/components/BeaconMark.vue'
import { t } from '@/i18n/text'
import DepthContours from './DepthContours.vue'

// The light is red when the server does not answer.
defineProps<{ down?: boolean }>()
</script>

<template>
    <main data-theme="ink" class="night-sea flex-1 overflow-y-auto text-night-content">
        <div class="relative flex min-h-full flex-col overflow-hidden">
            <DepthContours />
            <div class="chart-edge chart-edge-night relative" aria-hidden="true" />
            <div
                class="relative flex flex-1 flex-col items-center justify-center gap-2 px-4 py-10 text-center"
            >
                <div class="relative mb-2" :class="{ '[--color-beacon:var(--color-error)]': down }">
                    <div
                        class="beacon-sweep pointer-events-none absolute top-[17.5%] left-1/2 -mt-72 -ml-72 h-144 w-144"
                        aria-hidden="true"
                    />
                    <BeaconMark lit class="relative h-24 w-24" />
                </div>
                <h1>
                    <a
                        :href="addressOf('/')"
                        :title="t('shell.appHome')"
                        :aria-label="t('shell.appHome')"
                        class="text-[2.5rem] leading-tight font-semibold tracking-wide"
                    >
                        {{ t('app.wordmark') }}
                    </a>
                </h1>
                <p class="text-night-muted">{{ t('auth.tagline') }}</p>
                <div
                    class="mt-6 flex w-full max-w-sm flex-col items-center gap-4"
                    aria-live="polite"
                >
                    <slot />
                </div>
            </div>
            <div class="chart-edge chart-edge-night relative" aria-hidden="true" />
        </div>
    </main>
</template>
