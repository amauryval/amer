<script setup lang="ts">
// What one chooses of the file a table is exported in.
import { computed, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { Download, Undo2 } from '@lucide/vue'
import type { ExportFormat } from '@/api/export'
import { problemsOf } from '@/api/problems'
import type { TableDescription } from '@/api/schema'
import AlertMessage from '@/components/AlertMessage.vue'
import BaseModal from '@/components/BaseModal.vue'
import { useToast } from '@/components/composables/useToast'
import FormCheckbox from '@/components/form/FormCheckbox.vue'
import FormSelect from '@/components/form/FormSelect.vue'
import IconButton from '@/components/IconButton.vue'
import ColumnPicker from '@/components/table/ColumnPicker.vue'
import { countText, errorText, problemTexts, t } from '@/i18n/text'
import { geometryFields } from '@/views/records/mapAddress'
import { askedBy } from '@/views/records/recordAddress'
import SridFields from './SridFields.vue'
import { useExport } from './useExport'
import { useExportFields } from './useExportFields'
import { useExportSrid } from './useExportSrid'

const props = defineProps<{ table: string; definition: TableDescription }>()
const emit = defineEmits<{ close: [] }>()

const route = useRoute()
const { pushToast } = useToast()

const format = ref<ExportFormat>('csv')
const geometries = computed(() => geometryFields(props.definition).map(({ name }) => name))
const formats = computed(() => {
    const all = ['csv', 'geojson', 'parquet'] as const
    return all.filter((one) => one !== 'geojson' || geometries.value.length > 0)
})
const chosenGeometry = ref('')
const geometry = computed({
    get: () => chosenGeometry.value || (geometries.value[0] ?? ''),
    set: (name: string) => (chosenGeometry.value = name)
})

// The geometry of a GeoJSON is what it draws: it is not a field to leave out.
const kept = computed(() => (format.value === 'geojson' ? geometry.value : ''))
const { columns, shown, toggle, reset, fields } = useExportFields(
    () => props.definition,
    () => kept.value
)
const {
    srid,
    sent: sentSrid,
    mixed
} = useExportSrid(
    () => props.definition,
    () => format.value
)

// The list in force is that of the address, when it shows this table.
const listed = computed(() =>
    route.params.table === props.table ? askedBy(route.query, props.definition) : { filters: [] }
)
const filtered = computed(() => (listed.value.filters?.length ?? 0) > 0)
const hasAsked = computed(() => filtered.value || listed.value.sort !== undefined)
const asList = ref(true)
// Only the whole table is counted: what a filter keeps is not.
const total = computed(() => countText('tables.records', props.definition.records))

const raw = ref(false)
const separator = ref<'comma' | 'semicolon'>('comma')

const { busy, failure, clear, start } = useExport(() => {
    pushToast(t('dataExport.started'))
    emit('close')
})
watch([srid, format], clear)

// What is refused of the projection is said by its field, the rest above.
const sridErrors = computed(() => {
    if (!failure.value) return []
    const { code, params } = failure.value
    if (code === 'unknown_srid') return [errorText(code, params)]
    return problemsOf(failure.value)
        .filter(({ path }) => path === 'srid')
        .flatMap(problemTexts)
})
const otherError = computed(() => {
    if (!failure.value || sridErrors.value.length > 0) return ''
    const problems = problemsOf(failure.value)
    return problems.length > 0
        ? problems.flatMap(problemTexts).join(' ')
        : errorText(failure.value.code, failure.value.params)
})

const unready = computed(
    () => busy.value || (shown.value.length === 0 && !kept.value) || sentSrid.value === ''
)

const run = () => {
    if (unready.value) return
    void start(props.table, {
        format: format.value,
        fields: fields.value,
        ...(format.value === 'geojson' &&
            geometries.value.length > 1 && { geometry: geometry.value }),
        srid: sentSrid.value,
        ...(format.value === 'csv' && {
            raw: raw.value,
            semicolon: separator.value === 'semicolon'
        }),
        ...(asList.value && listed.value)
    })
}
</script>

<template>
    <BaseModal is-open :title="t('dataExport.title', { name: table })" @close="emit('close')">
        <form class="flex flex-col gap-4 text-sm" @submit.prevent="run">
            <AlertMessage v-if="otherError" type="error" :message="otherError" />
            <fieldset class="flex flex-col gap-1">
                <legend class="mb-1 font-medium">{{ t('dataExport.format') }}</legend>
                <label
                    v-for="one in formats"
                    :key="one"
                    class="flex min-h-11 cursor-pointer items-center gap-3"
                >
                    <input v-model="format" type="radio" class="radio radio-sm" :value="one" />
                    <span class="flex min-w-0 flex-col">
                        <span class="font-medium">{{ t(`dataExport.${one}`) }}</span>
                        <span class="text-base-content/65">{{ t(`dataExport.${one}Use`) }}</span>
                    </span>
                </label>
            </fieldset>
            <FormSelect
                v-if="format === 'geojson' && geometries.length > 1"
                v-model="geometry"
                :label="t('dataExport.geometry')"
                :options="geometries.map((name) => ({ value: name, label: name }))"
            />
            <div v-if="geometries.length > 0">
                <div class="grid gap-x-3 sm:grid-cols-2">
                    <SridFields v-model="srid" :errors="sridErrors" />
                </div>
                <p v-if="mixed" class="text-base-content/65">{{ t('dataExport.mixedSrid') }}</p>
                <p v-if="format === 'geojson' && srid !== '4326'" class="text-base-content/65">
                    {{ t('dataExport.notWgs84') }}
                </p>
            </div>
            <div v-if="format === 'csv'">
                <FormSelect
                    v-model="separator"
                    :label="t('dataExport.separator')"
                    :options="[
                        { value: 'comma', label: t('dataExport.comma') },
                        { value: 'semicolon', label: t('dataExport.semicolon') }
                    ]"
                />
                <p class="mb-2 text-base-content/65">{{ t('dataExport.separatorHint') }}</p>
                <FormCheckbox v-model="raw" :label="t('dataExport.raw')" />
                <p class="text-base-content/65">{{ t('dataExport.rawHint') }}</p>
            </div>
            <div class="flex items-center justify-between gap-3">
                <p role="status">
                    {{ t('dataExport.fields', { shown: shown.length, total: columns.length }) }}
                </p>
                <ColumnPicker :columns="columns" :shown="shown" @toggle="toggle" @reset="reset" />
            </div>
            <fieldset v-if="hasAsked" class="flex flex-col gap-1">
                <legend class="mb-1 font-medium">{{ t('dataExport.records') }}</legend>
                <label class="flex min-h-11 cursor-pointer items-center gap-3">
                    <input v-model="asList" type="radio" class="radio radio-sm" :value="true" />
                    <span>
                        {{ t('dataExport.asList') }}
                        <span v-if="!filtered" class="text-base-content/65">({{ total }})</span>
                    </span>
                </label>
                <label class="flex min-h-11 cursor-pointer items-center gap-3">
                    <input v-model="asList" type="radio" class="radio radio-sm" :value="false" />
                    <span>
                        {{ t('dataExport.all') }}
                        <span class="text-base-content/65">({{ total }})</span>
                    </span>
                </label>
            </fieldset>
        </form>
        <template #footer>
            <p v-if="busy" class="mr-auto self-center text-sm" role="status">
                {{ t('dataExport.preparing') }}
            </p>
            <IconButton
                tone="plain"
                named
                :icon="Undo2"
                :label="t('action.cancel')"
                @click="emit('close')"
            />
            <IconButton
                tone="main"
                named
                :icon="Download"
                :label="t('dataExport.action')"
                :disabled="unready"
                @click="run"
            />
        </template>
    </BaseModal>
</template>
