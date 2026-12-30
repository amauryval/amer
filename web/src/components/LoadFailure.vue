<script setup lang="ts">
import { RotateCw } from '@lucide/vue'
import { errorText, t } from '@/i18n/text'
import AlertMessage from './AlertMessage.vue'
import BeaconMark from './BeaconMark.vue'
import IconButton from './IconButton.vue'

// Why a page has nothing to show; a server that does not answer turns the light red, in its middle.
defineProps<{ code: string }>()
defineEmits<{ retry: [] }>()
</script>

<template>
    <div
        v-if="code === 'unreachable'"
        role="alert"
        class="flex min-h-[60vh] flex-1 flex-col items-center justify-center gap-4 overflow-hidden px-4 text-center"
    >
        <div class="relative mb-8 [--color-beacon:var(--color-error)]" aria-hidden="true">
            <div class="beacon-sweep absolute -inset-16" />
            <BeaconMark lit class="relative h-24 w-24" />
        </div>
        <p class="text-lg font-semibold">{{ errorText(code) }}</p>
        <IconButton
            tone="main"
            named
            :icon="RotateCw"
            :label="t('common.retry')"
            @click="$emit('retry')"
        />
    </div>
    <AlertMessage v-else type="error" :message="errorText(code)">
        <IconButton
            tone="plain"
            named
            :icon="RotateCw"
            :label="t('common.retry')"
            @click="$emit('retry')"
        />
    </AlertMessage>
</template>
