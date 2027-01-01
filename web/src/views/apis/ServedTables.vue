<script setup lang="ts">
import { computed, ref } from 'vue'
import { Plus } from '@lucide/vue'
import type { Schema } from '@/api/schema'
import { useFreshProblems } from '@/components/composables/useFreshProblems'
import DetailSection from '@/components/DetailSection.vue'
import FormSelect from '@/components/form/FormSelect.vue'
import IconButton from '@/components/IconButton.vue'
import { problemTexts, t } from '@/i18n/text'
import ServedTable from './ServedTable.vue'
import { tableDraft, type ServedTableDraft } from './contentDraft'
import type { PlacedProblems } from './contentProblems'

const props = defineProps<{ schema: Schema; problems: PlacedProblems }>()
const tables = defineModel<ServedTableDraft[]>({ required: true })

const typed = (place: string) => {
    const [name, field] = place.split('.')
    const table = tables.value.find((one) => one.table === name)
    return field ? table?.fields.find((one) => one.field === field)?.name : table?.name
}
const fresh = useFreshProblems(() => props.problems, typed)
const errorsOf = (table: string) => (field?: string) =>
    fresh(field ? `${table}.${field}` : table).flatMap(problemTexts)

const unserved = computed(() =>
    Object.keys(props.schema.tables)
        .filter((name) => !tables.value.some((one) => one.table === name))
        .sort()
)
const chosen = ref('')
// The first one not served until another is chosen.
const choice = computed({
    get: () => (unserved.value.includes(chosen.value) ? chosen.value : (unserved.value[0] ?? '')),
    set: (name: string) => (chosen.value = name)
})
const options = computed(() => unserved.value.map((name) => ({ value: name, label: name })))

const added = ref<string[]>([])

const add = () => {
    added.value = [...added.value, choice.value]
    tables.value = [...tables.value, tableDraft(props.schema, choice.value)]
}
const change = (next: ServedTableDraft) =>
    (tables.value = tables.value.map((one) => (one.table === next.table ? next : one)))
const remove = (name: string) => (tables.value = tables.value.filter((one) => one.table !== name))
</script>

<template>
    <DetailSection :title="t('apis.tables')">
        <p class="text-xs text-base-content/65">{{ t('apis.operationRights') }}</p>
        <p class="text-xs text-base-content/65">{{ t('apis.system') }}</p>
        <p v-if="tables.length === 0" class="text-sm">{{ t('apis.noTables') }}</p>
        <ServedTable
            v-for="table in tables"
            :key="table.table"
            :model-value="table"
            :added="added.includes(table.table)"
            :errors-of="errorsOf(table.table)"
            @update:model-value="change"
            @remove="remove(table.table)"
        />
        <template v-if="unserved.length > 0">
            <p class="text-sm wrap-anywhere">
                {{ t('apis.unservedTables', { names: unserved.join(', ') }) }}
            </p>
            <div class="flex flex-wrap items-end gap-2">
                <FormSelect
                    v-model="choice"
                    class="max-w-xs"
                    :label="t('apis.tableToAdd')"
                    :options="options"
                />
                <IconButton
                    tone="plain"
                    named
                    class="mb-1 border border-(--edge)"
                    :icon="Plus"
                    :label="t('apis.addTable')"
                    @click="add"
                />
            </div>
        </template>
    </DetailSection>
</template>
