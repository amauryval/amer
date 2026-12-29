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
import FileCondition from './FileCondition.vue'
import { filterableFields, filterRow, typeOf, type FilterRow } from './channelDraft'

const props = defineProps<{ table: TableDefinition; problems: Map<string, Problem[]> }>()
const rows = defineModel<FilterRow[]>({ required: true })

const filterable = computed(() => filterableFields(props.table).map((field) => field.name))
const unused = computed(() =>
    filterable.value.filter((name) => rows.value.every((row) => row.field !== name))
)

const options = (row: FilterRow) =>
    [row.field, ...unused.value].map((name) => ({ value: name, label: name }))

const fieldOf = ({ field }: FilterRow) => props.table.fields.find((one) => one.name === field)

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
    <fieldset class="flex min-w-0 flex-col gap-2">
        <legend class="eyebrow">{{ t('channels.filter') }}</legend>
        <p class="text-sm text-base-content/65">{{ t('channels.filterHint') }}</p>
        <div v-for="(row, position) in rows" :key="row.key" class="flex items-start gap-2">
            <div class="flex min-w-0 flex-1 flex-col gap-2 sm:flex-row sm:items-start">
                <FormSelect
                    :model-value="row.field"
                    :label="t('channels.filterField', { position: position + 1 })"
                    :caption="t('channels.filterFieldShort')"
                    :options="options(row)"
                    @update:model-value="choose(row, $event)"
                />
                <FileCondition
                    v-if="typeOf(table, row.field) === 'file'"
                    :key="row.field"
                    v-model="row.text"
                    :label="t('channels.filterValue', { name: row.field })"
                    :caption="t('channels.filterValueShort')"
                    :accept="fieldOf(row)?.accept"
                    :errors="texts(row.field)"
                />
                <ValueInput
                    v-else
                    v-model="row.text"
                    :type="typeOf(table, row.field)"
                    :label="t('channels.filterValue', { name: row.field })"
                    :caption="t('channels.filterValueShort')"
                    :allowed="allowed(row)"
                    :errors="texts(row.field)"
                />
            </div>
            <IconButton
                class="mt-7"
                tone="remove"
                :icon="X"
                :label="t('channels.removeFilter', { name: row.field })"
                @click="remove(row.key)"
            />
        </div>
        <IconButton
            tone="plain"
            named
            class="self-start"
            :icon="Plus"
            :label="t('channels.addFilter')"
            :disabled="unused.length === 0"
            @click="add"
        />
    </fieldset>
</template>
