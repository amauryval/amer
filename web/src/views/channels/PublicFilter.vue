<script setup lang="ts">
import { computed } from 'vue'
import { Plus, X } from '@lucide/vue'
import type { Problem } from '@/api/problems'
import type { TableDefinition } from '@/api/schema'
import { useFreshProblems } from '@/components/composables/useFreshProblems'
import { toText } from '@/components/fieldValues'
import FormSelect from '@/components/form/FormSelect.vue'
import IconButton from '@/components/IconButton.vue'
import ValueInput from '@/components/ValueInput.vue'
import { problemTexts, t } from '@/i18n/text'
import { filterableFields, filterRow, typeOf, type FilterRow } from './channelDraft'

const props = defineProps<{ table: TableDefinition; problems: Map<string, Problem[]> }>()
const rows = defineModel<FilterRow[]>({ required: true })

const filterable = computed(() => filterableFields(props.table).map((field) => field.name))
const unused = computed(() =>
    filterable.value.filter((name) => rows.value.every((row) => row.field !== name))
)

const options = (row: FilterRow) =>
    [row.field, ...unused.value].map((name) => ({ value: name, label: name }))

const allowed = ({ field }: FilterRow) => {
    const type = typeOf(props.table, field)
    const values = props.table.fields.find((other) => other.name === field)?.values ?? []
    return values.map((value) => toText(type, value))
}

const fresh = useFreshProblems(
    () => Object.fromEntries(props.problems),
    (name) => rows.value.find((row) => row.field === name)?.text
)
const texts = (name: string) => fresh(name).flatMap(problemTexts)

const choose = (row: FilterRow, field: string) => {
    row.field = field
    row.text = ''
}

const add = () => {
    const [field] = unused.value
    if (field !== undefined) rows.value = [...rows.value, filterRow(field)]
}

const remove = (key: number) => (rows.value = rows.value.filter((row) => row.key !== key))
</script>

<template>
    <fieldset class="space-y-2">
        <legend class="eyebrow">{{ t('channels.filter') }}</legend>
        <p class="text-sm text-base-content/65">{{ t('channels.filterHint') }}</p>
        <div
            v-for="(row, position) in rows"
            :key="row.key"
            class="flex flex-col gap-2 sm:flex-row sm:items-start"
        >
            <FormSelect
                :model-value="row.field"
                :label="t('channels.filterField', { position: position + 1 })"
                :options="options(row)"
                @update:model-value="choose(row, $event)"
            />
            <ValueInput
                v-model="row.text"
                :type="typeOf(table, row.field)"
                :label="t('channels.filterValue', { name: row.field })"
                :allowed="allowed(row)"
                :errors="texts(row.field)"
            />
            <IconButton
                tone="remove"
                :icon="X"
                :label="t('channels.removeFilter', { name: row.field })"
                @click="remove(row.key)"
            />
        </div>
        <IconButton
            tone="create"
            :icon="Plus"
            :label="t('channels.addFilter')"
            :disabled="unused.length === 0"
            @click="add"
        />
    </fieldset>
</template>
