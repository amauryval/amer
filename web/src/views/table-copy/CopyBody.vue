<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import type { RouteLocationRaw } from 'vue-router'
import { RotateCw } from '@lucide/vue'
import type { FileColumn } from '@/api/dataFiles'
import type { Failure } from '@/api/http'
import AlertMessage from '@/components/AlertMessage.vue'
import { useSchema } from '@/components/composables/useSchema'
import IconButton from '@/components/IconButton.vue'
import LoadFailure from '@/components/LoadFailure.vue'
import LoadingSpinner from '@/components/LoadingSpinner.vue'
import { t } from '@/i18n/text'
import { dataFailureText } from '@/views/files/dataFailure'
import CopyForm from './CopyForm.vue'
import CopyProgress from './CopyProgress.vue'
import { proposedDraft, type CopyDraft } from './copyDraft'
import { layerFailureText } from './layerFailure'
import { useTableCopy } from './useTableCopy'

// The settings of the copy of one file, or of one of its layers, then the copy.
const props = defineProps<{
    id: string
    // The layer of the address, under which the copy asked is kept.
    chosen?: string
    // Null until the file is read.
    columns: FileColumn[] | null
    fileName: string
    // The layer sent with the copy, of a file read by layers.
    layer?: string
    failure: Failure | null
    // Whether the failure is that of a file read by layers.
    layered: boolean
    back: RouteLocationRaw
    backLabel: string
    another?: RouteLocationRaw
}>()
defineEmits<{ retry: [] }>()

const { schema, errorCode: schemaError, read: readSchema } = useSchema()
const memory = props.chosen === undefined ? props.id : `${props.id}.${props.chosen}`
const copy = useTableCopy(props.id, memory)
const { jobs, errorCode: jobsError, run, watching, table: made, starting, failure: refused } = copy

const failureText = computed(() => {
    const told = props.failure
    if (!told) return ''
    return (props.layered ? layerFailureText : dataFailureText)(told.code, told.params)
})

// Proposed once, then kept while the page is: a copy that fails is asked again as it was.
const draft = ref<CopyDraft | null>(null)
const propose = () => {
    const { columns, fileName } = props
    if (draft.value || !columns || !schema.value) return
    draft.value = proposedDraft(fileName, columns, Object.keys(schema.value.tables))
}
watch([() => props.columns, schema], propose, { immediate: true })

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
    <template v-if="!jobs">
        <LoadFailure v-if="jobsError" :code="jobsError" @retry="copy.read" />
        <LoadingSpinner v-else :message="t('common.loading')" />
    </template>
    <CopyProgress
        v-else-if="watching"
        :run="run"
        :table="made"
        :another="another"
        @asked="copy.readAfresh"
        @restart="restart"
    />
    <AlertMessage v-else-if="failure" type="error" :message="failureText">
        <IconButton
            tone="plain"
            named
            :icon="RotateCw"
            :label="t('common.retry')"
            @click="$emit('retry')"
        />
    </AlertMessage>
    <LoadFailure v-else-if="schemaError && !schema" :code="schemaError" @retry="readSchema" />
    <CopyForm
        v-else-if="draft && schema"
        :id="id"
        v-model="draft"
        :version="schema.version"
        :layer="layer"
        :back="back"
        :back-label="backLabel"
        :starting="starting"
        :refused="refused"
        @start="copy.start"
        @stale="readSchema"
    />
    <LoadingSpinner v-else :message="t('data.reading')" />
</template>
