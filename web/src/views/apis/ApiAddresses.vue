<script setup lang="ts">
import { computed } from 'vue'
import { Copy } from '@lucide/vue'
import { apiAddress, socketUrl, wholeUrl, type VersionTable } from '@/api/apis'
import type { Schema } from '@/api/schema'
import { useCopy } from '@/components/composables/useCopy'
import DetailSection from '@/components/DetailSection.vue'
import IconButton from '@/components/IconButton.vue'
import { t } from '@/i18n/text'
import AddressLine from './AddressLine.vue'
import {
    addressed,
    batchAddress,
    followable,
    openapiAddress,
    tableLines,
    writes,
    type Line
} from './addresses'

// `current` says the version is the current one.
const props = defineProps<{
    api: string
    version: string
    current?: boolean
    schema: Schema
    tables: VersionTable[]
}>()
const copy = useCopy()

const root = computed(() => apiAddress(props.api, props.version))
const served = computed(() => addressed(props.schema, props.tables))
const groups = computed(() =>
    served.value.map((table) => ({ name: table.name, lines: tableLines(root.value, table) }))
)

const copyAll = (lines: Line[]) =>
    copy(lines.map((line) => `${line.method} ${wholeUrl(line.address)}`).join('\n'))

const whole = (action: string, address: string, method?: string) => ({
    action,
    method,
    address,
    url: wholeUrl(address)
})

const others = computed(() => {
    const lines = []
    if (writes(served.value)) {
        lines.push(whole(t('apis.batch'), batchAddress(root.value), 'POST'))
    }
    if (followable(served.value)) {
        const url = socketUrl(props.api, props.version)
        lines.push({ action: t('apis.realtime'), method: undefined, address: url, url })
    }
    lines.push(whole(t('apis.description'), openapiAddress(root.value), 'GET'))
    return lines
})
</script>

<template>
    <DetailSection :title="t('apis.addresses')">
        <p v-if="current" class="text-xs break-words text-base-content/65">
            {{ t('apis.followsCurrent', { address: apiAddress(api) }) }}
        </p>
        <section v-for="group in groups" :key="group.name">
            <div class="flex items-center justify-between gap-2">
                <h4 class="ident min-w-0 truncate text-sm font-semibold">{{ group.name }}</h4>
                <IconButton
                    tone="plain"
                    :icon="Copy"
                    :label="t('apis.copyTable', { name: group.name })"
                    @click="copyAll(group.lines)"
                />
            </div>
            <ul class="divide-y divide-(--rule) border-t border-(--rule)">
                <AddressLine
                    v-for="line in group.lines"
                    :key="`${line.method} ${line.address}`"
                    :method="line.method"
                    :action="t(line.action)"
                    :address="line.address"
                    :url="wholeUrl(line.address)"
                />
            </ul>
        </section>
        <ul class="divide-y divide-(--rule) border-t-2 border-(--rule)">
            <AddressLine v-for="other in others" :key="other.action" v-bind="other" />
        </ul>
    </DetailSection>
</template>
