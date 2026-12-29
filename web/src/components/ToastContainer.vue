<script setup lang="ts">
import { X } from '@lucide/vue'
import { t } from '@/i18n/text'
import { useToast } from './composables/useToast'
import IconButton from './IconButton.vue'

const { toasts, removeToast } = useToast()
</script>

<template>
    <div
        data-theme="ink"
        class="toast toast-end toast-bottom z-100 bg-transparent"
        aria-live="polite"
    >
        <div
            v-for="toast in toasts"
            :key="toast.id"
            role="alert"
            class="pop-in flex max-w-[calc(100vw-2rem)] items-center gap-3 rounded-box border bg-night py-1.5 pr-1.5 pl-3 text-night-content shadow-xl"
            :class="toast.type === 'failed' ? 'border-error' : 'border-night-content/15'"
        >
            <span
                class="h-2 w-2 shrink-0 rounded-full"
                :class="toast.type === 'failed' ? 'bg-error' : 'bg-beacon'"
                aria-hidden="true"
            />
            <p
                class="min-w-0 text-sm whitespace-normal"
                :class="{ 'text-error': toast.type === 'failed' }"
            >
                {{ toast.message }}
            </p>
            <IconButton
                tone="plain"
                class="shrink-0"
                :icon="X"
                :label="t('action.close')"
                @click="removeToast(toast.id)"
            />
        </div>
    </div>
</template>
