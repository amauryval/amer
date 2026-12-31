<script setup lang="ts">
import { computed } from 'vue'
import { latestRemoteArchive } from '@/views/archives/archiveRisks'
import PolledPage from '@/components/PolledPage.vue'
import DiagnosticsBlock from './DiagnosticsBlock.vue'
import OpenBlock from './OpenBlock.vue'
import RealtimeBlock from './RealtimeBlock.vue'
import StorageBlock from './StorageBlock.vue'
import VersionBlock from './VersionBlock.vue'
import WatchBand from './WatchBand.vue'
import { useStatus } from './useStatus'
import { useWatch } from './useWatch'
import { watchPoints } from './watchPoints'

const { status, errorCode, readAt, read } = useStatus()
const watch = useWatch()
const watched = watch.value

const remoteArchive = computed(() =>
    watched.value ? latestRemoteArchive(watched.value.list) : undefined
)

const points = computed(() => watchPoints(watched.value, errorCode.value !== null))
const unread = computed(() => watch.errorCode.value !== null && errorCode.value === null)

const retry = () => {
    void read()
    void watch.read()
}
</script>

<template>
    <PolledPage :read-at="readAt" :error-code="errorCode" @retry="retry">
        <template v-if="status">
            <WatchBand
                :points="points"
                :read-at="watch.readAt.value"
                :unread="unread"
                :remote-at="remoteArchive?.made_at"
                :latest-local-only="
                    Boolean(remoteArchive && remoteArchive !== watched?.list.archives[0])
                "
                :down="errorCode !== null"
            />
            <OpenBlock v-if="watched" :tables="watched.schema.tables" />
            <div class="grid gap-6 lg:grid-cols-3">
                <StorageBlock class="lg:col-span-2" :storage="status.storage" />
                <div class="flex flex-col gap-6">
                    <DiagnosticsBlock :files="status.files" :schema="status.schema" />
                    <RealtimeBlock v-if="status.realtime" :realtime="status.realtime" />
                </div>
            </div>
            <VersionBlock :version="status.version" />
        </template>
    </PolledPage>
</template>
