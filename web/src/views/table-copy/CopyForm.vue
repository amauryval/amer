<script setup lang="ts">
import { computed, ref, useId, watch } from 'vue'
import type { RouteLocationRaw } from 'vue-router'
import { Table2 } from '@lucide/vue'
import type { Failure } from '@/api/http'
import type { CopyRequest } from '@/api/tableCopy'
import AlertMessage from '@/components/AlertMessage.vue'
import FormInput from '@/components/form/FormInput.vue'
import IconButton from '@/components/IconButton.vue'
import { errorText, t } from '@/i18n/text'
import ColumnLine from './ColumnLine.vue'
import { copyRequest, proposeShapes, takenColumns, type CopyDraft } from './copyDraft'
import { placeProblems } from './copyProblems'
import CopyReportPanel from './CopyReportPanel.vue'
import { useCopyCheck } from './useCopyCheck'

const props = defineProps<{
    id: string
    version: number
    back: RouteLocationRaw
    backLabel: string
    starting: boolean
    // Why the last copy asked was not started.
    refused: Failure | null
    // The layer copied, of a file read by layers.
    layer?: string
}>()
const emit = defineEmits<{ start: [request: CopyRequest, leaveOut: boolean]; stale: [] }>()
const draft = defineModel<CopyDraft>({ required: true })

const request = () => copyRequest(draft.value, props.version, props.layer)
const { report, failure, checking, retry } = useCopyCheck(props.id, request)

const leaveOut = ref(false)
const columnPrefix = useId()
const reportId = useId()
const columnId = (position: number) => `${columnPrefix}-${position}`
const columnTargets = computed(() => {
    const targets = new Map<string, string>()
    const duplicates = new Set<string>()
    draft.value.columns.forEach((line, position) => {
        if (!line.taken) return
        if (targets.has(line.name)) duplicates.add(line.name)
        targets.set(line.name, columnId(position))
    })
    for (const name of duplicates) targets.delete(name)
    return targets
})
const goTo = (id: string) => {
    const target = document.getElementById(id)
    target?.scrollIntoView?.({ block: 'center' })
    target?.focus({ preventScroll: true })
}
const openedColumn = ref('')
const goToColumn = (id: string) => {
    openedColumn.value = id
    goTo(id)
}
// A consent is given to what was read, not to what follows a change.
watch(
    () => JSON.stringify(request()),
    () => (leaveOut.value = false)
)

watch(report, (read) => {
    if (read) proposeShapes(draft.value, read.shapes)
})
// The schema changed under the page: it is read again, which checks again.
watch(
    () => [failure.value?.code, props.refused?.code],
    (codes) => {
        if (codes.includes('conflict')) emit('stale')
    }
)
// The file changed since the check.
watch(
    () => props.refused,
    (refusal) => {
        if (refusal?.code === 'refused_rows') retry()
    }
)

const invalid = computed(() => (failure.value?.code === 'invalid' ? failure.value : props.refused))
const placed = computed(() => placeProblems(invalid.value, takenColumns(draft.value)))
const refusal = computed(() => {
    const told = props.refused
    return told && told.code !== 'invalid' ? errorText(told.code, told.params) : ''
})

const ready = computed(() => {
    const read = report.value
    if (!read || checking.value || props.starting) return false
    return read.refused === 0 || leaveOut.value
})
</script>

<template>
    <form class="flex flex-col gap-4" @submit.prevent="ready && emit('start', request(), leaveOut)">
        <!-- What the copy would do and its button come first: a file may have many columns. -->
        <div class="flex flex-wrap items-start gap-x-3">
            <FormInput
                v-model="draft.name"
                class="max-w-sm min-w-48 flex-1 [&_input]:ident"
                :label="t('tableCopy.name')"
                :errors="placed.name"
                :disabled="starting"
            />
            <IconButton
                type="submit"
                class="mt-7 ml-auto"
                tone="main"
                named
                :icon="Table2"
                :label="t('tableCopy.create')"
                :disabled="!ready"
            />
        </div>
        <p v-if="starting" class="text-sm" role="status">{{ t('tableCopy.starting') }}</p>
        <AlertMessage v-if="refusal" type="error" :message="refusal" />
        <AlertMessage
            v-for="(message, position) in placed.other"
            :key="position"
            type="error"
            :message="message"
        />
        <CopyReportPanel
            v-model="leaveOut"
            :id="reportId"
            tabindex="-1"
            :report="report"
            :column-targets="columnTargets"
            @column="goToColumn"
            :failure="failure"
            :checking="checking"
            :back="back"
            :back-label="backLabel"
            :layered="layer !== undefined"
            @retry="retry"
        />
        <fieldset class="contents" :disabled="starting">
            <section class="panel rounded-box px-3 py-2 sm:px-4">
                <h3 class="py-1 text-base font-semibold">{{ t('tableCopy.columns') }}</h3>
                <ul class="divide-y divide-(--rule)">
                    <!-- A line writes in its own draft, never replacing it. -->
                    <ColumnLine
                        v-for="(line, position) in draft.columns"
                        :key="line.column.name"
                        :id="columnId(position)"
                        tabindex="-1"
                        :model-value="line"
                        :problems="placed.columns.get(line.column.name)"
                        :counts="report?.shapes[line.column.name]"
                    >
                        <button
                            v-if="openedColumn === columnId(position)"
                            type="button"
                            class="btn btn-ghost btn-sm self-start"
                            @click="goTo(reportId)"
                        >
                            {{ t('tableCopy.backToReport') }}
                        </button>
                    </ColumnLine>
                </ul>
            </section>
        </fieldset>
    </form>
</template>
