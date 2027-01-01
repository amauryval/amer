<script setup lang="ts">
import { computed, useId } from 'vue'
import {
    apiAddress,
    OPERATIONS,
    socketUrl,
    wholeUrl,
    type Operation,
    type VersionTable
} from '@/api/apis'
import type { Schema } from '@/api/schema'
import DetailSection from '@/components/DetailSection.vue'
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
import type { ServedTableDraft } from './contentDraft'

// `current` says the version is the current one.
const props = defineProps<{
    api: string
    version: string
    current?: boolean
    schema: Schema
    tables: VersionTable[]
}>()

const draft = defineModel<ServedTableDraft[]>()
const headingPrefix = useId()
const draftByTable = computed(() => new Map(draft.value?.map((table) => [table.table, table])))

const root = computed(() => apiAddress(props.api, props.version))
const served = computed(() => addressed(props.schema, props.tables))
const groups = computed(() =>
    served.value.map((table) => {
        const edit = draftByTable.value.get(table.table)
        return { ...table, edit, lines: tableLines(root.value, table, !!edit) }
    })
)

const isLive = (line: Line, allows: readonly Operation[]) =>
    !line.control || allows.includes(line.control)

const lineStatus = (line: Line, saved: readonly Operation[], edit?: ServedTableDraft) => {
    if (!edit || !line.control) return undefined
    const live = isLive(line, saved)
    const enabled = edit.allows.includes(line.control)
    if (live !== enabled) return t(enabled ? 'apis.pendingEnable' : 'apis.pendingDisable')
    return live ? undefined : t('apis.inactiveOperation')
}

const toggle = (table: string, operation: Operation, event: Event) => {
    if (!draft.value || !(event.target instanceof HTMLInputElement)) return
    const checked = event.target.checked
    draft.value = draft.value.map((one) =>
        one.table === table
            ? {
                  ...one,
                  allows: OPERATIONS.filter((op) =>
                      op === operation ? checked : one.allows.includes(op)
                  )
              }
            : one
    )
}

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
        <template v-if="draft">
            <template v-if="groups.length">
                <p class="text-sm">{{ t('apis.operationChoices') }}</p>
                <p class="text-xs text-base-content/65">{{ t('apis.operationScope') }}</p>
            </template>
            <p v-else class="text-sm">{{ t('apis.noTables') }}</p>
        </template>
        <section v-for="(group, position) in groups" :key="group.table">
            <h4
                :id="`${headingPrefix}-${position}`"
                class="ident mb-2 truncate text-sm font-semibold"
            >
                {{ group.name }}
            </h4>
            <ul class="divide-y divide-(--rule) border-t border-(--rule)">
                <AddressLine
                    v-for="line in group.lines"
                    :key="`${line.method} ${line.address}`"
                    :method="line.method"
                    :action="line.action ? t(line.action) : undefined"
                    :address="line.address"
                    :url="isLive(line, group.allows) ? wholeUrl(line.address) : undefined"
                    :status="lineStatus(line, group.allows, group.edit)"
                >
                    <label
                        v-if="group.edit && line.control"
                        class="flex min-h-9 w-28 shrink-0 cursor-pointer items-center gap-2 text-sm max-sm:w-full pointer-coarse:min-h-11"
                    >
                        <input
                            type="checkbox"
                            class="checkbox checkbox-sm shrink-0"
                            :checked="group.edit.allows.includes(line.control)"
                            :disabled="
                                group.edit.allows.length === 1 &&
                                group.edit.allows.includes(line.control)
                            "
                            :aria-label="t(`apis.operation.${line.control}`)"
                            :aria-describedby="`${headingPrefix}-${position}`"
                            @change="toggle(group.table, line.control, $event)"
                        />
                        {{ t(`apis.operation.${line.control}`) }}
                    </label>
                    <span
                        v-else-if="group.edit"
                        class="hidden w-28 shrink-0 sm:block"
                        aria-hidden="true"
                    />
                </AddressLine>
            </ul>
        </section>
        <ul class="divide-y divide-(--rule) border-t-2 border-(--rule)">
            <AddressLine v-for="other in others" :key="other.action" v-bind="other" />
        </ul>
    </DetailSection>
</template>
