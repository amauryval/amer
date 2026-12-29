<script setup lang="ts">
import { RotateCw } from '@lucide/vue'
import { formatDate } from '@/i18n/formats'
import { errorText, t } from '@/i18n/text'
import AlertMessage from './AlertMessage.vue'
import IconButton from './IconButton.vue'
import LoadingSpinner from './LoadingSpinner.vue'

// `waiting` says why the server is expected not to answer.
defineProps<{ readAt: Date | null; errorCode: string | null; waiting?: string | null }>()
defineEmits<{ retry: [] }>()
</script>

<template>
    <div class="mx-auto flex w-full max-w-5xl flex-col gap-6 px-3 py-4 sm:px-6 sm:py-6">
        <template v-if="readAt">
            <slot />
            <!-- Last and stuck to the bottom: showing it moves nothing above. -->
            <div v-if="errorCode" class="sticky bottom-3 rounded-field bg-base-100 shadow-lg">
                <AlertMessage v-if="waiting" type="info" :message="waiting" />
                <AlertMessage
                    v-else
                    type="warning"
                    :message="t('state.stale', { time: formatDate(readAt, 'time') })"
                />
            </div>
        </template>

        <AlertMessage v-else-if="errorCode" type="error" :message="errorText(errorCode)">
            <IconButton
                tone="plain"
                named
                :icon="RotateCw"
                :label="t('common.retry')"
                @click="$emit('retry')"
            />
        </AlertMessage>

        <LoadingSpinner v-else :message="t('common.loading')" />
    </div>
</template>
