<script setup lang="ts">
import { computed } from 'vue'
import type { ArchiveList } from '@/api/archives'
import type { Run } from '@/api/jobs'
import AlertMessage from '@/components/AlertMessage.vue'
import { formatDate } from '@/i18n/formats'
import { t } from '@/i18n/text'
import { causeText } from './causeText'

const props = defineProps<{ list: ArchiveList; lastRun: Run | undefined }>()

const latest = computed(() => props.list.archives[0])
</script>

<template>
    <div class="flex flex-col gap-2">
        <p v-if="latest" class="font-semibold">
            {{ t('archives.last', { time: formatDate(latest.made_at) }) }}
        </p>
        <p v-if="list.next_at" class="text-sm text-base-content/65">
            {{ t('archives.next', { time: formatDate(list.next_at) }) }}
        </p>
        <p
            v-if="list.storage && !list.storage_error && latest"
            class="text-sm text-base-content/65"
        >
            {{ t(latest.on_storage ? 'archives.sent' : 'archives.notSent') }}
        </p>
        <AlertMessage v-if="!list.storage" type="warning" :message="t('archives.noStorage')" />
        <AlertMessage
            v-if="list.storage_error"
            type="warning"
            :message="t('archives.storageError')"
        />
        <AlertMessage
            v-if="lastRun?.state === 'failed'"
            type="warning"
            :message="t('archives.lastFailed', { cause: causeText(lastRun.error) })"
        />
    </div>
</template>
