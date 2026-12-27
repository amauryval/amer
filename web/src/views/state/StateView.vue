<script setup lang="ts">
import { RotateCw } from '@lucide/vue'
import AlertMessage from '@/components/AlertMessage.vue'
import IconButton from '@/components/IconButton.vue'
import LoadingSpinner from '@/components/LoadingSpinner.vue'
import { formatDate } from '@/i18n/formats'
import { errorText, t } from '@/i18n/text'
import MigrationsBlock from './MigrationsBlock.vue'
import StorageBlock from './StorageBlock.vue'
import VersionBlock from './VersionBlock.vue'
import { useStatus } from './useStatus'

const { status, errorCode, readAt, read } = useStatus()
</script>

<template>
    <div class="mx-auto flex w-full max-w-5xl flex-col gap-6 px-3 py-4 sm:px-6 sm:py-6">
        <template v-if="status">
            <VersionBlock :version="status.version" />
            <StorageBlock :storage="status.storage" />
            <MigrationsBlock :schema="status.schema" />
            <!-- Last and stuck to the bottom: showing it moves nothing above. -->
            <div v-if="errorCode && readAt" class="sticky bottom-3">
                <AlertMessage
                    type="warning"
                    :message="t('state.stale', { time: formatDate(readAt, 'time') })"
                />
            </div>
        </template>

        <AlertMessage v-else-if="errorCode" type="error" :message="errorText(errorCode)">
            <IconButton :icon="RotateCw" :label="t('common.retry')" @click="read" />
        </AlertMessage>

        <LoadingSpinner v-else :message="t('common.loading')" />
    </div>
</template>
