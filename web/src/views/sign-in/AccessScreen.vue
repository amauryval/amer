<script setup lang="ts">
import { t } from '@/i18n/text'
</script>

<template>
    <main class="flex-1 overflow-y-auto">
        <div class="flex min-h-full flex-col items-center justify-center gap-6 px-4 py-10">
            <h1 class="text-2xl font-semibold tracking-tight">{{ t('app.name') }}</h1>
            <div
                class="flex w-full max-w-sm flex-col items-center gap-4 text-center"
                aria-live="polite"
            >
                <slot />
            </div>
        </div>
    </main>
</template>
