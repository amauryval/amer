<script setup lang="ts">
import PolledPage from '@/components/PolledPage.vue'
import RealtimeBlock from './RealtimeBlock.vue'
import StorageBlock from './StorageBlock.vue'
import VersionBlock from './VersionBlock.vue'
import { useStatus } from './useStatus'

const { status, errorCode, readAt, read } = useStatus()
</script>

<template>
    <PolledPage :read-at="readAt" :error-code="errorCode" @retry="read">
        <template v-if="status">
            <VersionBlock :version="status.version" />
            <StorageBlock :storage="status.storage" />
            <RealtimeBlock v-if="status.realtime" :realtime="status.realtime" />
        </template>
    </PolledPage>
</template>
