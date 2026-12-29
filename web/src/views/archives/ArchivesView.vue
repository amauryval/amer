<script setup lang="ts">
import { computed, shallowRef } from 'vue'
import { Plus } from '@lucide/vue'
import type { Archive } from '@/api/archives'
import AlertMessage from '@/components/AlertMessage.vue'
import EmptyState from '@/components/EmptyState.vue'
import IconButton from '@/components/IconButton.vue'
import PolledPage from '@/components/PolledPage.vue'
import { t } from '@/i18n/text'
import ArchiveCard from './ArchiveCard.vue'
import ArchivesSummary from './ArchivesSummary.vue'
import ArchiveWork from './ArchiveWork.vue'
import PinDialog from './PinDialog.vue'
import RestoreDialog from './RestoreDialog.vue'
import { useArchiveActions } from './useArchiveActions'
import { useArchives } from './useArchives'

const { value, errorCode, readAt, read, readAfresh, restore } = useArchives()
const actions = useArchiveActions(readAfresh)
const busy = actions.busy
const awaited = restore.awaited
const outcome = restore.outcome

const pinning = shallowRef<Archive | null>(null)
const restoring = shallowRef<Archive | null>(null)

const work = computed(() => {
    const job = [value.value?.restoreJob, value.value?.archiveJob].find((one) => one?.running)
    return job?.running ? { name: job.name, run: job.running } : null
})

const waiting = computed(() => (awaited.value ? t('archives.restarting') : null))

const savePin = async (name: string, label: string) => {
    if (await actions.pin(name, label)) pinning.value = null
}

const confirmRestore = async (name: string) => {
    restoring.value = null
    restore.expectRun(value.value?.restoreJob)
    if (!(await actions.restore(name))) restore.giveUp()
}
</script>

<template>
    <PolledPage :read-at="readAt" :error-code="errorCode" :waiting="waiting" @retry="read">
        <template v-if="value">
            <ArchivesSummary :list="value.list" :last-run="value.archiveJob?.runs[0]" />
            <AlertMessage v-if="outcome" :type="outcome.type" :message="outcome.message" />
            <ArchiveWork
                v-if="work"
                :key="work.name"
                :name="work.name"
                :run="work.run"
                @asked="readAfresh"
            />
            <div v-else-if="!awaited" class="flex justify-end">
                <IconButton
                    tone="create"
                    :icon="Plus"
                    :label="t('archives.make')"
                    :disabled="busy"
                    @click="actions.make"
                />
            </div>
            <EmptyState
                v-if="value.list.archives.length === 0"
                :title="t('archives.empty')"
                :message="t('archives.emptyHint')"
            />
            <ArchiveCard
                v-for="archive in value.list.archives"
                :key="archive.name"
                :archive="archive"
                :busy="busy"
                @pin="pinning = archive"
                @unpin="actions.unpin(archive.name)"
                @restore="restoring = archive"
                @remove="actions.remove(archive)"
            />
            <PinDialog :archive="pinning" :busy="busy" @close="pinning = null" @save="savePin" />
            <RestoreDialog
                :archive="restoring"
                :busy="busy"
                @close="restoring = null"
                @confirm="confirmRestore"
            />
        </template>
    </PolledPage>
</template>
