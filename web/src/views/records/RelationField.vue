<script setup lang="ts">
import { computed } from 'vue'
import { idOf, type Included, type RecordData } from '@/api/records'
import type { FieldDefinition, Schema } from '@/api/schema'
import FieldErrors from '@/components/form/FieldErrors.vue'
import FormLegend from '@/components/form/FormLegend.vue'
import { t } from '@/i18n/text'
import ChosenList from './ChosenList.vue'
import { relationLabel } from './recordText'
import type { DraftValue } from './recordValues'
import RelationPicker from './RelationPicker.vue'

const props = defineProps<{
    schema: Schema
    field: FieldDefinition
    label: string
    included: Included
    errors: string[]
}>()
const emit = defineEmits<{ learn: [included: Included] }>()
const value = defineModel<DraftValue>({ required: true })

const many = computed(() => props.field.type === 'relations')
const target = computed(() => props.field.table ?? '')
const ids = computed(() => [value.value].flat().filter((id) => id !== ''))
const items = computed(() =>
    ids.value.map((id) => ({
        id,
        label: relationLabel(props.schema, target.value, id, props.included)
    }))
)

const choose = (record: RecordData) => {
    const id = idOf(record)
    emit('learn', { [target.value]: { [id]: record } })
    value.value = many.value ? [...ids.value, id] : id
}

const keep = (kept: string[]) => (value.value = many.value ? kept : (kept[0] ?? ''))
</script>

<template>
    <fieldset class="fieldset w-full min-w-0">
        <FormLegend :text="label" />
        <ChosenList
            :items="items"
            :many="many"
            :unlink-label="t('records.unlink', { name: field.name })"
            @change="keep"
        />
        <RelationPicker
            :name="field.name"
            :table-name="target"
            :table="schema.tables[target]"
            :excluded="many ? ids : []"
            @choose="choose"
        />
        <FieldErrors :errors="errors" />
    </fieldset>
</template>
