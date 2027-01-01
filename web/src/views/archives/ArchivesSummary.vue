<script setup lang="ts">
import { computed } from 'vue'
import { ShieldAlert, ShieldCheck } from '@lucide/vue'
import type { ArchiveList } from '@/api/archives'
import type { Run } from '@/api/jobs'
import HelpLink from '@/components/HelpLink.vue'
import AlertMessage from '@/components/AlertMessage.vue'
import { formatDate } from '@/i18n/formats'
import { t } from '@/i18n/text'
import { archiveRisks, riskText } from './archiveRisks'

const props = defineProps<{ list: ArchiveList; lastRun: Run | undefined }>()

const latest = computed(() => props.list.archives[0])
const risks = computed(() => archiveRisks(props.list, props.lastRun))
// Having none is said by the empty list, a missing copy by the line about the latest one.
const warnings = computed(() => risks.value.filter((risk) => risk !== 'none' && risk !== 'noCopy'))
const safe = computed(() => risks.value.length === 0)
</script>

<template>
    <section class="panel flex flex-col gap-4 rounded-box p-4 sm:p-6">
        <div class="flex flex-col gap-4 sm:flex-row sm:items-center">
            <component
                :is="safe ? ShieldCheck : ShieldAlert"
                class="h-8 w-8 shrink-0 sm:h-12 sm:w-12"
                :class="safe ? 'text-success' : 'text-warning'"
                stroke-width="1.5"
                aria-hidden="true"
            />
            <div class="flex min-w-0 flex-1 flex-col gap-1">
                <h2 class="text-xl font-semibold tracking-tight text-balance sm:text-2xl">
                    {{ t(safe ? 'archives.safe' : 'archives.atRisk') }}
                </h2>
                <p v-if="latest || list.next_at" class="flex flex-wrap gap-x-5 gap-y-1">
                    <span v-if="latest" class="whitespace-nowrap">{{
                        t('archives.last', { time: formatDate(latest.made_at) })
                    }}</span>
                    <span v-if="list.next_at" class="whitespace-nowrap text-base-content/65">{{
                        t('archives.next', { time: formatDate(list.next_at) })
                    }}</span>
                </p>
                <p
                    v-if="list.storage && !list.storage_error && latest"
                    class="text-sm text-base-content/65"
                >
                    {{ t(latest.on_storage ? 'archives.sent' : 'archives.notSent') }}
                </p>
            </div>
            <slot />
        </div>
        <AlertMessage
            v-for="risk in warnings"
            :key="risk"
            type="warning"
            :message="riskText(risk, lastRun)"
        >
            <HelpLink
                v-if="risk === 'noStorage'"
                topic="archives/storage"
                :label="t('archives.storageHelp')"
                named
            />
        </AlertMessage>
    </section>
</template>
