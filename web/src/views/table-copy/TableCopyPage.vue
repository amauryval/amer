<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { ChevronLeft, RotateCw } from '@lucide/vue'
import AlertMessage from '@/components/AlertMessage.vue'
import { useSchema } from '@/components/composables/useSchema'
import HelpLink from '@/components/HelpLink.vue'
import IconButton from '@/components/IconButton.vue'
import IconLink from '@/components/IconLink.vue'
import LoadFailure from '@/components/LoadFailure.vue'
import LoadingSpinner from '@/components/LoadingSpinner.vue'
import { countText, t } from '@/i18n/text'
import { dataFailureText } from '@/views/files/dataFailure'
import { dataRoute } from '@/views/files/dataRoute'
import { useDataFile } from '@/views/files/useDataFile'
import CopyForm from './CopyForm.vue'
import CopyProgress from './CopyProgress.vue'
import { proposedDraft, type CopyDraft } from './copyDraft'
import { isImported } from './copyRoute'
import { useTableCopy } from './useTableCopy'

const props = defineProps<{ id: string }>()

const route = useRoute()
const { file, table, failure, refresh } = useDataFile(props.id)
const { schema, errorCode: schemaError, read: readSchema } = useSchema()
const copy = useTableCopy(props.id)
const { jobs, errorCode: jobsError, run, watching, table: made, starting, failure: refused } = copy

// A file imported from the tables has no page to go back to.
const imported = computed(() => isImported(route.query))
const back = computed(() => {
    if (imported.value) return { name: 'tables' }
    const { from } = route.query
    return dataRoute(props.id, typeof from === 'string' ? from : '')
})
const backLabel = computed(() =>
    t(imported.value ? 'tableCopy.backToTables' : 'tableCopy.backToFile')
)

// Proposed once, then kept while the page is: a copy that fails is asked again as it was.
const draft = ref<CopyDraft | null>(null)
const propose = () => {
    const columns = table.value?.columns
    if (draft.value || !columns || !schema.value) return
    const name = file.value?.name ?? ''
    draft.value = proposedDraft(name, columns, Object.keys(schema.value.tables))
}
watch([table, schema], propose)

// Come back to, a copy is shown while its table is there: deleted since, the file is asked anew.
if (made.value) {
    const stop = watch([jobs, schema], () => {
        if (!jobs.value || !schema.value) return
        stop()
        const over = !run.value || run.value.state === 'done'
        if (over && made.value && !Object.hasOwn(schema.value.tables, made.value)) copy.forget()
    })
}

// A copy creates its table, and removes it when it fails: the schema read before is of the past.
const restart = () => {
    if (run.value?.state === 'done') draft.value = null
    copy.forget()
    void readSchema().then(propose)
}
</script>

<template>
    <div class="mx-auto flex w-full max-w-5xl flex-col gap-4 p-3 sm:p-4">
        <header class="flex flex-col gap-1">
            <div class="flex min-w-0 items-center gap-1">
                <IconLink
                    tone="plain"
                    class="shrink-0"
                    :icon="ChevronLeft"
                    :label="backLabel"
                    :to="back"
                />
                <h2 class="min-w-0 truncate text-xl font-semibold tracking-tight">
                    {{ t('tableCopy.title') }}
                </h2>
                <HelpLink topic="data/copy" :label="t('tableCopy.title')" />
            </div>
            <p v-if="file" class="flex flex-wrap gap-x-3 text-xs text-base-content/65">
                <span class="wrap-anywhere">{{ file.name }}</span>
                <span v-if="table">{{ countText('data.rows', table.rows) }}</span>
            </p>
        </header>

        <template v-if="!jobs">
            <LoadFailure v-if="jobsError" :code="jobsError" @retry="copy.read" />
            <LoadingSpinner v-else :message="t('common.loading')" />
        </template>
        <CopyProgress
            v-else-if="watching"
            :run="run"
            :table="made"
            @asked="copy.readAfresh"
            @restart="restart"
        />
        <AlertMessage
            v-else-if="failure"
            type="error"
            :message="dataFailureText(failure.code, failure.params)"
        >
            <IconButton
                tone="plain"
                named
                :icon="RotateCw"
                :label="t('common.retry')"
                @click="refresh"
            />
        </AlertMessage>
        <LoadFailure v-else-if="schemaError && !schema" :code="schemaError" @retry="readSchema" />
        <CopyForm
            v-else-if="draft && schema"
            :id="id"
            v-model="draft"
            :version="schema.version"
            :back="back"
            :back-label="backLabel"
            :starting="starting"
            :refused="refused"
            @start="copy.start"
            @stale="readSchema"
        />
        <LoadingSpinner v-else :message="t('data.reading')" />
    </div>
</template>
