<script setup lang="ts">
import { computed, shallowRef } from 'vue'
import { Plus } from '@lucide/vue'
import type { Archive } from '@/api/archives'
import AlertMessage from '@/components/AlertMessage.vue'
import EmptyState from '@/components/EmptyState.vue'
import HelpLink from '@/components/HelpLink.vue'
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

const makeable = computed(() => !work.value && !awaited.value)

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
            <ArchivesSummary :list="value.list" :last-run="value.archiveJob?.runs[0]">
                <IconButton
                    v-if="makeable && value.list.archives.length > 0"
                    tone="main"
                    named
                    class="shrink-0 self-start sm:self-center"
                    :icon="Plus"
                    :label="t('archives.make')"
                    :disabled="busy"
                    @click="actions.make"
                />
            </ArchivesSummary>
            <p v-if="value.list.retention" class="text-sm text-base-content/65">
                {{ t('archives.retention', value.list.retention) }}
                <RouterLink class="link" :to="{ name: 'settings' }">{{
                    t('settings.title')
                }}</RouterLink>
            </p>
            <AlertMessage v-if="outcome" :type="outcome.type" :message="outcome.message" />
            <ArchiveWork
                v-if="work"
                :key="work.name"
                :name="work.name"
                :run="work.run"
                @asked="readAfresh"
            />
            <EmptyState
                v-if="value.list.archives.length === 0"
                :title="t('archives.empty')"
                :message="t('archives.emptyHint')"
            >
                <IconButton
                    v-if="makeable"
                    tone="main"
                    named
                    :icon="Plus"
                    :label="t('archives.make')"
                    :disabled="busy"
                    @click="actions.make"
                />
            </EmptyState>
            <section v-else aria-labelledby="ledger-title" class="space-y-2">
                <div class="flex items-center gap-1">
                    <h2 id="ledger-title" class="eyebrow">{{ t('archives.list') }}</h2>
                    <HelpLink topic="archives/restore" :label="t('archives.list')" />
                </div>
                <div class="panel divide-y divide-(--rule) rounded-box">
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
                </div>
            </section>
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
