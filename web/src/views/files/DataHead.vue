<script setup lang="ts">
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ChevronLeft, Table2 } from '@lucide/vue'
import type { AmerFile } from '@/api/files'
import DownloadLink from '@/components/DownloadLink.vue'
import HelpLink from '@/components/HelpLink.vue'
import IconLink from '@/components/IconLink.vue'
import { formatSize } from '@/i18n/formats'
import { countText, t } from '@/i18n/text'
import { wayBack } from './dataRoute'

const props = defineProps<{ file: AmerFile | null; rows: number | null }>()

const route = useRoute()
const router = useRouter()

const back = computed(() => wayBack(router, route.query.from))
const title = computed(() => props.file?.name ?? t('data.title'))
</script>

<template>
    <header class="flex shrink-0 flex-col gap-1">
        <div class="flex min-w-0 items-center gap-1">
            <IconLink
                tone="plain"
                class="shrink-0"
                :icon="ChevronLeft"
                :label="t('action.back')"
                :to="back"
            />
            <h2 class="min-w-0 truncate text-xl font-semibold tracking-tight" :title="title">
                {{ title }}
            </h2>
            <HelpLink topic="data/overview" :label="t('data.title')" />
            <DownloadLink
                v-if="file && file.digest !== null"
                class="ml-auto shrink-0"
                :file="file"
            />
        </div>
        <div class="flex flex-wrap items-center gap-x-3 gap-y-1">
            <p class="flex flex-wrap gap-x-3 text-xs text-base-content/65">
                <span v-if="file && file.size !== null">{{ formatSize(file.size) }}</span>
                <span v-if="rows !== null">{{ countText('data.rows', rows) }}</span>
                <span>{{ t('data.readOnly') }}</span>
            </p>
            <!-- Only a file that was read can be made a table of. -->
            <IconLink
                v-if="file && rows !== null"
                tone="main"
                named
                class="ml-auto"
                :icon="Table2"
                :label="t('tableCopy.title')"
                :to="{ name: 'file-table', params: { id: file.id }, query: route.query }"
            />
        </div>
    </header>
</template>
